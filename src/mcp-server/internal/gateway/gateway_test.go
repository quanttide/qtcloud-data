package gateway

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"
)

// mockAuth 模拟 qtcloud-auth /userinfo：按 Authorization 分情形。
func mockAuth(t *testing.T, handler func(w http.ResponseWriter, r *http.Request)) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /userinfo", handler)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func nextHandler(got *Identity) http.Handler {
	return http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		id, ok := FromContext(r.Context())
		if !ok {
			panic("身份未注入")
		}
		*got = id
	})
}

func TestMiddlewareInjectsIdentity(t *testing.T) {
	up := mockAuth(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"sub":"sub-1","username":"zhangsan","role":"admin"}`)
	})
	var got Identity
	h := Middleware(identity.New(up.URL))(nextHandler(&got))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/mcp", nil))
	// 无 Authorization：不发请求，直接 invalid_token 401
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("无令牌 status = %d, want 401", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "invalid_token") {
		t.Fatalf("无令牌 body = %s", rec.Body.String())
	}

	req := httptest.NewRequest("GET", "/mcp", nil)
	req.Header.Set("Authorization", "Bearer pat_x")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("带令牌 status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if got.Sub != "sub-1" || got.Role != "admin" {
		t.Fatalf("注入身份 = %+v", got)
	}
}

// 三种鉴权结论给不同错误码（对外契约，不许合并）。
func TestMiddlewareAuthErrorCodes(t *testing.T) {
	cases := []struct {
		name       string
		upstream   func(w http.ResponseWriter, r *http.Request)
		wantStatus int
		wantError  string
	}{
		{
			name: "令牌无效",
			upstream: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = io.WriteString(w, `{"error":"invalid_token"}`)
			},
			wantStatus: http.StatusUnauthorized, wantError: "invalid_token",
		},
		{
			name: "令牌已撤销",
			upstream: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = io.WriteString(w, `{"error":"token_revoked"}`)
			},
			wantStatus: http.StatusUnauthorized, wantError: "token_revoked",
		},
		{
			name: "令牌已过期",
			upstream: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = io.WriteString(w, `{"error":"token_expired"}`)
			},
			wantStatus: http.StatusUnauthorized, wantError: "token_expired",
		},
		{
			name: "身份云挂了",
			upstream: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusInternalServerError)
			},
			wantStatus: http.StatusBadGateway, wantError: "auth upstream unavailable",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			up := mockAuth(t, c.upstream)
			var got Identity
			h := Middleware(identity.New(up.URL))(nextHandler(&got))

			req := httptest.NewRequest("GET", "/mcp", nil)
			req.Header.Set("Authorization", "Bearer pat_x")
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if rec.Code != c.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, c.wantStatus)
			}
			if !strings.Contains(rec.Body.String(), c.wantError) {
				t.Fatalf("body = %s, want %q", rec.Body.String(), c.wantError)
			}
		})
	}
}
