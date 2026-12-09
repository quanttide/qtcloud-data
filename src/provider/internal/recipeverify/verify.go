package recipeverify

// Run 把三件事串起来：取契约 → 真跑一遍 → 逐条写回。
//
// 分工（2026-12-09 定）：认领是企业侧动作，验证由量潮数据云跑。
// 所以这里既不造认领记录，也不改认领人；没有认领就不验。
// 判定不通过同样写回——配方要的正是偏差回流，只在通过时写等于把失败藏起来。

import (
	"context"
	"fmt"
	"time"
)

// Verifier 是验证方标识，写进每条结论。
const Verifier = "qtcloud-data"

// Options 是一次验证的输入。
type Options struct {
	Slug    string
	ClaimID string
	// DryRun 只跑判定不写回：用于本地复跑与本轮自检
	DryRun bool
}

// Report 是一次验证的产出，供调用方打印与断言。
type Report struct {
	Recipe RecipeContract
	Claims []string
	// Collected 是一轮采集的摘要：两个站点的状态与抓到的条数，被挡时也写清楚
	Collected string
	Judgments []Judgment
	// Bundle 是打出来的交付包：Recipe 与 Dataset 成对，没通过也打包，留给下一轮比对
	Bundle  *Bundle
	Written int
	Skipped string
}

// Passed 统计通过条数。
func (r Report) Passed() int {
	count := 0
	for _, judgment := range r.Judgments {
		if judgment.Passed {
			count++
		}
	}
	return count
}

// Progress 形如 3/5，与台账口径一致。
func (r Report) Progress() string {
	return fmt.Sprintf("%d/%d", r.Passed(), len(r.Judgments))
}

// Verify 跑一次配方验证。
func Verify(ctx context.Context, client *Client, fetcher Fetcher, opts Options) (Report, error) {
	contract, err := client.Contract(ctx, opts.Slug)
	if err != nil {
		return Report{}, err
	}
	report := Report{Recipe: contract}

	// dry-run 是自检：没有认领也照跑；正式跑先确认有认领，没有就不折腾
	var claims []Claim
	if !opts.DryRun {
		claims, err = resolveClaims(ctx, client, opts)
		if err != nil {
			return report, err
		}
		if len(claims) == 0 {
			report.Skipped = "没有待验证的认领：认领是企业侧动作，验证方不代造"
			return report, nil
		}
		for _, claim := range claims {
			report.Claims = append(report.Claims, claim.ID)
		}
	}

	collector, ok := CollectorFor(opts.Slug)
	if !ok {
		return report, fmt.Errorf("验证方未实现配方 %s 的采集：契约先上了，采集实现要跟上", opts.Slug)
	}
	result, err := collector.Collect(ctx, fetcher, defaultKeywords(opts.Slug))
	if err != nil {
		return report, fmt.Errorf("采集失败: %w", err)
	}
	result.Recipe = opts.Slug
	if len(result.Series) > 0 || result.Probe.URL != "" {
		// 接口型配方：看主请求与序列点
		report.Collected = fmt.Sprintf("取数接口 %d（%dms），解析出 %d 个月度点",
			result.Probe.Status, result.Probe.Ms, len(result.Series))
	} else {
		// 网页抓取型配方：两个站点各探一次
		report.Collected = fmt.Sprintf("国际站 %d／中国站 %d，解析 %d 条，命中 %d 条，产出 %d 条",
			result.Intl.Status, result.CN.Status, len(result.Entries), len(result.Hits), len(result.Records))
	}
	if result.Blocked {
		report.Collected += "；" + result.BlockedEvidence()
	}
	report.Judgments = JudgeAll(contract.Criteria(), result, opts.Slug)

	if opts.DryRun {
		report.Skipped = "dry-run：判定已算，未打包未写回"
		return report, nil
	}

	// 打包：交付单元是 Recipe + Dataset 成对，先在 evidence 之前落盘，好把包名写进证据
	now := time.Now()
	bundle, err := Package(contract, result, report.Judgments, now, DeliveryDir())
	if err != nil {
		return report, fmt.Errorf("打包失败: %w", err)
	}
	report.Bundle = &bundle
	reference := fmt.Sprintf("；数据见交付包 %s.zip（%s，sha256 %s…）",
		bundle.Name, bundle.ArtifactType(), bundle.SHA256[:8])
	for i := range report.Judgments {
		report.Judgments[i].Evidence += reference
	}

	for _, claim := range claims {
		for _, judgment := range report.Judgments {
			mark := AcceptanceMark{
				Criterion: judgment.Criterion,
				Passed:    judgment.Passed,
				Verifier:  Verifier,
				Evidence:  judgment.Evidence,
			}
			if err := client.PutAcceptance(ctx, claim.ID, mark); err != nil {
				return report, fmt.Errorf("写回 %s 的 %s 失败: %w", claim.ID, judgment.Criterion, err)
			}
			report.Written++
		}
	}

	// 登记 catalog：一次采集一份数据卷，按配方绑定；通过与否由 artifact_type 标
	if err := RegisterVolume(CatalogDir(), VolumeOf(bundle, opts.Slug, claims[0].ID, now)); err != nil {
		return report, fmt.Errorf("登记 catalog 失败: %w", err)
	}
	return report, nil
}

// resolveClaims 定位要验证的认领：指定了 claim id 就只验那一条，否则取该配方全部未验证的。
func resolveClaims(ctx context.Context, client *Client, opts Options) ([]Claim, error) {
	if opts.ClaimID != "" {
		return []Claim{{ID: opts.ClaimID, Recipe: opts.Slug}}, nil
	}
	return client.PendingClaims(ctx, opts.Slug)
}

// defaultKeywords 是主题筛选词；按配方登记，避免在采集器里写死。
var keywordsBySlug = map[string][]string{
	"market-management": {"品牌", "营销", "消费", "增长", "客户", "体验"},
}

func defaultKeywords(slug string) []string {
	if keywords, ok := keywordsBySlug[slug]; ok {
		return keywords
	}
	return nil
}

// Timeout 是一轮验证的总预算：列表页 + 若干详情页。
func Timeout() time.Duration {
	return 5 * time.Minute
}
