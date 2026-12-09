package store

// 对象存储驱动（生产路径）：用本地 HTTP 服务模拟 OSS 的 HEAD / GET / PUT 三个对象接口，
// 验证「对象不存在视为空」「写后读得回」「读写失败要报错，不能伪装成 0 条」。

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// fakeOSS 是只认单对象的极简 OSS：HEAD 判存在、GET 取值、PUT 覆盖。
type fakeOSS struct {
	mu      sync.Mutex
	objects map[string][]byte
	broken  bool
}

func newFakeOSS(t *testing.T) (*fakeOSS, *httptest.Server) {
	t.Helper()
	f := &fakeOSS{objects: map[string][]byte{}}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := strings.TrimPrefix(r.URL.Path, "/")

		f.mu.Lock()
		defer f.mu.Unlock()

		if f.broken {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		body, ok := f.objects[key]
		switch r.Method {
		case http.MethodHead:
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			w.Header().Set("Content-Length", fmt.Sprint(len(body)))
			w.WriteHeader(http.StatusOK)
		case http.MethodGet:
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			_, _ = w.Write(body)
		case http.MethodPut:
			raw, err := io.ReadAll(r.Body)
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			f.objects[key] = raw
			w.WriteHeader(http.StatusOK)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))
	t.Cleanup(srv.Close)
	return f, srv
}

// withFakeOSS 把 OSS 相关配置指向本地假服务。
func withFakeOSS(t *testing.T, srv *httptest.Server) {
	t.Helper()
	t.Setenv("QTCLOUD_OSS_ENDPOINT", srv.URL)
	t.Setenv("QTCLOUD_OSS_ACCESS_KEY_ID", "test-key")
	t.Setenv("QTCLOUD_OSS_ACCESS_KEY_SECRET", "test-secret")
}

func TestOSSStoreRoundTrip(t *testing.T) {
	_, srv := newFakeOSS(t)
	withFakeOSS(t, srv)

	s, err := New(Config{Driver: "oss", Path: "qtcloud-data-provider", Key: "provider-jobs.json"})
	if err != nil {
		t.Fatalf("New(oss): %v", err)
	}
	if len(s.ListJobs()) != 0 {
		t.Fatal("对象不存在时该按空存储起步")
	}

	if err := s.SaveJob(&JobRecord{ID: "job-1", CustomerID: "ABC", Pipeline: "p", Status: "success", Output: "final.csv"}); err != nil {
		t.Fatalf("SaveJob: %v", err)
	}

	reloaded, err := New(Config{Driver: "oss", Path: "qtcloud-data-provider", Key: "provider-jobs.json"})
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	job := reloaded.GetJob("job-1")
	if job == nil {
		t.Fatal("对象存储里的 job 该被读回来")
	}
	if job.Status != "success" || job.Output != "final.csv" {
		t.Fatalf("job = %+v", job)
	}
}

func TestOSSStoreReportsReadFailure(t *testing.T) {
	fake, srv := newFakeOSS(t)
	withFakeOSS(t, srv)
	fake.broken = true

	if _, err := New(Config{Driver: "oss", Path: "qtcloud-data-provider", Key: "provider-jobs.json"}); err == nil {
		t.Fatal("对象存储读不到要报错，不能当 0 条")
	}
}

func TestOSSStoreRequiresBucketAndCredentials(t *testing.T) {
	t.Setenv("QTCLOUD_OSS_ENDPOINT", "oss-cn-hangzhou.aliyuncs.com")
	t.Setenv("QTCLOUD_OSS_ACCESS_KEY_ID", "")
	t.Setenv("QTCLOUD_OSS_ACCESS_KEY_SECRET", "")

	if _, err := New(Config{Driver: "oss", Path: "", Key: "k"}); err == nil {
		t.Fatal("缺桶名要报错")
	}
	if _, err := New(Config{Driver: "oss", Path: "bucket", Key: "k"}); err == nil {
		t.Fatal("缺凭证要报错")
	}
}

func TestUnknownDriverIsRejected(t *testing.T) {
	if _, err := New(Config{Driver: "memory"}); err == nil {
		t.Fatal("未知驱动要报错")
	}
}
