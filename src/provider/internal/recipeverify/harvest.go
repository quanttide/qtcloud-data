package recipeverify

// 采集的公共事实：一次取数的观测、产出记录、序列点、一轮结果。
//
// 具体配方怎么取数不在这里——取数入口与判定参数由持久层的 verify.json 声明，
// 执行见 script.go。本文件只留与配方无关的类型和 HTTP 工具。

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/quanttide/qtcloud-data-provider/internal/store"
)

// 默认 UA 与节流预算：脚本自己发请求时可用也可不用，这里只给工具自带的 Fetcher 用。
const (
	defaultUA      = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36"
	defaultTimeout = 90 * time.Second
	maxBodyBytes   = 8 << 20
)

// Record 是网页抓取型配方的产出，字段集合即配方承诺的产出。
type Record struct {
	Title string `json:"title"`
	Href  string `json:"href"`
	Date  string `json:"date"`
	Topic string `json:"topic"`
}

// Probe 记录一次取数的观测；脚本型入口用命令、耗时与退出情况。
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
	Probe  Probe
	// Records 与 Series 是两种产出形态：网页抓取给记录，接口取数给序列点
	Records  []Record
	Series   []SeriesPoint
	Keywords []string
	// Window 与 ExpectSource 来自配方声明，判定用它们判窗口与来源，不在代码里写死
	Window       int
	ExpectSource string
	// Blocked 表示这一轮被 WAF、网络或脚本自身问题挡住，没拿到数据；判定要把它与环境缺陷区分开
	Blocked    bool
	BlockedWhy string
}

// Points 是产出条数：两种形态相加。
func (r Result) Points() int { return len(r.Records) + len(r.Series) }

// BlockedEvidence 描述被挡的具体原因，供 evidence 直接使用；前缀统一由这里加，避免各处重复。
func (r Result) BlockedEvidence() string {
	if r.BlockedWhy != "" {
		return "被挡：" + r.BlockedWhy
	}
	return "被挡：取数入口没写原因"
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
		return Probe{URL: url, Err: err.Error(), Ms: time.Since(started).Milliseconds()}, ""
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
	if err != nil {
		return Probe{URL: url, Status: resp.StatusCode, Err: err.Error(), Ms: time.Since(started).Milliseconds()}, ""
	}
	return Probe{URL: url, Status: resp.StatusCode, Ms: time.Since(started).Milliseconds()}, string(body)
}

// Collector 跑一轮取数；实现只有一种：执行配方声明的入口脚本。
type Collector interface {
	Collect(ctx context.Context, fetcher Fetcher, keywords []string) (Result, error)
}

// CollectorFor 按持久层声明取采集器；没有 verify.json 就报清缺什么。
func CollectorFor(objs store.Objects, slug string) (Collector, error) {
	spec, err := LoadSpec(objs, slug)
	if err != nil {
		return nil, fmt.Errorf("%w（配方 %s）", err, slug)
	}
	return scriptCollector{spec: spec, objs: objs, slug: slug}, nil
}
