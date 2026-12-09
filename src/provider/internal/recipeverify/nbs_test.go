package recipeverify

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// nbsPayloadSample 按 QueryData 的真实返回骨架造 12 个月的点：wds 里 sj 是期别，data.strdata 是原值。
func nbsPayloadSample() string {
	months := []string{"202512", "202601", "202602", "202603", "202604", "202605", "202606", "202607", "202608", "202609", "202610", "202611"}
	nodes := make([]string, 0, len(months))
	for i, month := range months {
		nodes = append(nodes, `{"code":"zb.A0101_sj.`+month+`","data":{"data":`+
			[]string{"101.5", "102.1", "101.8", "102.3", "101.9", "102.0", "101.7", "102.2", "101.6", "102.4", "101.9", "102.1"}[i]+
			`,"strdata":"`+[]string{"101.5", "102.1", "101.8", "102.3", "101.9", "102.0", "101.7", "102.2", "101.6", "102.4", "101.9", "102.1"}[i]+
			`","hasdata":true},"wds":[{"wdcode":"zb","valuecode":"A0101"},{"wdcode":"sj","valuecode":"`+month+`"}]}`)
	}
	return `{"returncode":200,"returndata":{"datanodes":[` + strings.Join(nodes, ",") + `]}}`
}

func TestParseNBSSeriesSortedWithUnitAndSource(t *testing.T) {
	points, err := ParseNBSSeries([]byte(nbsPayloadSample()), nbsIndicator, nbsUnitCPI)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	if len(points) != 12 {
		t.Fatalf("应有 12 个月度点，实际 %d", len(points))
	}
	if points[0].Period != "2025-12" || points[11].Period != "2026-11" {
		t.Errorf("期别要按时间升序并转成 YYYY-MM，实际 %s … %s", points[0].Period, points[11].Period)
	}
	if points[0].Unit != nbsUnitCPI || points[0].Source != nbsSource {
		t.Errorf("口径与来源要写死在点上，实际 unit=%q source=%q", points[0].Unit, points[0].Source)
	}
	if points[0].Value != 101.5 {
		t.Errorf("数值要解析成浮点，实际 %v", points[0].Value)
	}
}

func TestParseNBSSeriesRejectsUnexpectedShape(t *testing.T) {
	if _, err := ParseNBSSeries([]byte(`{"returncode":403}`), nbsIndicator, nbsUnitCPI); err == nil {
		t.Error("没有 datanodes 要报错，不能当成空序列放过")
	}
	if _, err := ParseNBSSeries([]byte(`<html>403</html>`), nbsIndicator, nbsUnitCPI); err == nil {
		t.Error("返回不是 JSON 要报错")
	}
}

func TestNBSJudgesPassOnCompleteSeries(t *testing.T) {
	points, err := ParseNBSSeries([]byte(nbsPayloadSample()), nbsIndicator, nbsUnitCPI)
	if err != nil {
		t.Fatal(err)
	}
	result := Result{Recipe: "nbs-cpi-index", Probe: Probe{Status: 200, Ms: 300}, Series: points}

	judgments := JudgeAll([]string{"reachable", "series-window", "values-numeric", "fields", "provenance"}, result, "nbs-cpi-index")
	for _, judgment := range judgments {
		if !judgment.Passed {
			t.Errorf("%s 应通过，证据：%s", judgment.Criterion, judgment.Evidence)
		}
	}
}

func TestNBSJudgesReportMissingMonth(t *testing.T) {
	points, err := ParseNBSSeries([]byte(nbsPayloadSample()), nbsIndicator, nbsUnitCPI)
	if err != nil {
		t.Fatal(err)
	}
	// 抽掉 2026-06，模拟该月缺报
	gapped := make([]SeriesPoint, 0, len(points)-1)
	for _, point := range points {
		if point.Period == "2026-06" {
			continue
		}
		gapped = append(gapped, point)
	}
	result := Result{Recipe: "nbs-cpi-index", Probe: Probe{Status: 200}, Series: gapped}

	window := findJudgment(t, JudgeAll([]string{"series-window"}, result, "nbs-cpi-index"), "series-window")
	if window.Passed {
		t.Error("缺一个月要判不通过")
	}
	if !strings.Contains(window.Evidence, "2026-06") {
		t.Errorf("证据要点名缺哪个月，实际 %q", window.Evidence)
	}
}

func TestNBSJudgesReportMissingValue(t *testing.T) {
	payload := strings.Replace(nbsPayloadSample(), `"data":{"data":101.5,"strdata":"101.5","hasdata":true}`, `"data":{"data":0,"strdata":"—","hasdata":false}`, 1)
	points, err := ParseNBSSeries([]byte(payload), nbsIndicator, nbsUnitCPI)
	if err != nil {
		t.Fatal(err)
	}
	result := Result{Recipe: "nbs-cpi-index", Probe: Probe{Status: 200}, Series: points}

	values := findJudgment(t, JudgeAll([]string{"values-numeric"}, result, "nbs-cpi-index"), "values-numeric")
	if values.Passed {
		t.Error("出现缺测点要判不通过")
	}
	if !strings.Contains(values.Evidence, "缺测 1 个") {
		t.Errorf("证据要写缺测个数，实际 %q", values.Evidence)
	}
}

func TestNBSCollectorMarksWAFBlock(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`<html>403 Forbidden Client IP: 1.2.3.4 eventID: waf</html>`))
	}))
	defer server.Close()

	original := nbsQuery
	defer func() { setNBSQuery(original) }()
	setNBSQuery(server.URL)

	result, err := nbsCollector{}.Collect(context.Background(), NewFetcher(), nil)
	if err != nil {
		t.Fatalf("被挡不是跑批失败: %v", err)
	}
	if !result.Blocked {
		t.Fatal("403 要记成被挡")
	}
	if !strings.Contains(result.BlockedWhy, "403") {
		t.Errorf("被挡原因要带状态码，实际 %q", result.BlockedWhy)
	}

	reachable := findJudgment(t, JudgeAll([]string{"reachable"}, result, "nbs-cpi-index"), "reachable")
	if reachable.Passed || !strings.Contains(reachable.Evidence, "被挡") {
		t.Errorf("被挡时 reachable 判不通过并写明被挡，实际 %+v", reachable)
	}
}
