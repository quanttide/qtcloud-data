package api

// 跨域放行：lite 是静态站，清单与交付包都从本服务取，属跨源请求。
//
// 放行名单用 ALLOWED_ORIGINS（逗号分隔）；缺省只放 lite 线上域名与本地开发端口。
// 不做通配 *：本服务没有鉴权，谁都能读，但也不该让任意站点直接拿来用。

import (
	"net/http"
	"strings"

	"github.com/quanttide/qtcloud-data-provider/internal/config"
)

// defaultOrigins 是缺省放行名单：线上 lite、工作台与本地开发。
var defaultOrigins = []string{
	"https://lite.data.cloud.quanttide.com",
	"https://studio.data.cloud.quanttide.com",
	"https://data.cloud.quanttide.com",
	"http://localhost:5173",
	"http://127.0.0.1:5173",
}

// allowedOrigins 读环境变量，值形如 "https://a.com,https://b.com"。
func allowedOrigins() map[string]bool {
	raw := strings.TrimSpace(config.Load().AllowedOrigins)
	origins := defaultOrigins
	if raw != "" {
		origins = strings.Split(raw, ",")
	}
	set := make(map[string]bool, len(origins))
	for _, origin := range origins {
		if trimmed := strings.TrimSpace(origin); trimmed != "" {
			set[trimmed] = true
		}
	}
	return set
}

// withCORS 对放行来源加头并应答预检；未放行的来源照常回响应，只是浏览器侧会拦。
func withCORS(next http.Handler) http.Handler {
	origins := allowedOrigins()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && origins[origin] {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
