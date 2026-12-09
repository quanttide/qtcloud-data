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
	Written   int
	Skipped   string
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

	collector, ok := CollectorFor(opts.Slug)
	if !ok {
		return report, fmt.Errorf("验证方未实现配方 %s 的采集：契约先上了，采集实现要跟上", opts.Slug)
	}

	// 关键词暂由配方自带（契约里的 slots/deployment 未定字段），后续可移进契约
	result, err := collector.Collect(ctx, fetcher, defaultKeywords(opts.Slug))
	if err != nil {
		return report, fmt.Errorf("采集失败: %w", err)
	}
	result.Recipe = opts.Slug
	report.Collected = fmt.Sprintf("国际站 %d／中国站 %d，解析 %d 条，命中 %d 条，产出 %d 条",
		result.Intl.Status, result.CN.Status, len(result.Entries), len(result.Hits), len(result.Records))
	if result.Blocked() {
		report.Collected += "；" + result.BlockedEvidence()
	}
	report.Judgments = JudgeAll(contract.Criteria(), result)

	claims, err := resolveClaims(ctx, client, opts)
	if err != nil {
		return report, err
	}
	for _, claim := range claims {
		report.Claims = append(report.Claims, claim.ID)
	}
	if len(claims) == 0 {
		report.Skipped = "没有待验证的认领：认领是企业侧动作，验证方不代造"
		return report, nil
	}
	if opts.DryRun {
		report.Skipped = "dry-run：判定已算，未写回"
		return report, nil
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
