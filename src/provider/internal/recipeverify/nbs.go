package recipeverify

// 国家统计局「国家数据」平台：CPI 月度指数采集与判定。
//
// 走平台的 QueryData 接口（dbcode=hgyd 月度），拿居民消费价格指数的月度序列。
// 站点对非浏览器来源有 WAF 规则（UrlACL），接口可能直接回 403：这种情况记「被挡」并写明
// 状态与 IP 级规则，不当成数据缺陷——同一台机器换个出口可能就通。

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
)

const (
	nbsHome      = "https://data.stats.gov.cn/"
	nbsSource    = "国家统计局 国家数据平台"
	nbsUnitCPI   = "上年同月=100"
	nbsCPICode   = "A0101"
	nbsWindow    = 12
	nbsIndicator = "居民消费价格指数"
)

// nbsQuery 是取数接口地址；测试可替换成假服务。
var nbsQuery = "https://data.stats.gov.cn/easyquery.htm"

func setNBSQuery(value string) { nbsQuery = value }

// nbsQueryURL 拼出一次取数请求。
func nbsQueryURL(indicator string) string {
	dfwds := fmt.Sprintf(`[{"wdcode":"zb","valuecode":"%s"}]`, indicator)
	query := url.Values{}
	query.Set("m", "QueryData")
	query.Set("dbcode", "hgyd") // 月度
	query.Set("rowcode", "zb")
	query.Set("colcode", "sj")
	query.Set("wds", "[]")
	query.Set("dfwds", dfwds)
	return nbsQuery + "?" + query.Encode()
}

// nbsPayload 是 QueryData 的返回骨架；多余字段不解析，结构对不上就当解析失败。
type nbsPayload struct {
	ReturnCode int `json:"returncode"`
	ReturnData struct {
		DataNodes []struct {
			Code string `json:"code"`
			Data struct {
				Data    float64 `json:"data"`
				StrData string  `json:"strdata"`
				HasData bool    `json:"hasdata"`
			} `json:"data"`
			Wds []struct {
				WdCode    string `json:"wdcode"`
				ValueCode string `json:"valuecode"`
			} `json:"wds"`
		} `json:"datanodes"`
	} `json:"returndata"`
}

// ParseNBSSeries 把接口返回解析成时间序列点，按时间升序。
func ParseNBSSeries(raw []byte, indicator, unit string) ([]SeriesPoint, error) {
	var payload nbsPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, fmt.Errorf("接口返回不是预期 JSON: %w", err)
	}
	if len(payload.ReturnData.DataNodes) == 0 {
		return nil, fmt.Errorf("接口返回没有 datanodes：指标码或参数可能不对")
	}

	points := make([]SeriesPoint, 0, len(payload.ReturnData.DataNodes))
	for _, node := range payload.ReturnData.DataNodes {
		period := ""
		for _, wd := range node.Wds {
			if wd.WdCode == "sj" && len(wd.ValueCode) == 6 {
				period = wd.ValueCode[:4] + "-" + wd.ValueCode[4:]
			}
		}
		if period == "" {
			continue
		}
		value := node.Data.Data
		rawValue := node.Data.StrData
		if rawValue == "" && node.Data.HasData {
			rawValue = fmt.Sprintf("%g", value)
		}
		points = append(points, SeriesPoint{
			Period:    period,
			Indicator: indicator,
			Value:     value,
			Unit:      unit,
			Raw:       rawValue,
			Source:    nbsSource,
		})
	}
	if len(points) == 0 {
		return nil, fmt.Errorf("接口返回的 datanodes 里没有可用的期别字段")
	}
	sort.Slice(points, func(i, j int) bool { return points[i].Period < points[j].Period })
	return points, nil
}

// nbsCollector 采 CPI 月度序列。
type nbsCollector struct{}

func (nbsCollector) Collect(ctx context.Context, fetcher Fetcher, _ []string) (Result, error) {
	result := Result{Keywords: []string{nbsCPICode}}

	requestURL := nbsQueryURL(nbsCPICode)
	probe, body := fetcher.Get(ctx, requestURL)
	result.Probe = probe
	if probe.Status != http.StatusOK {
		result.Blocked = true
		switch {
		case probe.Err != "":
			result.BlockedWhy = fmt.Sprintf("取数接口请求失败（%s）", probe.Err)
		default:
			result.BlockedWhy = fmt.Sprintf("取数接口返回 %d（站点 WAF 按 UrlACL 拦非浏览器来源），不是数据",
				probe.Status)
		}
		return result, nil
	}

	points, err := ParseNBSSeries([]byte(body), nbsIndicator, nbsUnitCPI)
	if err != nil {
		return result, fmt.Errorf("解析失败: %w", err)
	}
	result.Series = points
	return result, nil
}

// nbsJudges 是 CPI 配方的判定集：id 由契约给，这里登记每个 id 怎么判。
var nbsJudges = map[string]Judge{
	"reachable": func(r Result) (bool, string) {
		evidence := fmt.Sprintf("%s → %d（%dms）；解析出 %d 个月度点",
			nbsQuery, r.Probe.Status, r.Probe.Ms, len(r.Series))
		if r.Blocked {
			evidence += "；" + r.BlockedEvidence()
		}
		return r.Probe.Status == http.StatusOK && len(r.Series) > 0, evidence
	},

	"series-window": func(r Result) (bool, string) {
		if len(r.Series) == 0 {
			return false, "没有序列点可查窗口"
		}
		gaps := missingMonths(r.Series, nbsWindow)
		if len(gaps) > 0 {
			return false, fmt.Sprintf("以 %s 为末点往前 %d 个月，缺 %d 个期别：%s（共 %d 个点）",
				lastPeriod(r.Series), nbsWindow, len(gaps), strings.Join(gaps, "、"), len(r.Series))
		}
		return true, fmt.Sprintf("近 %d 个月齐全，%s 至 %s，无缺口", nbsWindow, firstPeriod(r.Series), lastPeriod(r.Series))
	},

	"values-numeric": func(r Result) (bool, string) {
		if len(r.Series) == 0 {
			return false, "没有序列点可判数值"
		}
		missing, unparsable := 0, 0
		for _, point := range r.Series {
			if point.Raw == "" || point.Raw == "—" || point.Raw == "-" {
				missing++
				continue
			}
			if point.Value == 0 {
				unparsable++
			}
		}
		return missing == 0 && unparsable == 0, fmt.Sprintf(
			"共 %d 个点；缺测 %d 个；数值解析失败 %d 个", len(r.Series), missing, unparsable)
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

	"provenance": func(r Result) (bool, string) {
		if len(r.Series) == 0 {
			return false, "没有序列点可核来源"
		}
		bad := 0
		for _, point := range r.Series {
			if point.Source != nbsSource {
				bad++
			}
		}
		return bad == 0, fmt.Sprintf("来源标注恒为「%s」的点占 %d/%d，异常 %d 个",
			nbsSource, len(r.Series)-bad, len(r.Series), bad)
	},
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
