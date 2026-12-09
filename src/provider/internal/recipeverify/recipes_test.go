package recipeverify

import (
	"os"
	"path/filepath"
	"testing"
)

func TestListRecipesReadsProfile(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "demo")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	contract := `{"recipe":{"slug":"demo","name":"演示配方","belongsTo":"macro-data 宏观数据","acceptance":[{"id":"reachable"}],"output":[{"name":"period"}]}}`
	if err := os.WriteFile(filepath.Join(dir, contractFile), []byte(contract), 0o644); err != nil {
		t.Fatal(err)
	}
	blueprint := `{"name":"demo-fetch","recipe":"demo","contract":"demo","steps":[{"name":"取数"},{"name":"成型"}]}`
	if err := os.WriteFile(filepath.Join(dir, "blueprint.json"), []byte(blueprint), 0o644); err != nil {
		t.Fatal(err)
	}
	// 坏目录：没有 contract.json，要被跳过而不是拖垮清单
	if err := os.MkdirAll(filepath.Join(root, "broken"), 0o755); err != nil {
		t.Fatal(err)
	}

	recipes, err := ListRecipes(root, filepath.Join(root, "delivery"), filepath.Join(root, "catalog"))
	if err != nil {
		t.Fatalf("列配方失败: %v", err)
	}
	if len(recipes) != 1 {
		t.Fatalf("坏目录要跳过，实际列出 %d 条", len(recipes))
	}
	if recipes[0].Recipe.Slug != "demo" || len(recipes[0].Recipe.Output) != 1 {
		t.Errorf("契约没读全: %+v", recipes[0].Recipe)
	}
	if recipes[0].Blueprint == nil || len(recipes[0].Blueprint.Steps) != 2 {
		t.Errorf("蓝图没读进来: %+v", recipes[0].Blueprint)
	}
}

func TestListRecipesMissingDirIsNotError(t *testing.T) {
	recipes, err := ListRecipes(filepath.Join(t.TempDir(), "nope"), "", "")
	if err != nil {
		t.Fatalf("档案目录不存在不该报错: %v", err)
	}
	if len(recipes) != 0 {
		t.Errorf("期望空清单，实际 %d 条", len(recipes))
	}
}

// 交付包计数与交付包列表同一口径：定稿目录与历轮 zip 都算，不只看 catalog 登记。
func TestListRecipesCountsBundlesFromDeliveryDir(t *testing.T) {
	root := t.TempDir()
	slugDir := filepath.Join(root, "demo")
	if err := os.MkdirAll(slugDir, 0o755); err != nil {
		t.Fatal(err)
	}
	contract := `{"recipe":{"slug":"demo","name":"演示配方","acceptance":[{"id":"reachable"}]}}`
	if err := os.WriteFile(filepath.Join(slugDir, contractFile), []byte(contract), 0o644); err != nil {
		t.Fatal(err)
	}

	delivery := filepath.Join(root, "delivery")
	finalized := filepath.Join(delivery, "demo")
	if err := os.MkdirAll(finalized, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{contractFile, "dataset.json", "manifest.json"} {
		if err := os.WriteFile(filepath.Join(finalized, name), []byte(`{}`), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// 有定稿时历轮 zip 只作留档，不重复计数
	if err := os.WriteFile(filepath.Join(delivery, "demo-20261209T000000Z.zip"), []byte("zip"), 0o644); err != nil {
		t.Fatal(err)
	}

	recipes, err := ListRecipes(root, delivery, filepath.Join(root, "catalog"))
	if err != nil {
		t.Fatalf("列配方失败: %v", err)
	}
	if len(recipes) != 1 {
		t.Fatalf("期望 1 条配方，实际 %d", len(recipes))
	}
	if recipes[0].Bundles != 1 {
		t.Errorf("交付包数该是 1（定稿一份，zip 不重复计），实际 %d", recipes[0].Bundles)
	}
}
