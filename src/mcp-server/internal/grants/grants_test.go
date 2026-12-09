package grants

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadEmptyPathIsEmptyTable(t *testing.T) {
	table, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	// fail-closed：没配表就是全拒绝
	if table.Allows("sub-1", "cus-1") {
		t.Error("空表不应放行")
	}
}

func TestLoadFromFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "grants.json")
	if err := os.WriteFile(path, []byte(`{"sub-1":["cus-1","cus-2"],"sub-2":["cus-1"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	table, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		sub, customer string
		want          bool
	}{
		{"sub-1", "cus-1", true},
		{"sub-1", "cus-2", true},
		{"sub-1", "cus-9", false}, // 未授权客户
		{"sub-2", "cus-1", true},
		{"sub-3", "cus-1", false}, // 未登记的 sub
		{"sub-1", "", false},      // 空客户号一律拒
		{"", "cus-1", false},
	}
	for _, c := range cases {
		if got := table.Allows(c.sub, c.customer); got != c.want {
			t.Errorf("Allows(%q, %q) = %v, want %v", c.sub, c.customer, got, c.want)
		}
	}
}

func TestLoadBadFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad.json")
	if err := os.WriteFile(path, []byte(`{oops`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Error("坏文件应报错")
	}
	if _, err := Load(filepath.Join(t.TempDir(), "missing.json")); err == nil {
		t.Error("文件不存在应报错（fail-closed，不静默空表）")
	}
}
