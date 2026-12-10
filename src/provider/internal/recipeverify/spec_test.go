package recipeverify

import (
	"strings"
	"testing"

	"github.com/quanttide/qtcloud-data-provider/internal/store"
)

// withObjects 造一个本地持久层，写入某条配方的 verify.json。
func withObjects(t *testing.T, slug, verifyJSON string) store.Objects {
	t.Helper()
	objs := store.NewFileObjects(t.TempDir())
	if verifyJSON != "" {
		if err := objs.Put(recipeKey(slug, "verify.json"), []byte(verifyJSON)); err != nil {
			t.Fatal(err)
		}
	}
	return objs
}

func TestLoadSpecReadsDeclaredEntry(t *testing.T) {
	objs := withObjects(t, "demo", `{"collect":["python3","fetch.py"],"window":12,"source":"某来源","keywords":["CPI"]}`)
	spec, err := LoadSpec(objs, "demo")
	if err != nil {
		t.Fatalf("读声明失败: %v", err)
	}
	if len(spec.Collect) != 2 || spec.Collect[0] != "python3" {
		t.Errorf("取数入口没读全: %v", spec.Collect)
	}
	if spec.Window != 12 || spec.Source != "某来源" {
		t.Errorf("判定参数没读全: %+v", spec)
	}
}

func TestLoadSpecWithoutFileSaysWhy(t *testing.T) {
	objs := withObjects(t, "demo", "")
	_, err := LoadSpec(objs, "demo")
	if err == nil || !strings.Contains(err.Error(), "verify.json") {
		t.Fatalf("缺声明要指出去缺哪个文件，实际 %v", err)
	}
	if !strings.Contains(err.Error(), "归配方所有") {
		t.Errorf("要说明这是配方的事、不由工具内置，实际 %v", err)
	}
}

func TestLoadSpecRejectsBadSlugAndEmptyCollect(t *testing.T) {
	objs := withObjects(t, "demo", "")
	if _, err := LoadSpec(objs, "../etc"); err == nil {
		t.Error("slug 带路径分隔符要拒绝")
	}

	objs = withObjects(t, "demo", `{"window":12}`)
	if _, err := LoadSpec(objs, "demo"); err == nil || !strings.Contains(err.Error(), "collect") {
		t.Errorf("没取数入口要报出来，实际 %v", err)
	}
}
