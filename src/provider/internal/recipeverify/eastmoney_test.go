package recipeverify

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const eastmoneyFixture = `{"version":"x","result":{"pages":114,"count":227,"data":[
{"REPORT_DATE":"2026-11-01 00:00:00","TIME":"2026年11月份","NATIONAL_SAME":0.6,"NATIONAL_BASE":100.6,
 "NATIONAL_SEQUENTIAL":-0.2,"NATIONAL_ACCUMULATE":100.9,"CITY_BASE":100.7,"RURAL_BASE":100.6},
{"REPORT_DATE":"2026-10-01 00:00:00","TIME":"2026年10月份","NATIONAL_SAME":0.7,"NATIONAL_BASE":100.7}
]},"success":true}`

func TestParseEastmoneySeries(t *testing.T) {
	points, err := ParseEastmoneySeries([]byte(eastmoneyFixture), eastmoneyIndicator, eastmoneyUnit)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	if len(points) != 2 {
		t.Fatalf("期望 2 个点，得到 %d", len(points))
	}
	// 按时间升序：最新一期在最后
	last := points[len(points)-1]
	if last.Period != "2026-11" || last.Value != 100.6 || last.Raw != "100.6" {
		t.Fatalf("最新一期不对: %+v", last)
	}
	if last.Source != eastmoneySource || last.Unit != eastmoneyUnit {
		t.Fatalf("来源或口径不对: %+v", last)
	}
}

func TestParseEastmoneySeriesRejectsEmptyResult(t *testing.T) {
	_, err := ParseEastmoneySeries([]byte(`{"success":false,"message":"报表配置不存在, X","result":null}`), "x", "y")
	if err == nil || !strings.Contains(err.Error(), "报表配置不存在") {
		t.Fatalf("期望带上接口原话的报错，得到 %v", err)
	}
}

func TestParseEastmoneySeriesKeepsRawLiteral(t *testing.T) {
	raw := `{"success":true,"result":{"data":[{"REPORT_DATE":"2026-09-01 00:00:00","NATIONAL_BASE":99.90}]}}`
	points, err := ParseEastmoneySeries([]byte(raw), "x", "y")
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	if points[0].Raw != "99.90" {
		t.Fatalf("原始值应保留接口字面量 99.90，得到 %q", points[0].Raw)
	}
	if points[0].Value != 99.9 {
		t.Fatalf("解析值不对: %v", points[0].Value)
	}
}

func TestEastmoneyCollectorBlockedOnNon200(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	defer server.Close()
	setEastmoneyQuery(server.URL)
	defer setEastmoneyQuery("https://datacenter-web.eastmoney.com/api/data/v1/get")

	result, err := eastmoneyCollector{}.Collect(context.Background(), NewFetcher(), nil)
	if err != nil {
		t.Fatalf("被挡不该当错误: %v", err)
	}
	if !result.Blocked || !strings.Contains(result.BlockedWhy, "403") {
		t.Fatalf("期望记被挡并写明状态，得到 %+v", result)
	}
}

func TestEastmoneyProvenanceRequiresReprintChain(t *testing.T) {
	result := Result{Series: []SeriesPoint{
		{Period: "2026-11", Indicator: eastmoneyIndicator, Value: 100.6, Unit: eastmoneyUnit, Raw: "100.6", Source: "国家统计局"},
	}}
	passed, evidence := eastmoneyJudges["provenance"](result)
	if passed {
		t.Fatalf("只写国家统计局、漏转载链路应判不通过，证据: %s", evidence)
	}
	if !strings.Contains(evidence, "漏写转载链路") {
		t.Fatalf("证据要说明漏了什么，得到 %s", evidence)
	}

	result.Series[0].Source = eastmoneySource
	passed, evidence = eastmoneyJudges["provenance"](result)
	if !passed {
		t.Fatalf("写全转载链路应通过，证据: %s", evidence)
	}
}
