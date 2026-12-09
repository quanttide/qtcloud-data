package recipeverify

import (
	"fmt"
	"strings"
	"testing"
)

// monthSeries 造连续 n 个月的序列点，末点固定 2026-11。
func monthSeries(n int, source string) []SeriesPoint {
	points := make([]SeriesPoint, 0, n)
	year, month := 2026, 11
	for i := 0; i < n; i++ {
		points = append([]SeriesPoint{{
			Period:    fmt.Sprintf("%04d-%02d", year, month),
			Indicator: "居民消费价格指数（全国，同比）",
			Value:     100.6,
			Unit:      "上年同月=100",
			Source:    source,
			Raw:       "100.6",
		}}, points...)
		month--
		if month == 0 {
			month = 12
			year--
		}
	}
	return points
}

const reprintedSource = "国家统计局（东方财富数据中心转载）"

// healthySeries 是一轮正常取数的结果：12 期连续、字段齐、来源写全转载链路。
func healthySeries() Result {
	return Result{
		Recipe:       "test-recipe",
		Probe:        Probe{URL: "python3 fetch_cpi.py --stdout", Status: 200, Ms: 120},
		Series:       monthSeries(12, reprintedSource),
		Window:       12,
		ExpectSource: reprintedSource,
	}
}

func TestJudgeAllPassesOnHealthySeries(t *testing.T) {
	criteria := []string{"reachable", "series-window", "values-numeric", "fields", "provenance"}
	judgments := JudgeAll(criteria, healthySeries())
	if len(judgments) != len(criteria) {
		t.Fatalf("判定条数要与契约一致，实际 %d", len(judgments))
	}
	for _, judgment := range judgments {
		if !judgment.Passed {
			t.Errorf("%s 应通过，证据: %s", judgment.Criterion, judgment.Evidence)
		}
		if judgment.Evidence == "" {
			t.Errorf("%s 没留证据", judgment.Criterion)
		}
	}
}

func TestJudgeWindowUsesDeclaredValue(t *testing.T) {
	result := healthySeries()
	result.Window = 6
	passed, evidence := judges["series-window"](result)
	if !passed {
		t.Fatalf("声明的窗口是 6 个月，12 个点应通过，证据: %s", evidence)
	}
	if !strings.Contains(evidence, "近 6 个月齐全") {
		t.Errorf("证据要按声明的窗口算，实际 %q", evidence)
	}

	// 窗口改成 24 个月，明显不够 → 不通过
	result.Window = 24
	passed, evidence = judges["series-window"](result)
	if passed {
		t.Fatalf("24 个月窗口只有 12 个点应判不通过，证据: %s", evidence)
	}
	if !strings.Contains(evidence, "缺 12 个期别") {
		t.Errorf("证据要列出缺多少期，实际 %q", evidence)
	}

	// 没声明窗口：工具不替配方猜
	result.Window = 0
	passed, evidence = judges["series-window"](result)
	if passed || !strings.Contains(evidence, "没有声明窗口") {
		t.Errorf("缺窗口声明要如实报，实际 passed=%v 证据 %q", passed, evidence)
	}
}

func TestJudgeProvenanceCatchesShortenedSource(t *testing.T) {
	result := healthySeries()
	result.Series = monthSeries(12, "国家统计局")
	passed, evidence := judges["provenance"](result)
	if passed {
		t.Fatal("只写一手来源、漏转载链路应判不通过")
	}
	if !strings.Contains(evidence, "漏写转载链路 12 个") {
		t.Errorf("证据要点出漏写转载的条数，实际 %q", evidence)
	}

	// 配方没声明来源串时也不放过
	result.ExpectSource = ""
	passed, evidence = judges["provenance"](result)
	if passed || !strings.Contains(evidence, "没有声明来源串") {
		t.Errorf("缺来源声明要如实报，实际 %q", evidence)
	}
}

func TestJudgeFieldsCatchesRecordGaps(t *testing.T) {
	result := Result{Records: []Record{
		{Title: "有标题", Href: "https://example.com/a", Date: "2026-12-01"},
		{Title: "", Href: "https://example.com/b"},
	}}
	passed, evidence := judges["fields"](result)
	if passed {
		t.Fatal("有记录缺标题应判不通过")
	}
	if !strings.Contains(evidence, "缺字段的 1 条") {
		t.Errorf("证据要点出缺字段条数，实际 %q", evidence)
	}
}

func TestJudgeAllMarksBlockedNotFailedAsCapability(t *testing.T) {
	result := healthySeries()
	result.Series = nil
	result.Blocked = true
	result.BlockedWhy = "取数入口返回 403（站点 WAF 按 UrlACL 拦）"

	judgments := JudgeAll([]string{"reachable", "series-window", "fields"}, result)
	if len(judgments) != 3 {
		t.Fatalf("三条标准都要判，实际 %d", len(judgments))
	}
	for _, judgment := range judgments {
		if judgment.Passed {
			t.Errorf("%s 被挡时不能判通过", judgment.Criterion)
		}
		if !strings.Contains(judgment.Evidence, "被挡：") {
			t.Errorf("%s 的证据要写明被挡，实际 %q", judgment.Criterion, judgment.Evidence)
		}
	}
}

func TestJudgeAllReportsUnknownCriterion(t *testing.T) {
	judgments := JudgeAll([]string{"latency"}, healthySeries())
	if len(judgments) != 1 || judgments[0].Passed {
		t.Fatalf("未实现的标准要判不通过，实际 %+v", judgments)
	}
	if !strings.Contains(judgments[0].Evidence, "未实现") {
		t.Errorf("要说明是验证方未实现，实际 %q", judgments[0].Evidence)
	}
}
