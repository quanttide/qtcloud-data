package recipeverify

// 判定：按契约给的验收标准 id 逐条判，每条都留证据。
//
// 契约以 qtdata provider 的接口返回为准，标准文字与 id 都不写死在这里；
// 这里只登记"这个 id 怎么判"——通用算法归工具，"判到什么程度"由配方声明的参数给
// （窗口几个月、来源串认哪个），不在代码里按配方分叉。
//
// 契约里出现没登记的标准，判为未实现并如实写进 evidence，不静默跳过——
// 漏判比判错更难发现。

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

var judges = map[string]Judge{
	// reachable：取数入口跑通且有产出
	"reachable": func(r Result) (bool, string) {
		observation := fmt.Sprintf("取数入口 %s → %dms", r.Probe.URL, r.Probe.Ms)
		if r.Probe.Err != "" {
			observation += fmt.Sprintf("，退出异常：%s", r.Probe.Err)
		}
		evidence := fmt.Sprintf("%s；解析出记录 %d 条、序列点 %d 个", observation, len(r.Records), len(r.Series))
		if r.Blocked {
			evidence += "；" + r.BlockedEvidence()
		}
		return r.Probe.Err == "" && r.Points() > 0, evidence
	},

	// series-window：以末点往前推 N 个月查缺口，N 由配方声明
	"series-window": func(r Result) (bool, string) {
		if len(r.Series) == 0 {
			return false, "没有序列点可查窗口"
		}
		window := r.Window
		if window <= 0 {
			return false, "配方没有声明窗口：verify.json 的 window 缺省，工具不替它猜"
		}
		gaps := missingMonths(r.Series, window)
		if len(gaps) > 0 {
			return false, fmt.Sprintf("以 %s 为末点往前 %d 个月，缺 %d 个期别：%s（共 %d 个点）",
				lastPeriod(r.Series), window, len(gaps), strings.Join(gaps, "、"), len(r.Series))
		}
		return true, fmt.Sprintf("近 %d 个月齐全，%s 至 %s，无缺口（共 %d 个点）",
			window, firstPeriod(r.Series), lastPeriod(r.Series), len(r.Series))
	},

	// values-numeric：每个点的原始值非空且能解析成数字
	"values-numeric": func(r Result) (bool, string) {
		if len(r.Series) == 0 {
			return false, "没有序列点可判数值"
		}
		missing, unparsable := 0, 0
		for _, point := range r.Series {
			if point.Raw == "" {
				missing++
				continue
			}
			if point.Value == 0 {
				unparsable++
			}
		}
		last := r.Series[len(r.Series)-1]
		return missing == 0 && unparsable == 0, fmt.Sprintf(
			"共 %d 个点；缺测 %d 个；数值解析失败 %d 个；样本 %s 原始值 %s → %g",
			len(r.Series), missing, unparsable, last.Period, last.Raw, last.Value)
	},

	// fields：序列点的期别/指标/数值/口径/来源一项不缺；记录的标题/链接一项不缺
	"fields": func(r Result) (bool, string) {
		if r.Points() == 0 {
			return false, "没有产出可数字段"
		}
		missing := 0
		for _, point := range r.Series {
			if point.Period == "" || point.Indicator == "" || point.Unit == "" || point.Source == "" || point.Raw == "" {
				missing++
			}
		}
		for _, record := range r.Records {
			if record.Title == "" || record.Href == "" {
				missing++
			}
		}
		return missing == 0, fmt.Sprintf("共 %d 条产出（记录 %d、序列点 %d）；缺字段的 %d 条",
			r.Points(), len(r.Records), len(r.Series), missing)
	},

	// provenance：来源标注要与配方声明的串一致；漏写链路（只写一手来源）单独数出来
	"provenance": func(r Result) (bool, string) {
		if len(r.Series) == 0 {
			return false, "没有序列点可核来源"
		}
		if r.ExpectSource == "" {
			return false, "配方没有声明来源串：verify.json 的 source 缺省，工具不替它认"
		}
		bad, shortened := 0, 0
		for _, point := range r.Series {
			if point.Source != r.ExpectSource {
				bad++
			}
			// 期望串写明转载链路时，只写一手来源算漏写——二手源不能当一手源用
			if strings.Contains(r.ExpectSource, "转载") && !strings.Contains(point.Source, "转载") {
				shortened++
			}
		}
		return bad == 0, fmt.Sprintf("来源标注与声明的「%s」一致 %d/%d；不一致 %d 个，其中漏写转载链路 %d 个",
			r.ExpectSource, len(r.Series)-bad, len(r.Series), bad, shortened)
	},

	// coverage：抓取型配方的产出条数不为零
	"coverage": func(r Result) (bool, string) {
		return len(r.Records) > 0, fmt.Sprintf("产出记录 %d 条；序列点 %d 个",
			len(r.Records), len(r.Series))
	},
}

// BlockedCriteria 列出被挡时一律判不通过的标准：这些标准读的是数据本身，没数据就无从判。
var blockedCriteria = []string{"series-window", "values-numeric", "fields", "provenance", "coverage"}

// JudgeAll 按契约顺序判每一条，返回顺序与契约一致。
func JudgeAll(criteria []string, result Result) []Judgment {
	judgments := make([]Judgment, 0, len(criteria))
	for _, criterion := range criteria {
		judge, known := judges[criterion]
		if !known {
			judgments = append(judgments, Judgment{
				Criterion: criterion,
				Passed:    false,
				Evidence:  fmt.Sprintf("验证方未实现标准 %s 的判定：契约先改了，验证实现要跟上", criterion),
			})
			continue
		}
		if result.Blocked && isBlockedCriterion(criterion) {
			judgments = append(judgments, Judgment{
				Criterion: criterion,
				Passed:    false,
				Evidence:  fmt.Sprintf("%s；这一轮没有产出可判 %s，属环境抖动不是能力缺陷", result.BlockedEvidence(), criterion),
			})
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

func firstPeriod(points []SeriesPoint) string {
	if len(points) == 0 {
		return "—"
	}
	return points[0].Period
}

func lastPeriod(points []SeriesPoint) string {
	if len(points) == 0 {
		return "—"
	}
	return points[len(points)-1].Period
}

// missingMonths 检查最近 window 个月里缺哪些期别（按最后一点往前推）。
func missingMonths(points []SeriesPoint, window int) []string {
	if len(points) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(points))
	for _, point := range points {
		seen[point.Period] = struct{}{}
	}
	last := points[len(points)-1].Period
	year, month := 0, 0
	if _, err := fmt.Sscanf(last, "%d-%d", &year, &month); err != nil {
		return []string{last}
	}
	missing := make([]string, 0, window)
	for i := 0; i < window; i++ {
		key := fmt.Sprintf("%04d-%02d", year, month)
		if _, ok := seen[key]; !ok {
			missing = append(missing, key)
		}
		month--
		if month == 0 {
			month = 12
			year--
		}
	}
	return missing
}
