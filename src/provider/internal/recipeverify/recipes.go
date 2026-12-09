package recipeverify

// 配方清单：扫档案目录，把每条配方的契约、蓝图与最近一次交付读成一页。
//
// 数据云不内置配方内容，所以清单也从档案来：档案里没有的配方就不存在。
// 界面层（lite / studio）读这里，不再各存一份常量。

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
)

// RecipeStep 是蓝图里的一步。
type RecipeStep struct {
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Expectation string   `json:"expectation,omitempty"`
	From        string   `json:"from,omitempty"`
	To          string   `json:"to,omitempty"`
	Depends     []string `json:"depends,omitempty"`
}

// Blueprint 是档案目录里的 blueprint.json。
type Blueprint struct {
	Name        string       `json:"name"`
	Recipe      string       `json:"recipe"`
	Contract    string       `json:"contract"`
	Description string       `json:"description,omitempty"`
	Steps       []RecipeStep `json:"steps"`
}

// RecipeSummary 是界面要用的一条配方全貌。
type RecipeSummary struct {
	Recipe    RecipeContract `json:"recipe"`
	Blueprint *Blueprint     `json:"blueprint,omitempty"`
	// Bundles 是该配方已有的交付包条数，来自 catalog
	Bundles int `json:"bundles"`
}

// ListRecipes 扫档案目录列出全部配方，按 slug 排序；单个目录坏掉跳过，不拖垮整页。
func ListRecipes(profileDir, deliveryDir, catalogDir string) ([]RecipeSummary, error) {
	entries, err := os.ReadDir(profileDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []RecipeSummary{}, nil
		}
		return nil, err
	}

	bundles, err := bundleCounts(deliveryDir, catalogDir)
	if err != nil {
		return nil, err
	}
	recipes := make([]RecipeSummary, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		slug := entry.Name()
		raw, err := os.ReadFile(filepath.Join(profileDir, slug, contractFile))
		if err != nil {
			continue
		}
		var wrapped struct {
			Recipe RecipeContract `json:"recipe"`
		}
		if err := json.Unmarshal(raw, &wrapped); err != nil || wrapped.Recipe.Slug == "" {
			continue
		}
		summary := RecipeSummary{Recipe: wrapped.Recipe, Bundles: bundles[slug]}

		if blueprintRaw, err := os.ReadFile(filepath.Join(profileDir, slug, "blueprint.json")); err == nil {
			var blueprint Blueprint
			if json.Unmarshal(blueprintRaw, &blueprint) == nil && len(blueprint.Steps) > 0 {
				summary.Blueprint = &blueprint
			}
		}
		recipes = append(recipes, summary)
	}
	sort.Slice(recipes, func(i, j int) bool { return recipes[i].Recipe.Slug < recipes[j].Recipe.Slug })
	return recipes, nil
}

// bundleCounts 数每个配方有多少份交付包，口径与交付包列表一致：
// 交付目录里的定稿目录与历轮 zip 都算（与 GET /recipe-bundles 同一份枚举），
// catalog 的 registry 再并进去，去重后不会把同一份算两遍。
func bundleCounts(deliveryDir, catalogDir string) (map[string]int, error) {
	bundles, err := ListBundles(deliveryDir, catalogDir)
	if err != nil {
		return nil, err
	}
	counts := make(map[string]int, len(bundles))
	for _, bundle := range bundles {
		if bundle.Recipe != "" {
			counts[bundle.Recipe]++
		}
	}
	// registry 里有、交付目录里没枚举到的（比如只登记未落档的），按登记算一份
	seen := make(map[string]bool, len(bundles))
	for _, bundle := range bundles {
		seen[bundle.Name] = true
	}
	for name, recipe := range registryRecipes(catalogDir) {
		if recipe == "" || seen[name] {
			continue
		}
		counts[recipe]++
	}
	return counts, nil
}

// registryRecipes 读 catalog 的 registry.json：卷名 → 配方 slug。读不到就当没有。
func registryRecipes(catalogDir string) map[string]string {
	out := map[string]string{}
	raw, err := os.ReadFile(filepath.Join(catalogDir, "registry.json"))
	if err != nil {
		return out
	}
	var registry map[string]struct {
		Recipe string `json:"recipe"`
	}
	if json.Unmarshal(raw, &registry) != nil {
		return out
	}
	for name, volume := range registry {
		if volume.Recipe != "" {
			out[name] = volume.Recipe
		}
	}
	return out
}
