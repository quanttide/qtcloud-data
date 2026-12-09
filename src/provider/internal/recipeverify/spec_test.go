package recipeverify

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func withProfile(t *testing.T, slug, verifyJSON string) string {
	t.Helper()
	root := t.TempDir()
	if verifyJSON != "" {
		dir := filepath.Join(root, slug)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "verify.json"), []byte(verifyJSON), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("QTCLOUD_DATA_PROFILE_DIR", root)
	return root
}

func TestLoadSpecReadsDeclaredEntry(t *testing.T) {
	withProfile(t, "demo", `{"collect":["python3","fetch.py"],"window":12,"source":"某来源","keywords":["CPI"]}`)
	spec, dir, err := LoadSpec("demo")
	if err != nil {
		t.Fatalf("读声明失败: %v", err)
	}
	if len(spec.Collect) != 2 || spec.Collect[0] != "python3" {
		t.Errorf("取数入口没读全: %v", spec.Collect)
	}
	if spec.Window != 12 || spec.Source != "某来源" {
		t.Errorf("判定参数没读全: %+v", spec)
	}
	if !strings.HasSuffix(dir, "demo") {
		t.Errorf("要带回档案目录，实际 %s", dir)
	}
}

func TestLoadSpecWithoutFileSaysWhy(t *testing.T) {
	withProfile(t, "demo", "")
	_, _, err := LoadSpec("demo")
	if err == nil || !strings.Contains(err.Error(), "verify.json") {
		t.Fatalf("缺声明要指出去缺哪个文件，实际 %v", err)
	}
	if !strings.Contains(err.Error(), "归配方所有") {
		t.Errorf("要说明这是配方的事、不由工具内置，实际 %v", err)
	}
}

func TestLoadSpecRejectsBadSlugAndEmptyCollect(t *testing.T) {
	withProfile(t, "demo", "")
	if _, _, err := LoadSpec("../etc"); err == nil {
		t.Error("slug 带路径分隔符要拒绝")
	}

	withProfile(t, "demo", `{"window":12}`)
	if _, _, err := LoadSpec("demo"); err == nil || !strings.Contains(err.Error(), "collect") {
		t.Errorf("没取数入口要报出来，实际 %v", err)
	}
}
