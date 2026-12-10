package recipeverify

// 契约来源：持久层里的 recipe/<slug>/contract.json。
//
// 数据云零依赖——不请求 qtdata，也不认「契约在别处」这种前提。一条配方要能被验证，
// 持久层里就得有它的契约快照；快照是那份接口返回的原文，谁抓进来的、什么时候抓的
// 由档案自己记账，本工具只读，不改写标准文字，也不替它补标准。
//
// 认领与写回是对外对接，属可选：给了对接目标才写回，没给就只跑判定与打包。

import (
	"encoding/json"
	"fmt"

	"github.com/quanttide/qtcloud-data-provider/internal/store"
)

// contractFile 是契约快照的文件名。
const contractFile = "contract.json"

// LoadContract 读某条配方的契约快照。
func LoadContract(objs store.Objects, slug string) (RecipeContract, error) {
	if _, err := LoadSpec(objs, slug); err != nil {
		return RecipeContract{}, err
	}
	raw, err := objs.Get(recipeKey(slug, contractFile))
	if err != nil {
		return RecipeContract{}, err
	}
	if raw == nil {
		return RecipeContract{}, fmt.Errorf("持久层里没有 %s/%s：契约快照归配方所有，不由本工具内置", slug, contractFile)
	}
	// 交付包内是 {"recipe": {...}}，也接受裸的契约对象，两种都读
	var wrapped struct {
		Recipe RecipeContract `json:"recipe"`
	}
	if err := json.Unmarshal(raw, &wrapped); err != nil {
		return RecipeContract{}, fmt.Errorf("%s 不是合法 JSON: %w", contractFile, err)
	}
	contract := wrapped.Recipe
	if contract.Slug == "" {
		if err := json.Unmarshal(raw, &contract); err != nil {
			return RecipeContract{}, fmt.Errorf("%s 结构不对: %w", contractFile, err)
		}
	}
	if contract.Slug == "" {
		return RecipeContract{}, fmt.Errorf("%s 没写 slug", contractFile)
	}
	if len(contract.Acceptance) == 0 {
		return RecipeContract{}, fmt.Errorf("%s 没有验收标准：没标准就无从判，不能当成全过", contractFile)
	}
	return contract, nil
}
