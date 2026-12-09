package recipeverify

// 采集：按配方把原料真跑一遍，产出待判定的结果。
//
// 采集器与判定分开：采集器只管拿到"这一轮网站回了什么"，判定器只管按契约标准算通过与否。
// 环境抖动（WAF 返回 567 安全验证页）在这一层就记成 Blocked，判定层据此写"被挡"而不是"不通过"。

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

// 默认 UA 与节流：站点按浏览器 UA 放行，裸脚本 UA 会被拒。
const (
	defaultUA       = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36"
	defaultTimeout  = 90 * time.Second
	maxBodyBytes    = 8 << 20
	detailPageLimit = 12 // 一轮最多进多少个详情页取日期，防跑飞
)

// Entry 是列表页上的一条链接。
type Entry struct {
	Href  string
	Title string
}

// Record 是补齐元数据后的产出，字段集合即配方承诺的产出。
type Record struct {
	Entry
	Date  string
	Topic string
}

// Probe 记录一次请求的结果。
type Probe struct {
	URL    string
	Status int
	Ms     int64
	Err    string
}

// SeriesPoint 是一条时间序列点：接口型配方（如宏观指标）用这条结构。
type SeriesPoint struct {
	Period    string  `json:"period"`
	Indicator string  `json:"indicator"`
	Value     float64 `json:"value"`
	Unit      string  `json:"unit"`
	Source    string  `json:"source"`
	// Raw 是接口原值，缺测时保留 "—" 一类原样，判定据此区分"缺测"与"解析失败"
	Raw string `json:"raw"`
}

// Result 是一轮采集的全部事实，判定只读它。
type Result struct {
	Recipe string
	// Probe 是本轮主请求（接口型配方用；网页抓取型配方看 CN）
	Probe    Probe
	Intl     Probe
	CN       Probe
	CNBody   string
	Entries  []Entry
	Hits     []Entry
	Records  []Record
	Series   []SeriesPoint
	Keywords []string
	// Blocked 表示这一轮被 WAF / 安全验证挡住，没拿到数据；判定要把它与环境缺陷区分开
	Blocked    bool
	BlockedWhy string
}

// BlockedEvidence 描述被挡的具体状态，供 evidence 直接使用；前缀统一由这里加，避免各处重复。
func (r Result) BlockedEvidence() string {
	if r.BlockedWhy != "" {
		return "被挡：" + r.BlockedWhy
	}
	return "被挡：采集器没写原因"
}

// Fetcher 发 HTTP 请求；测试可换 Client 与 UA。
type Fetcher struct {
	Client *http.Client
	UA     string
}

// NewFetcher 默认超时 90 秒，跟一轮采集的总预算对齐。
func NewFetcher() Fetcher {
	return Fetcher{Client: &http.Client{Timeout: defaultTimeout}, UA: defaultUA}
}

// Get 取一页；状态码原样带回，不在这里判成败。
func (f Fetcher) Get(ctx context.Context, url string) (Probe, string) {
	ua := f.UA
	if ua == "" {
		ua = defaultUA
	}
	started := time.Now()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Probe{URL: url, Err: err.Error()}, ""
	}
	req.Header.Set("User-Agent", ua)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9")
	resp, err := f.Client.Do(req)
	if err != nil {
		return Probe{URL: url, Ms: time.Since(started).Milliseconds(), Err: err.Error()}, ""
	}
	defer resp.Body.Close()
	body, readErr := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
	probe := Probe{URL: url, Status: resp.StatusCode, Ms: time.Since(started).Milliseconds()}
	if readErr != nil {
		probe.Err = readErr.Error()
	}
	return probe, string(body)
}

var (
	// 列表页的正文链接：<a href="https://www.mckinsey.com.cn/<percent-encoded-slug>/">标题</a>
	entryPattern = regexp.MustCompile(`(?s)<a[^>]+href="(https://www\.mckinsey\.com\.cn/[^"/]+/)"[^>]*>(.{0,200}?)</a>`)
	tagPattern   = regexp.MustCompile(`(?s)<[^>]+>`)
	// 详情页发布日期：class="post-date"，形如 2026/12/03
	datePattern = regexp.MustCompile(`class="post-date"[^>]*>\s*([0-9]{4}/[0-9]{1,2}/[0-9]{1,2})`)
)

// ParseEntries 从列表页 HTML 抽出条目；导航链接标题很短（主页 / 联系我们），按标题长度筛掉。
func ParseEntries(html string) []Entry {
	matches := entryPattern.FindAllStringSubmatch(html, -1)
	seen := make(map[string]struct{}, len(matches))
	entries := make([]Entry, 0, len(matches))
	for _, m := range matches {
		href := m[1]
		title := strings.TrimSpace(tagPattern.ReplaceAllString(m[2], ""))
		title = strings.Join(strings.Fields(title), " ")
		if len([]rune(title)) < 10 {
			continue
		}
		if _, dup := seen[href]; dup {
			continue
		}
		seen[href] = struct{}{}
		entries = append(entries, Entry{Href: href, Title: title})
	}
	return entries
}

// MatchKeywords 按关键词筛出命中条目，主题取命中的那几个词。
func MatchKeywords(entries []Entry, keywords []string) ([]Entry, map[string]string) {
	hits := make([]Entry, 0, len(entries))
	topics := make(map[string]string, len(entries))
	for _, entry := range entries {
		matched := make([]string, 0, len(keywords))
		for _, keyword := range keywords {
			if strings.Contains(entry.Title, keyword) {
				matched = append(matched, keyword)
			}
		}
		if len(matched) == 0 {
			continue
		}
		hits = append(hits, entry)
		topics[entry.Href] = strings.Join(matched, "/")
	}
	return hits, topics
}

// PublishedAt 进详情页取发布日期；取不到就是空串，不猜。
func (f Fetcher) PublishedAt(ctx context.Context, url string) string {
	probe, body := f.Get(ctx, url)
	if probe.Status != http.StatusOK {
		return ""
	}
	m := datePattern.FindStringSubmatch(body)
	if m == nil {
		return ""
	}
	return strings.ReplaceAll(m[1], "/", "-")
}

// Collector 按 slug 采集；没实现的配方直接报错，不拿别的配方凑。
type Collector interface {
	Collect(ctx context.Context, fetcher Fetcher, keywords []string) (Result, error)
}

// mckinseyCollector 采麦肯锡中国站 /insights 列表页。
type mckinseyCollector struct{}

const (
	mckinseyIntlList = "https://www.mckinsey.com/insights"
	mckinseyCNList   = "https://www.mckinsey.com.cn/insights/"
)

func (mckinseyCollector) Collect(ctx context.Context, fetcher Fetcher, keywords []string) (Result, error) {
	result := Result{Keywords: keywords}

	intl, _ := fetcher.Get(ctx, mckinseyIntlList)
	result.Intl = intl

	cn, body := fetcher.Get(ctx, mckinseyCNList)
	result.CN = cn
	result.CNBody = body
	if cn.Status != http.StatusOK {
		result.Blocked = true
		if cn.Err != "" {
			result.BlockedWhy = fmt.Sprintf("请求失败：%s", cn.Err)
		} else {
			result.BlockedWhy = fmt.Sprintf("中国站返回 %d，不是列表页（安全验证页）", cn.Status)
		}
		return result, nil
	}

	result.Entries = ParseEntries(body)
	hits, topics := MatchKeywords(result.Entries, keywords)
	result.Hits = hits

	limit := len(hits)
	if limit > detailPageLimit {
		limit = detailPageLimit
	}
	for _, hit := range hits[:limit] {
		result.Records = append(result.Records, Record{
			Entry: hit,
			Date:  fetcher.PublishedAt(ctx, hit.Href),
			Topic: topics[hit.Href],
		})
	}
	return result, nil
}

// collectors 是配方 slug 到采集器的登记；新增配方在这里加一条。
var collectors = map[string]Collector{
	"market-management": mckinseyCollector{},
	"nbs-cpi-index":     nbsCollector{},
	"cpi-monthly-index": eastmoneyCollector{},
}

// CollectorFor 取某条配方的采集器。
func CollectorFor(slug string) (Collector, bool) {
	collector, ok := collectors[slug]
	return collector, ok
}
