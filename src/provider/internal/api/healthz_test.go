package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// 存活检查免鉴权、只回状态：FC 与 k8s 探活打的就是这个路径。
func TestHealthz(t *testing.T) {
	server := httptest.NewServer(Router(mustStore(t), mustObjects(t)))
	defer server.Close()

	resp, err := http.Get(server.URL + "/healthz")
	if err != nil {
		t.Fatalf("GET /healthz: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("状态码 = %d，期望 200", resp.StatusCode)
	}
	var body map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("解析响应: %v", err)
	}
	if body["status"] != "ok" {
		t.Errorf("status = %q，期望 ok", body["status"])
	}
}
