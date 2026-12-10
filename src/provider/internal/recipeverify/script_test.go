package recipeverify

import (
	"context"
	"strings"
	"testing"

	"github.com/quanttide/qtcloud-data-provider/internal/store"
)

// withScriptObjects 造一个本地持久层：verify.json 加（可选）产出文件。
func withScriptObjects(t *testing.T, spec, out string) store.Objects {
	t.Helper()
	objs := store.NewFileObjects(t.TempDir())
	if err := objs.Put(recipeKey("demo", "verify.json"), []byte(spec)); err != nil {
		t.Fatal(err)
	}
	if out != "" {
		if err := objs.Put(recipeKey("demo", "out.json"), []byte(out)); err != nil {
			t.Fatal(err)
		}
	}
	return objs
}

func TestScriptCollectorReadsStdout(t *testing.T) {
	objs := withScriptObjects(t, `{"collect":["cat","out.json"],"window":12,"source":"测试来源"}`,
		`{"series":[{"period":"2026-11","indicator":"X","value":100.6,"unit":"上年同月=100","source":"测试来源","raw":"100.6"}]}`)

	collector, err := CollectorFor(objs, "demo")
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
	objs := withScriptObjects(t, `{"collect":["sh","-c","echo 站点 403 >&2; exit 1"]}`, "")
	collector, err := CollectorFor(objs, "demo")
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
	objs := withScriptObjects(t, `{"collect":["sh","-c","echo 这不是 JSON"]}`, "")
	collector, err := CollectorFor(objs, "demo")
	if err != nil {
		t.Fatalf("取采集器失败: %v", err)
	}
	if _, err := collector.Collect(context.Background(), NewFetcher(), nil); err == nil {
		t.Fatal("输出不合约定要当实现错误，不能静默通过")
	}
}

func TestScriptCollectorMarksEmptyOutputAsBlocked(t *testing.T) {
	objs := withScriptObjects(t, `{"collect":["sh","-c","echo {}"]}`, "")
	collector, err := CollectorFor(objs, "demo")
	if err != nil {
		t.Fatalf("取采集器失败: %v", err)
	}
	result, _ := collector.Collect(context.Background(), NewFetcher(), nil)
	if !result.Blocked || !strings.Contains(result.BlockedWhy, "没有产出") {
		t.Errorf("零产出要如实记被挡，实际 %+v", result)
	}
}
