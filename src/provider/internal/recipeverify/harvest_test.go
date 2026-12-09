package recipeverify

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

const listPageHTML = `<!doctype html><html><body>
<nav>
  <a href="https://www.mckinsey.com.cn/">主页</a>
  <a href="https://www.mckinsey.com.cn/contact-us/">联系我们</a>
</nav>
<main>
  <a href="https://www.mckinsey.com.cn/%e5%93%81%e7%89%8c%e8%90%a5%e9%94%80%e7%9a%84%e4%b8%89%e6%ad%a5/">品牌营销的三步走：从定位到复购的增长路径</a>
  <a href="https://www.mckinsey.com.cn/%e6%b6%88%e8%b4%b9%e8%80%85%e4%bd%93%e9%aa%8c%e8%ae%be%e8%ae%a1/">消费者体验设计：把客户旅程拆成可测的节点</a>
  <a href="https://www.mckinsey.com.cn/%e5%ae%a2%e6%88%b7%e8%bf%90%e8%90%a5%e4%bd%93%e7%b3%bb/">客户运营体系：从增长漏斗到留存经营</a>
  <a href="https://www.mckinsey.com.cn/%e5%ae%a2%e6%88%b7%e8%bf%90%e8%90%a5%e4%bd%93%e7%b3%bb/">客户运营体系：从增长漏斗到留存经营</a>
  <a href="https://www.mckinsey.com.cn/supply-chain-outlook/">供应链展望：全球制造业的重构与再平衡</a>
</main>
</body></html>`

const detailPageHTML = `<html><body><div class="post-date">2026/12/03</div></body></html>`

func TestParseEntriesSkipsNavAndDuplicates(t *testing.T) {
	entries := ParseEntries(listPageHTML)

	if len(entries) != 4 {
		t.Fatalf("应解析出 4 条（导航 2 条与重复 1 条被筛掉），实际 %d 条: %+v", len(entries), entries)
	}
	if entries[0].Href != "https://www.mckinsey.com.cn/%e5%93%81%e7%89%8c%e8%90%a5%e9%94%80%e7%9a%84%e4%b8%89%e6%ad%a5/" {
		t.Errorf("href 必须原样保留 percent-encoded，实际 %s", entries[0].Href)
	}
	if entries[0].Title != "品牌营销的三步走：从定位到复购的增长路径" {
		t.Errorf("标题应去掉标签并归一空白，实际 %q", entries[0].Title)
	}
}

func TestMatchKeywordsTakesMatchedWords(t *testing.T) {
	entries := ParseEntries(listPageHTML)
	hits, topics := MatchKeywords(entries, []string{"品牌", "营销", "消费", "增长", "客户", "体验"})

	if len(hits) != 3 {
		t.Fatalf("应命中 3 条，实际 %d 条: %+v", len(hits), hits)
	}
	if topic := topics[hits[0].Href]; topic != "品牌/营销/增长" {
		t.Errorf("主题应取命中的关键词，按配方顺序，实际 %q", topic)
	}
}

func TestPublishedAtReadsPostDate(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(detailPageHTML))
	}))
	defer server.Close()

	if got := NewFetcher().PublishedAt(context.Background(), server.URL); got != "2026-12-03" {
		t.Errorf("发布日期应取自 class=post-date，实际 %q", got)
	}
}

func TestPublishedAtEmptyWhenNotOK(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	defer server.Close()

	if got := NewFetcher().PublishedAt(context.Background(), server.URL); got != "" {
		t.Errorf("取不到日期要留空不猜，实际 %q", got)
	}
}
