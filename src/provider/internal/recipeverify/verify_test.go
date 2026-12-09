package recipeverify

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// stubCollector 让编排测试不碰外网：直接给一轮采集事实。
type stubCollector struct{ result Result }

func (s stubCollector) Collect(context.Context, Fetcher, []string) (Result, error) {
	return s.result, nil
}

type recordedMark struct {
	ClaimID string
	Mark    AcceptanceMark
	Token   string
}

// fakeProvider 模拟 qtdata provider 的三个端点。
func fakeProvider(t *testing.T, claimsJSON string, marks *[]recordedMark) *httptest.Server {
	t.Helper()
	var mu sync.Mutex
	mux := http.NewServeMux()
	mux.HandleFunc("GET /content", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"version":1,"recipes":[{"slug":"test-recipe","name":"测试配方","acceptance":[
			{"id":"reachable","standard":"能采到"},
			{"id":"fields","standard":"字段齐"}]}]}`))
	})
	mux.HandleFunc("GET /api/v1/qtdata/recipe-claims/all", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(claimsJSON))
	})
	mux.HandleFunc("PUT /api/v1/qtdata/recipe-claims/{id}/acceptance", func(w http.ResponseWriter, r *http.Request) {
		var mark AcceptanceMark
		if err := json.NewDecoder(r.Body).Decode(&mark); err != nil {
			http.Error(w, "bad body", http.StatusBadRequest)
			return
		}
		if mark.Evidence == "" {
			http.Error(w, "evidence required", http.StatusBadRequest)
			return
		}
		mu.Lock()
		*marks = append(*marks, recordedMark{
			ClaimID: r.PathValue("id"),
			Mark:    mark,
			Token:   strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "),
		})
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	})
	return httptest.NewServer(mux)
}

// withTempStores 把交付包与 catalog 指到临时目录，测试不往仓库里落文件。
func withTempStores(t *testing.T) (deliveryDir, catalogDir string) {
	t.Helper()
	root := t.TempDir()
	deliveryDir = filepath.Join(root, "delivery")
	catalogDir = filepath.Join(root, "catalog")
	t.Setenv("DELIVERY_DIR", deliveryDir)
	t.Setenv("CATALOG_DIR", catalogDir)
	return deliveryDir, catalogDir
}

func withStubCollector(t *testing.T, result Result) {
	t.Helper()
	original := collectors["test-recipe"]
	collectors["test-recipe"] = stubCollector{result: result}
	t.Cleanup(func() {
		if original == nil {
			delete(collectors, "test-recipe")
			return
		}
		collectors["test-recipe"] = original
	})
}

func TestVerifyWritesEveryCriterionInContractOrder(t *testing.T) {
	var marks []recordedMark
	server := fakeProvider(t, `{"claims":[{"claim":{"id":"claim-1","recipe":"test-recipe"},"verified":false,"progress":"0/2"}]}`, &marks)
	defer server.Close()
	withTempStores(t)
	withStubCollector(t, healthyResult())

	report, err := Verify(context.Background(), NewClient(server.URL, "machine-token"), NewFetcher(), Options{Slug: "test-recipe"})
	if err != nil {
		t.Fatalf("跑批不该失败: %v", err)
	}

	if len(marks) != 2 || report.Written != 2 {
		t.Fatalf("契约两条标准都要写回，实际 marks=%d written=%d", len(marks), report.Written)
	}
	if marks[0].Mark.Criterion != "reachable" || marks[1].Mark.Criterion != "fields" {
		t.Errorf("写回顺序要跟契约一致，实际 %s → %s", marks[0].Mark.Criterion, marks[1].Mark.Criterion)
	}
	if marks[0].ClaimID != "claim-1" {
		t.Errorf("要写到认领 id 上，实际 %s", marks[0].ClaimID)
	}
	if report.Bundle == nil {
		t.Fatal("正式跑要打包：交付单元是 Recipe + Dataset 成对")
	}
	if !strings.Contains(marks[0].Mark.Evidence, report.Bundle.Name) {
		t.Errorf("evidence 要指向交付包，实际 %q", marks[0].Mark.Evidence)
	}
	if _, err := os.Stat(report.Bundle.Path); err != nil {
		t.Errorf("交付包要真落盘，实际 %v", err)
	}
	if marks[0].Token != "machine-token" {
		t.Errorf("写结论要用机器令牌，实际 %q", marks[0].Token)
	}
	if marks[0].Mark.Verifier != Verifier {
		t.Errorf("verifier 缺省应为 %s，实际 %s", Verifier, marks[0].Mark.Verifier)
	}
}

func TestVerifyWritesFailuresToo(t *testing.T) {
	var marks []recordedMark
	server := fakeProvider(t, `{"claims":[{"claim":{"id":"claim-9","recipe":"test-recipe"},"verified":false,"progress":"1/2"}]}`, &marks)
	defer server.Close()

	withTempStores(t)
	broken := healthyResult()
	broken.Records[0].Date = ""
	withStubCollector(t, broken)

	report, err := Verify(context.Background(), NewClient(server.URL, "tok"), NewFetcher(), Options{Slug: "test-recipe"})
	if err != nil {
		t.Fatalf("判定不通过不是跑批失败: %v", err)
	}
	if len(marks) != 2 {
		t.Fatalf("不通过也要写回，实际写回 %d 条", len(marks))
	}
	if marks[1].Mark.Passed {
		t.Error("缺发布日期时 fields 要写 passed=false")
	}
	if !strings.Contains(marks[1].Mark.Evidence, "缺字段") {
		t.Errorf("不通过也要带证据，实际 %q", marks[1].Mark.Evidence)
	}
	if report.Progress() != "1/2" {
		t.Errorf("进度应据判定算出，实际 %s", report.Progress())
	}
}

func TestVerifySkipsWhenNoClaim(t *testing.T) {
	var marks []recordedMark
	server := fakeProvider(t, `{"claims":[]}`, &marks)
	defer server.Close()
	withStubCollector(t, healthyResult())

	report, err := Verify(context.Background(), NewClient(server.URL, "tok"), NewFetcher(), Options{Slug: "test-recipe"})
	if err != nil {
		t.Fatalf("没有认领不该算跑批失败: %v", err)
	}
	if len(marks) != 0 {
		t.Errorf("没有认领就不能写结论，实际写回 %d 条", len(marks))
	}
	if !strings.Contains(report.Skipped, "认领") {
		t.Errorf("要说明为什么没验，实际 %q", report.Skipped)
	}
}

func TestVerifyDryRunDoesNotWrite(t *testing.T) {
	var marks []recordedMark
	server := fakeProvider(t, `{"claims":[{"claim":{"id":"claim-2","recipe":"test-recipe"},"verified":false,"progress":"0/2"}]}`, &marks)
	defer server.Close()
	withStubCollector(t, healthyResult())

	report, err := Verify(context.Background(), NewClient(server.URL, "tok"), NewFetcher(), Options{
		Slug: "test-recipe", DryRun: true,
	})
	if err != nil {
		t.Fatalf("dry-run 不该失败: %v", err)
	}
	if len(marks) != 0 || report.Written != 0 {
		t.Errorf("dry-run 不能写回，实际写回 %d 条", len(marks))
	}
	if len(report.Judgments) != 2 {
		t.Errorf("dry-run 仍要算判定，实际 %d 条", len(report.Judgments))
	}
}

func TestVerifyRejectsUnknownCriterionAsNotImplemented(t *testing.T) {
	var marks []recordedMark
	mux := http.NewServeMux()
	mux.HandleFunc("GET /content", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"version":1,"recipes":[{"slug":"test-recipe","acceptance":[{"id":"latency"}]}]}`))
	})
	mux.HandleFunc("GET /api/v1/qtdata/recipe-claims/all", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"claims":[{"claim":{"id":"c","recipe":"test-recipe"},"verified":false}]}`))
	})
	mux.HandleFunc("PUT /api/v1/qtdata/recipe-claims/{id}/acceptance", func(w http.ResponseWriter, r *http.Request) {
		var mark AcceptanceMark
		_ = json.NewDecoder(r.Body).Decode(&mark)
		marks = append(marks, recordedMark{ClaimID: r.PathValue("id"), Mark: mark})
	})
	server := httptest.NewServer(mux)
	defer server.Close()
	withTempStores(t)
	withStubCollector(t, healthyResult())

	if _, err := Verify(context.Background(), NewClient(server.URL, "tok"), NewFetcher(), Options{Slug: "test-recipe"}); err != nil {
		t.Fatalf("契约新增标准不算跑批失败: %v", err)
	}
	if len(marks) != 1 || marks[0].Mark.Passed || !strings.Contains(marks[0].Mark.Evidence, "未实现") {
		t.Errorf("未实现的标准要写 passed=false 且说明未实现，实际 %+v", marks)
	}
}
