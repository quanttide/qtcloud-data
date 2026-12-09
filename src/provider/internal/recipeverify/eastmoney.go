package recipeverify

// 东方财富数据中心：CPI 月度指数采集与判定。
//
// 换源的原因是国家统计局的取数接口在本网络被 WAF 按 URL 规则（UrlACL）一律 403，
// 无头浏览器访问同一地址也是 403——不是 UA 或指纹问题，是那条路径对所有非白名单来源封闭。
// 东方财富数据中心转载国家统计局月度数据，接口无鉴权、一次可拉全量，可用它验证配方的判定链。
//
// 代价是来源从一手变二手：来源标注必须写清「国家统计局（东方财富数据中心转载）」，
// 只写「国家统计局」等于把转载抹成原发，验收标准 provenance 会判不通过。

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
)

const (
	eastmoneySource    = "国家统计局（东方财富数据中心转载）"
	eastmoneyUnit      = "上年同月=100"
	eastmoneyReport    = "RPT_ECONOMY_CPI"
	eastmoneyIndicator = "居民消费价格指数（全国，同比）"
	eastmoneyWindow    = 12
	eastmoneyPageSize  = 12
)

// eastmoneyQuery 是转载库的取数接口；测试可替换成假服务。
var eastmoneyQuery = "https://datacenter-web.eastmoney.com/api/data/v1/get"

func setEastmoneyQuery(value string) { eastmoneyQuery = value }

// eastmoneyQueryURL 拼出一次取数请求：按报告期倒序取前若干期。
func eastmoneyQueryURL(pageSize int) string {
	query := url.Values{}
	query.Set("reportName", eastmoneyReport)
	query.Set("columns", "ALL")
	query.Set("pageNumber", "1")
	query.Set("pageSize", fmt.Sprintf("%d", pageSize))
	query.Set("sortColumns", "REPORT_DATE")
	query.Set("sortTypes", "-1")
	return eastmoneyQuery + "?" + query.Encode()
}

// eastmoneyPayload 是接口返回骨架；result 为空时 success=false 且 message 说明原因。
type eastmoneyPayload struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Result  *struct {
		Count int `json:"count"`
		Data  []struct {
			ReportDate   string      `json:"REPORT_DATE"`
			Time         string      `json:"TIME"`
			NationalSame json.Number `json:"NATIONAL_SAME"`
			NationalBase json.Number `json:"NATIONAL_BASE"`
		} `json:"data"`
	} `json:"result"`
}

// ParseEastmoneySeries 把转载库返回解析成时间序列点，按时间升序。
// 数值取全国同比指数（NATIONAL_BASE，上年同月=100），原始值用接口返回的字面量，不重算。
func ParseEastmoneySeries(raw []byte, indicator, unit string) ([]SeriesPoint, error) {
	var payload eastmoneyPayload
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber() // 保住接口返回的数字字面量，"100.6" 不被改写成 100.6
	if err := decoder.Decode(&payload); err != nil {
		return nil, fmt.Errorf("接口返回不是预期 JSON: %w", err)
	}
	if payload.Result == nil || len(payload.Result.Data) == 0 {
		message := payload.Message
		if message == "" {
			message = "result 为空"
		}
		return nil, fmt.Errorf("接口没有返回数据：%s", message)
	}

	points := make([]SeriesPoint, 0, len(payload.Result.Data))
	for _, row := range payload.Result.Data {
		period := row.ReportDate
		if len(period) >= 7 {
			period = period[:7]
		}
		if len(period) != 7 { // 形如 2026-11 才认
			continue
		}
		value, err := row.NationalBase.Float64()
		if err != nil {
			continue
		}
		points = append(points, SeriesPoint{
			Period:    period,
			Indicator: indicator,
			Value:     value,
			Unit:      unit,
			Raw:       row.NationalBase.String(),
			Source:    eastmoneySource,
		})
	}
	if len(points) == 0 {
		return nil, fmt.Errorf("接口返回的 data 里没有可用的报告期与数值")
	}
	sort.Slice(points, func(i, j int) bool { return points[i].Period < points[j].Period })
	return points, nil
}

// eastmoneyCollector 采 CPI 月度序列。
type eastmoneyCollector struct{}

func (eastmoneyCollector) Collect(ctx context.Context, fetcher Fetcher, _ []string) (Result, error) {
	result := Result{Keywords: []string{eastmoneyReport}}

	requestURL := eastmoneyQueryURL(eastmoneyPageSize)
	probe, body := fetcher.Get(ctx, requestURL)
	result.Probe = probe
	if probe.Status != http.StatusOK {
		result.Blocked = true
		if probe.Err != "" {
			result.BlockedWhy = fmt.Sprintf("取数接口请求失败（%s）", probe.Err)
		} else {
			result.BlockedWhy = fmt.Sprintf("取数接口返回 %d", probe.Status)
		}
		return result, nil
	}

	points, err := ParseEastmoneySeries([]byte(body), eastmoneyIndicator, eastmoneyUnit)
	if err != nil {
		return result, fmt.Errorf("解析失败: %w", err)
	}
	result.Series = points
	return result, nil
}

// eastmoneyJudges 是 CPI 配方的判定集：id 由契约给，这里登记每个 id 怎么判。
var eastmoneyJudges = map[string]Judge{
	"reachable": func(r Result) (bool, string) {
		evidence := fmt.Sprintf("%s → %d（%dms）；解析出 %d 个月度点",
			eastmoneyQuery, r.Probe.Status, r.Probe.Ms, len(r.Series))
		if r.Blocked {
			evidence += "；" + r.BlockedEvidence()
		}
		return r.Probe.Status == http.StatusOK && len(r.Series) > 0, evidence
	},

	"series-window": func(r Result) (bool, string) {
		if len(r.Series) == 0 {
			return false, "没有序列点可查窗口"
		}
		gaps := missingMonths(r.Series, eastmoneyWindow)
		if len(gaps) > 0 {
			return false, fmt.Sprintf("以 %s 为末点往前 %d 个月，缺 %d 个期别：%s（共 %d 个点）",
				lastPeriod(r.Series), eastmoneyWindow, len(gaps), strings.Join(gaps, "、"), len(r.Series))
		}
		return true, fmt.Sprintf("近 %d 个月齐全，%s 至 %s，无缺口（共 %d 个点）",
			eastmoneyWindow, firstPeriod(r.Series), lastPeriod(r.Series), len(r.Series))
	},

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
		sample := "—"
		if len(r.Series) > 0 {
			last := r.Series[len(r.Series)-1]
			sample = fmt.Sprintf("%s 原始值 %s → %g", last.Period, last.Raw, last.Value)
		}
		return missing == 0 && unparsable == 0, fmt.Sprintf(
			"共 %d 个点；缺测 %d 个；数值解析失败 %d 个；样本 %s", len(r.Series), missing, unparsable, sample)
	},

	"fields": func(r Result) (bool, string) {
		if len(r.Series) == 0 {
			return false, "没有序列点可数字段"
		}
		missing := 0
		for _, point := range r.Series {
			if point.Period == "" || point.Indicator == "" || point.Unit == "" || point.Source == "" || point.Raw == "" {
				missing++
			}
		}
		return missing == 0, fmt.Sprintf("共 %d 个点；期别/指标/数值/口径/来源缺任一项的 %d 个", len(r.Series), missing)
	},

	// provenance：转载链路要写全，只写「国家统计局」等于把二手当一手
	"provenance": func(r Result) (bool, string) {
		if len(r.Series) == 0 {
			return false, "没有序列点可核来源"
		}
		bad, firstPartyOnly := 0, 0
		for _, point := range r.Series {
			if point.Source != eastmoneySource {
				bad++
			}
			if strings.Contains(point.Source, "国家统计局") && !strings.Contains(point.Source, "转载") {
				firstPartyOnly++
			}
		}
		return bad == 0 && firstPartyOnly == 0, fmt.Sprintf(
			"来源标注恒为「%s」的点 %d/%d；漏写转载链路的 %d 个", eastmoneySource, len(r.Series)-bad, len(r.Series), firstPartyOnly)
	},
}
