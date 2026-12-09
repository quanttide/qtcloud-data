package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCORSAllowsLiteOrigin(t *testing.T) {
	handler := withCORS(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	request := httptest.NewRequest(http.MethodGet, "/recipes", nil)
	request.Header.Set("Origin", "https://lite.data.cloud.quanttide.com")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if got := recorder.Header().Get("Access-Control-Allow-Origin"); got != "https://lite.data.cloud.quanttide.com" {
		t.Errorf("要放行 lite 线上域名，实际 %q", got)
	}
}

func TestCORSRejectsUnknownOrigin(t *testing.T) {
	handler := withCORS(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	request := httptest.NewRequest(http.MethodGet, "/recipes", nil)
	request.Header.Set("Origin", "https://evil.example")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if got := recorder.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("未放行来源不能加头，实际 %q", got)
	}
}

func TestCORSAnswersPreflight(t *testing.T) {
	handler := withCORS(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		t.Error("预检不该走到业务处理")
	}))

	request := httptest.NewRequest(http.MethodOptions, "/recipes", nil)
	request.Header.Set("Origin", "http://localhost:5173")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusNoContent {
		t.Errorf("预检要回 204，实际 %d", recorder.Code)
	}
	if got := recorder.Header().Get("Access-Control-Allow-Methods"); got == "" {
		t.Error("预检要带允许的方法")
	}
}
