package tools

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"

	"github.com/quanttide/qtcloud-mcp-server/internal/gateway"
	"github.com/quanttide/qtcloud-mcp-server/internal/grants"
)

// harness 起完整链路：mock auth + mock provider + 中间件 + MCP handler。
type harness struct {
	mcpURL   string
	audit    *[]string // 审计行收集
	provider *[]string // provider 收到的请求记录
}

func newHarness(t *testing.T, table grants.Table) *harness {
	t.Helper()

	// mock 身份云：Bearer pat_ok → sub-1（admin），其余 401 invalid_token
	auth := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "Bearer pat_ok" {
			_, _ = io.WriteString(w, `{"sub":"sub-1","username":"zhangsan","role":"admin"}`)
			return
		}
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = io.WriteString(w, `{"error":"invalid_token"}`)
	}))
	t.Cleanup(auth.Close)

	// mock provider：记录请求，按路径回放
	var providerReqs []string
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		providerReqs = append(providerReqs, r.Method+" "+r.PathValue("name")+" "+string(body))
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/runs"):
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, `{"id":"job-1","status":"running"}`)
		case strings.HasSuffix(r.URL.Path, "/blueprints/nope"):
			w.WriteHeader(http.StatusNotFound)
			_, _ = io.WriteString(w, "blueprint not found")
		case strings.HasSuffix(r.URL.Path, "/blueprints"):
			_, _ = io.WriteString(w, `[{"name":"pdf-extract","description":"抽文本"}]`)
		default:
			_, _ = io.WriteString(w, `{}`)
		}
	}))
	t.Cleanup(provider.Close)

	var auditLines []string
	srv := mcp.NewServer(&mcp.Implementation{Name: "qtdata", Version: "test"}, nil)
	(&Server{
		BaseURL: provider.URL,
		Grants:  table,
		Logf: func(format string, args ...any) {
			auditLines = append(auditLines, fmt.Sprintf(format, args...))
		},
	}).Register(srv)

	mux := http.NewServeMux()
	mux.Handle("/mcp", gateway.Middleware(identity.New(auth.URL))(
		mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return srv },
			&mcp.StreamableHTTPOptions{JSONResponse: true}),
	))
	web := httptest.NewServer(mux)
	t.Cleanup(web.Close)

	return &harness{
		mcpURL:   web.URL + "/mcp",
		audit:    &auditLines,
		provider: &providerReqs,
	}
}

// post 发一条 JSON-RPC 消息，返回状态、响应体与会话 ID（initialize 时返回）。
func post(t *testing.T, url, token, body string) (int, string, string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(data), resp.Header.Get("Mcp-Session-Id")
}

// session 走完 initialize 握手，返回会话 ID。
func session(t *testing.T, url, token string) string {
	t.Helper()
	status, _, sid := post(t, url, token,
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"test","version":"0"}}}`)
	if status != http.StatusOK {
		t.Fatalf("initialize status = %d", status)
	}
	if sid == "" {
		t.Fatal("initialize 未返回 Mcp-Session-Id")
	}
	status, _, _ = post(t, url, token,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`)
	if status != http.StatusAccepted && status != http.StatusOK {
		t.Fatalf("initialized status = %d", status)
	}
	return sid
}

// call 发一次 tools/call，返回响应体。
func call(t *testing.T, url, token, sid, name, args string) (int, string) {
	t.Helper()
	body := `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"` + name + `","arguments":` + args + `}}`
	req, err := http.NewRequest(http.MethodPost, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("Mcp-Session-Id", sid)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(data)
}

// toolText 解析响应里第一个文本块与 isError。
func toolText(t *testing.T, body string) (string, bool) {
	t.Helper()
	var resp struct {
		Result struct {
			Content []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
			IsError bool `json:"isError"`
		} `json:"result"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(body), &resp); err != nil {
		t.Fatalf("响应不是 JSON: %v\n%s", err, body)
	}
	if resp.Error != nil {
		t.Fatalf("协议错误: %s", resp.Error.Message)
	}
	if len(resp.Result.Content) == 0 {
		t.Fatalf("无 content: %s", body)
	}
	return resp.Result.Content[0].Text, resp.Result.IsError
}

// 无令牌：握手即 401，进不了工具。
func TestNoTokenRejectedAtHandshake(t *testing.T) {
	h := newHarness(t, grants.Table{})
	status, body, _ := post(t, h.mcpURL, "",
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"t","version":"0"}}}`)
	if status != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401 (%s)", status, body)
	}
	if !strings.Contains(body, "invalid_token") {
		t.Fatalf("body = %s", body)
	}
}

// 授权表命中：转发成功，provider 收到 customer_id，审计记下 sub。
func TestRunBlueprintAuthorized(t *testing.T) {
	h := newHarness(t, grants.Table{"sub-1": {"cus-1"}})
	sid := session(t, h.mcpURL, "pat_ok")

	status, body := call(t, h.mcpURL, "pat_ok", sid, "run_blueprint",
		`{"blueprint":"pdf-extract","customer_id":"cus-1","input_path":"/data/in.pdf"}`)
	if status != http.StatusOK {
		t.Fatalf("status = %d, body = %s", status, body)
	}
	text, isErr := toolText(t, body)
	if isErr {
		t.Fatalf("不该失败: %s", text)
	}
	if !strings.Contains(text, "job-1") {
		t.Fatalf("text = %s", text)
	}
	// provider 收到的 body 里 customer_id 来自工具参数
	if got := (*h.provider)[0]; !strings.Contains(got, `"customer_id":"cus-1"`) {
		t.Fatalf("provider 收到 = %q", got)
	}
	// 审计：谁调的
	if len(*h.audit) == 0 || !strings.Contains((*h.audit)[0], "sub=sub-1") {
		t.Fatalf("审计行 = %v", *h.audit)
	}
}

// 授权表未命中：403，不转发（provider 一次都收不到）。
func TestRunBlueprintForbidden(t *testing.T) {
	h := newHarness(t, grants.Table{"sub-1": {"cus-1"}})
	sid := session(t, h.mcpURL, "pat_ok")

	status, body := call(t, h.mcpURL, "pat_ok", sid, "run_blueprint",
		`{"blueprint":"pdf-extract","customer_id":"cus-other","input_path":"/data/in.pdf"}`)
	if status != http.StatusOK {
		t.Fatalf("status = %d", status)
	}
	text, isErr := toolText(t, body)
	if !isErr {
		t.Fatalf("未授权不该成功: %s", text)
	}
	if !strings.Contains(text, "403") || !strings.Contains(text, "cus-other") {
		t.Fatalf("text = %s", text)
	}
	if len(*h.provider) != 0 {
		t.Fatalf("403 不该转发: %v", *h.provider)
	}
	// 审计记下被拒的代表权尝试
	if len(*h.audit) == 0 || !strings.Contains((*h.audit)[0], "403") {
		t.Fatalf("审计行 = %v", *h.audit)
	}
}

// provider 的 404 原样带状态码回给 Agent（SKILL 按状态码判分支）。
func TestBlueprintNotFoundPassesStatus(t *testing.T) {
	h := newHarness(t, grants.Table{"sub-1": {"cus-1"}})
	sid := session(t, h.mcpURL, "pat_ok")

	status, body := call(t, h.mcpURL, "pat_ok", sid, "get_blueprint", `{"name":"nope"}`)
	if status != http.StatusOK {
		t.Fatalf("status = %d", status)
	}
	text, isErr := toolText(t, body)
	if !isErr {
		t.Fatalf("不该成功: %s", text)
	}
	if !strings.Contains(text, "404") || !strings.Contains(text, "blueprint not found") {
		t.Fatalf("text = %s", text)
	}
}

// 无效令牌：握手 401。
func TestInvalidTokenAtHandshake(t *testing.T) {
	h := newHarness(t, grants.Table{})
	status, body, _ := post(t, h.mcpURL, "pat_bad",
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"t","version":"0"}}}`)
	if status != http.StatusUnauthorized || !strings.Contains(body, "invalid_token") {
		t.Fatalf("status = %d, body = %s", status, body)
	}
}
