// qtdata 连接器前置 MCP Server：把 provider 的九条 HTTP 路由暴露成 MCP 工具。
//
// 职责边界（见 src/mcp-server/README.md）：
//   - 鉴权：每请求验长期令牌（qtcloud-auth /userinfo），不缓存，撤销即时生效；
//   - 代表权：run_blueprint 的 customer_id 过授权表，不裸信请求体；
//   - 审计：每条工具调用记一行（sub、工具、customer_id、结果）；
//   - 不做业务权限——那是 provider 与授权表的事，身份系统不管。
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"

	"github.com/quanttide/qtcloud-mcp-server/internal/gateway"
	"github.com/quanttide/qtcloud-mcp-server/internal/grants"
	"github.com/quanttide/qtcloud-mcp-server/internal/tools"
)

// version 是 serverInfo 标识，与发布 tag 各自独立。
const version = "0.1.0"

func main() {
	addr := getEnv("LISTEN_ADDR", ":8080")
	providerBase := getEnv("QTDATA_PROVIDER_BASE_URL", "http://localhost:8080")
	authBase := getEnv("QTDATA_AUTH_BASE_URL", "https://api.quanttide.com/qtcloud-auth")

	table, err := grants.Load(os.Getenv("QTDATA_CUSTOMER_GRANTS_FILE"))
	if err != nil {
		// 授权表是 run_blueprint 的闸：读不开就不上线，fail-closed
		log.Fatalf("grants: %v", err)
	}

	srv := mcp.NewServer(&mcp.Implementation{
		Name:    "qtdata",
		Version: version,
	}, &mcp.ServerOptions{
		Instructions: "量潮数据（qtdata）：认蓝图 → 交输入 → 看作业。run_blueprint 会在服务端执行命令，执行前与用户复述蓝图名、customer_id、input_path 并等确认；customer_id 无授权会 403。",
	})

	(&tools.Server{BaseURL: providerBase, Grants: table}).Register(srv)

	// /mcp 是 FC 本地路径；对外网关路径 /qtdata/mcp 由 API 网关剥前缀后转发。
	mux := http.NewServeMux()
	mux.Handle("/mcp", gateway.Middleware(identity.New(authBase))(
		mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return srv }, nil),
	))
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok\n"))
	})

	log.Printf("qtdata mcp-server on %s (provider=%s auth=%s grants=%d entries)",
		addr, providerBase, authBase, len(table))
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("server: %v", err)
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
