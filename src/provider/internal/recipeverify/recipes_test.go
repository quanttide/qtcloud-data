package recipeverify

import (
	"testing"

	"github.com/quanttide/qtcloud-data-provider/internal/store"
)

func TestListRecipesReadsObjects(t *testing.T) {
	objs := store.NewFileObjects(t.TempDir())
	contract := `{"recipe":{"slug":"demo","name":"演示配方","belongsTo":"macro-data 宏观数据","acceptance":[{"id":"reachable"}],"output":[{"name":"period"}]}}`
	if err := objs.Put(recipeKey("demo", contractFile), []byte(contract)); err != nil {
		t.Fatal(err)
	}
	blueprint := `{"name":"demo-fetch","recipe":"demo","contract":"demo","steps":[{"name":"取数"},{"name":"成型"}]}`
	if err := objs.Put(recipeKey("demo", "blueprint.json"), []byte(blueprint)); err != nil {
		t.Fatal(err)
	}
	// 坏配方：没有 contract.json，要被跳过而不是拖垮清单
	if err := objs.Put(recipeKey("broken", "verify.json"), []byte(`{"collect":["true"]}`)); err != nil {
		t.Fatal(err)
	}

	recipes, err := ListRecipes(objs)
	if err != nil {
		t.Fatalf("列配方失败: %v", err)
	}
	if len(recipes) != 1 {
		t.Fatalf("坏配方要跳过，实际列出 %d 条", len(recipes))
	}
	if recipes[0].Recipe.Slug != "demo" || len(recipes[0].Recipe.Output) != 1 {
		t.Errorf("契约没读全: %+v", recipes[0].Recipe)
	}
	if recipes[0].Blueprint == nil || len(recipes[0].Blueprint.Steps) != 2 {
		t.Errorf("蓝图没读进来: %+v", recipes[0].Blueprint)
	}
}

func TestListRecipesEmptyObjectsIsNotError(t *testing.T) {
	recipes, err := ListRecipes(store.NewFileObjects(t.TempDir()))
	if err != nil {
		t.Fatalf("持久层为空不该报错: %v", err)
	}
	if len(recipes) != 0 {
		t.Errorf("期望空清单，实际 %d 条", len(recipes))
	}
}

// 交付包计数与交付包列表同一口径：定稿目录与历轮 zip 都算，不只看 catalog 登记。
func TestListRecipesCountsBundles(t *testing.T) {
	objs := store.NewFileObjects(t.TempDir())
	contract := `{"recipe":{"slug":"demo","name":"演示配方","acceptance":[{"id":"reachable"}]}}`
	if err := objs.Put(recipeKey("demo", contractFile), []byte(contract)); err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{contractFile, "dataset.json", "manifest.json"} {
		if err := objs.Put("delivery/demo/"+name, []byte(`{}`)); err != nil {
			t.Fatal(err)
		}
	}
	// 有定稿时历轮 zip 只作留档，不重复计数
	if err := objs.Put("delivery/demo-20261209T000000Z.zip", []byte("zip")); err != nil {
		t.Fatal(err)
	}

	recipes, err := ListRecipes(objs)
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
