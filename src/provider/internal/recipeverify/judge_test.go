package recipeverify

import (
	"strings"
	"testing"
)

// 一轮正常采集：中国站 200，抓到 3 条命中，字段齐。
func healthyResult() Result {
	records := []Record{
		{Entry: Entry{Href: "https://www.mckinsey.com.cn/a/", Title: "品牌营销的三步走：从定位到复购"}, Date: "2026-12-03", Topic: "品牌/营销"},
		{Entry: Entry{Href: "https://www.mckinsey.com.cn/b/", Title: "消费者体验设计：把客户旅程拆成节点"}, Date: "2026-11-28", Topic: "消费/体验"},
		{Entry: Entry{Href: "https://www.mckinsey.com.cn/c/", Title: "客户运营体系：从增长漏斗到留存"}, Date: "2026-11-20", Topic: "客户/增长"},
	}
	hits := make([]Entry, 0, len(records))
	for _, record := range records {
		hits = append(hits, record.Entry)
	}
	return Result{
		Recipe:   "market-management",
		Intl:     Probe{URL: "https://www.mckinsey.com/insights", Status: 0, Ms: 20000, Err: "timeout"},
		CN:       Probe{URL: "https://www.mckinsey.com.cn/insights/", Status: 200, Ms: 800},
		CNBody:   strings.Join([]string{records[0].Href, records[1].Href, records[2].Href}, "\n"),
		Entries:  append(hits, Entry{Href: "https://www.mckinsey.com.cn/x/", Title: "供应链展望：全球制造业的重构与再平衡"}),
		Hits:     hits,
		Records:  records,
		Keywords: []string{"品牌", "营销", "消费", "增长", "客户", "体验"},
	}
}

func findJudgment(t *testing.T, judgments []Judgment, criterion string) Judgment {
	t.Helper()
	for _, judgment := range judgments {
		if judgment.Criterion == criterion {
			return judgment
		}
	}
	t.Fatalf("没有 %s 的判定", criterion)
	return Judgment{}
}

func TestJudgeAllPassesOnHealthyRun(t *testing.T) {
	criteria := []string{"reachable", "url-intact", "coverage", "fields", "no-body"}
	judgments := JudgeAll(criteria, healthyResult(), "")

	if len(judgments) != 5 {
		t.Fatalf("应按契约顺序判 5 条，实际 %d 条", len(judgments))
	}
	for _, judgment := range judgments {
		if !judgment.Passed {
			t.Errorf("%s 应通过，证据：%s", judgment.Criterion, judgment.Evidence)
		}
		if strings.TrimSpace(judgment.Evidence) == "" {
			t.Errorf("%s 缺证据：没留证的判定等于没判", judgment.Criterion)
		}
	}
	if got := findJudgment(t, judgments, "reachable").Evidence; !strings.Contains(got, "国际站") {
		t.Errorf("reachable 证据要写两个站点的状态，实际 %q", got)
	}
}

func TestJudgeAllRecordsFailures(t *testing.T) {
	result := healthyResult()
	result.Records[1].Date = ""
	result.Hits = append(result.Hits, Entry{Href: "https://www.mckinsey.com.cn/d/", Title: "多出的一条命中"})
	result.CNBody = result.CNBody[:10] // 链接不再逐字出现在列表页里

	judgments := JudgeAll([]string{"reachable", "url-intact", "coverage", "fields", "no-body"}, result, "")

	if findJudgment(t, judgments, "url-intact").Passed {
		t.Error("链接与列表页不一致时 url-intact 必须判不通过")
	}
	if findJudgment(t, judgments, "coverage").Passed {
		t.Error("命中数与产出条数不等时 coverage 必须判不通过")
	}
	fields := findJudgment(t, judgments, "fields")
	if fields.Passed {
		t.Error("有记录缺发布日期时 fields 必须判不通过")
	}
	if !strings.Contains(fields.Evidence, "缺字段 1 条") {
		t.Errorf("fields 证据要写缺字段条数，实际 %q", fields.Evidence)
	}
	if findJudgment(t, judgments, "reachable").Passed == false {
		t.Error("列表页仍 200，reachable 不应受字段缺失影响")
	}
}

func TestJudgeAllMarksBlockedNotFailedAsCapability(t *testing.T) {
	result := healthyResult()
	result.CN = Probe{URL: "https://www.mckinsey.com.cn/insights/", Status: 567, Ms: 700}
	result.Entries, result.Hits, result.Records = nil, nil, nil
	result.CNBody = "<html>安全验证</html>"
	result.Blocked = true
	result.BlockedWhy = "中国站返回 567，不是列表页（安全验证页 / 被挡）"

	judgments := JudgeAll([]string{"reachable", "url-intact", "coverage", "fields", "no-body"}, result, "")

	for _, criterion := range []string{"reachable", "url-intact", "coverage", "fields"} {
		judgment := findJudgment(t, judgments, criterion)
		if judgment.Passed {
			t.Errorf("%s 被挡时应判不通过", criterion)
		}
		if !strings.Contains(judgment.Evidence, "被挡") || !strings.Contains(judgment.Evidence, "567") {
			t.Errorf("%s 的证据要写明被挡与状态码，不能笼统写不通过，实际 %q", criterion, judgment.Evidence)
		}
	}
	// no-body 判的是产出字段集合，与被挡无关
	if !findJudgment(t, judgments, "no-body").Passed {
		t.Error("no-body 只看字段集合，被挡也应通过")
	}
}

func TestJudgeAllReportsUnknownCriterion(t *testing.T) {
	judgments := JudgeAll([]string{"reachable", "latency"}, healthyResult(), "")

	unknown := findJudgment(t, judgments, "latency")
	if unknown.Passed {
		t.Error("契约里有、验证方没实现的标准不能判通过")
	}
	if !strings.Contains(unknown.Evidence, "未实现") {
		t.Errorf("要写明未实现，实际 %q", unknown.Evidence)
	}
}
