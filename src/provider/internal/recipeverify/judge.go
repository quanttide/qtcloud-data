package recipeverify

// 判定：按契约给的验收标准 id 逐条判，每条都留证据。
//
// 契约以 qtdata provider 的接口返回为准，标准文字与 id 都不写死在这里；
// 这里只登记"这个 id 怎么判"。契约里出现没登记的标准，判为未实现并如实写进 evidence，
// 不静默跳过——漏判比判错更难发现。

import (
	"fmt"
	"strings"
)

// Judgment 是一条标准的判定结果；字段名与 qtdata 的 acceptance 请求体一致。
type Judgment struct {
	Criterion string `json:"criterion"`
	Passed    bool   `json:"passed"`
	Evidence  string `json:"evidence"`
}

// Judge 读一轮采集的事实，给出通过与否与证据。
type Judge func(Result) (bool, string)

// blockedJudges 是"被安全验证页挡住时"各标准记什么：一律不通过，但证据写明是被挡。
func blockedJudge(criterion string) Judge {
	return func(r Result) (bool, string) {
		return false, fmt.Sprintf("%s；这一轮没有产出可判 %s，属环境抖动不是能力缺陷", r.BlockedEvidence(), criterion)
	}
}

var judges = map[string]Judge{
	// reachable：只能用中国站的网络里，列表页仍要 200 且解析出条目
	"reachable": func(r Result) (bool, string) {
		evidence := fmt.Sprintf("国际站 %d（%dms）；中国站 %d（%dms）；解析出条目 %d 条",
			r.Intl.Status, r.Intl.Ms, r.CN.Status, r.CN.Ms, len(r.Entries))
		if r.Blocked {
			evidence += "；" + r.BlockedEvidence()
		}
		return r.CN.Status == 200 && len(r.Entries) > 0, evidence
	},

	// url-intact：抽 3 条与列表页 href 逐字比对，percent-encoded 不许被解码或二次编码
	"url-intact": func(r Result) (bool, string) {
		sample := r.Records
		if len(sample) > 3 {
			sample = sample[:3]
		}
		if len(sample) == 0 {
			return false, "没有产出可抽样：这一轮没抓到任何案例"
		}
		hrefs := make([]string, 0, len(sample))
		intact := true
		for _, record := range sample {
			hrefs = append(hrefs, record.Href)
			if !strings.Contains(r.CNBody, record.Href) {
				intact = false
			}
		}
		verdict := "逐字一致"
		if !intact {
			verdict = "有不一致"
		}
		return intact, fmt.Sprintf("抽样 %d 条与列表页 href 比对：%s；样本 %s",
			len(sample), verdict, strings.Join(hrefs, " , "))
	},

	// coverage：命中数与产出条数相减，差值为 0
	"coverage": func(r Result) (bool, string) {
		diff := len(r.Hits) - len(r.Records)
		return diff == 0 && len(r.Records) > 0, fmt.Sprintf(
			"列表页解析出 %d 条；关键词（%s）命中 %d 条；产出 %d 条；差值 %d",
			len(r.Entries), strings.Join(r.Keywords, "/"), len(r.Hits), len(r.Records), diff)
	},

	// fields：标题/链接/发布日期/主题，缺字段条数为 0
	"fields": func(r Result) (bool, string) {
		if len(r.Records) == 0 {
			return false, "没有产出可数字段：这一轮没抓到任何案例"
		}
		missing := 0
		withDate := 0
		lacking := make([]string, 0, 3)
		for _, record := range r.Records {
			if record.Date != "" {
				withDate++
			}
			if record.Title == "" || record.Href == "" || record.Date == "" || record.Topic == "" {
				missing++
				if len(lacking) < 3 {
					lacking = append(lacking, record.Title)
				}
			}
		}
		evidence := fmt.Sprintf("产出 %d 条；带发布日期 %d 条；缺字段 %d 条", len(r.Records), withDate, missing)
		if missing > 0 {
			evidence += fmt.Sprintf("；缺的来自：%s", strings.Join(lacking, " / "))
		}
		return missing == 0, evidence
	},

	// no-body：产出字段集合里出现 body/content 即不通过
	"no-body": func(r Result) (bool, string) {
		fields := RecordFields()
		for _, field := range fields {
			if field == "body" || field == "content" {
				return false, fmt.Sprintf("产出字段集合：%s；出现正文字段 %s", strings.Join(fields, " / "), field)
			}
		}
		return true, fmt.Sprintf("产出字段集合：%s；无 body / content", strings.Join(fields, " / "))
	},
}

// RecordFields 是产出记录的字段清单，no-body 与将来的字段核对都读它。
func RecordFields() []string {
	return []string{"title", "href", "date", "topic"}
}

// BlockedCriteria 列出被挡时一律判不通过的标准；未被挡时按采集事实判。
var blockedCriteria = []string{"url-intact", "coverage", "fields", "series-window", "values-numeric", "provenance"}

// judgeSets 按配方覆盖判定：同一个标准 id 在不同配方下读的字段不同（网页抓取读 Records，接口取数读 Series）。
// 查找顺序是先配方后通用，配方没登记时才回落到 judges。
var judgeSets = map[string]map[string]Judge{
	"nbs-cpi-index":     nbsJudges,
	"cpi-monthly-index": eastmoneyJudges,
}

// judgesFor 取某条配方该用的判定表。
func judgesFor(slug string) map[string]Judge {
	if set, ok := judgeSets[slug]; ok {
		return set
	}
	return judges
}

// JudgeAll 按契约顺序判每一条，返回顺序与契约一致。
func JudgeAll(criteria []string, result Result, slug string) []Judgment {
	set := judgesFor(slug)
	judgments := make([]Judgment, 0, len(criteria))
	for _, criterion := range criteria {
		judge, known := set[criterion]
		if !known {
			judgments = append(judgments, Judgment{
				Criterion: criterion,
				Passed:    false,
				Evidence:  fmt.Sprintf("验证方未实现标准 %s 的判定：契约先改了，验证实现要跟上", criterion),
			})
			continue
		}
		if result.Blocked && isBlockedCriterion(criterion) {
			passed, evidence := blockedJudge(criterion)(result)
			judgments = append(judgments, Judgment{Criterion: criterion, Passed: passed, Evidence: evidence})
			continue
		}
		passed, evidence := judge(result)
		judgments = append(judgments, Judgment{Criterion: criterion, Passed: passed, Evidence: evidence})
	}
	return judgments
}

func isBlockedCriterion(criterion string) bool {
	for _, blocked := range blockedCriteria {
		if blocked == criterion {
			return true
		}
	}
	return false
}
