package recipeverify

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// withScriptProfile 造一个档案目录：verify.json 加（可选）产出文件。
func withScriptProfile(t *testing.T, spec, out string) {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, "demo")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "verify.json"), []byte(spec), 0o644); err != nil {
		t.Fatal(err)
	}
	if out != "" {
		if err := os.WriteFile(filepath.Join(dir, "out.json"), []byte(out), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("QTCLOUD_DATA_PROFILE_DIR", root)
}

func TestScriptCollectorReadsStdout(t *testing.T) {
	withScriptProfile(t, `{"collect":["cat","out.json"],"window":12,"source":"测试来源"}`,
		`{"series":[{"period":"2026-11","indicator":"X","value":100.6,"unit":"上年同月=100","source":"测试来源","raw":"100.6"}]}`)

	collector, err := CollectorFor("demo")
	if err != nil {
		t.Fatalf("取采集器失败: %v", err)
	}
	result, err := collector.Collect(context.Background(), NewFetcher(), nil)
	if err != nil {
		t.Fatalf("取数失败: %v", err)
	}
	if len(result.Series) != 1 || result.Series[0].Period != "2026-11" {
		t.Fatalf("产出没读进来: %+v", result.Series)
	}
	if result.Window != 12 || result.ExpectSource != "测试来源" {
		t.Errorf("判定参数要带进结果，实际 %+v", result)
	}
	if result.Blocked {
		t.Errorf("正常跑不该标被挡: %s", result.BlockedWhy)
	}
}

func TestScriptCollectorMarksExitFailureAsBlocked(t *testing.T) {
	withScriptProfile(t, `{"collect":["sh","-c","echo 站点 403 >&2; exit 1"]}`, "")
	collector, err := CollectorFor("demo")
	if err != nil {
		t.Fatalf("取采集器失败: %v", err)
	}
	result, err := collector.Collect(context.Background(), NewFetcher(), nil)
	if err != nil {
		t.Fatalf("脚本失败不该当解析错误: %v", err)
	}
	if !result.Blocked {
		t.Fatal("退出非零要记被挡")
	}
	if !strings.Contains(result.BlockedWhy, "403") {
		t.Errorf("被挡原因要带脚本原话，实际 %q", result.BlockedWhy)
	}
}

func TestScriptCollectorRejectsNonJSONOutput(t *testing.T) {
	withScriptProfile(t, `{"collect":["sh","-c","echo 这不是 JSON"]}`, "")
	collector, err := CollectorFor("demo")
	if err != nil {
		t.Fatalf("取采集器失败: %v", err)
	}
	if _, err := collector.Collect(context.Background(), NewFetcher(), nil); err == nil {
		t.Fatal("输出不合约定要当实现错误，不能静默通过")
	}
}

func TestScriptCollectorMarksEmptyOutputAsBlocked(t *testing.T) {
	withScriptProfile(t, `{"collect":["sh","-c","echo {}"]}`, "")
	collector, err := CollectorFor("demo")
	if err != nil {
		t.Fatalf("取采集器失败: %v", err)
	}
	result, _ := collector.Collect(context.Background(), NewFetcher(), nil)
	if !result.Blocked || !strings.Contains(result.BlockedWhy, "没有产出") {
		t.Errorf("零产出要如实记被挡，实际 %+v", result)
	}
}
