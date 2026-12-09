package recipeverify

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/quanttide/qtcloud-data-provider/internal/config"
)

func TestLoadContractFromProfile(t *testing.T) {
	withProfile(t, "demo", `{"collect":["true"]}`)
	raw := `{"recipe":{"slug":"demo","name":"演示配方","acceptance":[{"id":"reachable","standard":"能取到"}]}}`
	if err := os.WriteFile(filepath.Join(config.Load().ProfileDir, "demo", contractFile), []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	contract, err := LoadContract("demo")
	if err != nil {
		t.Fatalf("读契约失败: %v", err)
	}
	if contract.Slug != "demo" || len(contract.Acceptance) != 1 || contract.Criteria()[0] != "reachable" {
		t.Fatalf("契约没读全: %+v", contract)
	}
}

func TestLoadContractSaysWhereItIsMissing(t *testing.T) {
	withProfile(t, "demo", `{"collect":["true"]}`)
	_, err := LoadContract("demo")
	if err == nil || !strings.Contains(err.Error(), "contract.json") {
		t.Fatalf("缺契约要指出去缺哪个文件，实际 %v", err)
	}
	if !strings.Contains(err.Error(), "归配方所有") {
		t.Errorf("要说明契约不由工具内置，实际 %v", err)
	}
}

func TestLoadContractRejectsEmptyAcceptance(t *testing.T) {
	withProfile(t, "demo", `{"collect":["true"]}`)
	raw := `{"recipe":{"slug":"demo","acceptance":[]}}`
	if err := os.WriteFile(filepath.Join(config.Load().ProfileDir, "demo", contractFile), []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := LoadContract("demo")
	if err == nil || !strings.Contains(err.Error(), "没有验收标准") {
		t.Fatalf("没标准不能当全过，实际 %v", err)
	}
}
