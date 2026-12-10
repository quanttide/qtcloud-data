package recipeverify

// 配方的验证声明：取数入口与判定参数。
//
// 数据云是元工具，不持有任何一条具体配方的实现——取数脚本、判定参数都属于配方，
// 放在持久层 `recipe/<slug>/verify.json` 里（file 驱动是本地目录，oss 驱动是对象存储），
// 工具只负责按声明执行。加一条配方因此只需导入一个目录（qtcloud-import），
// 不改本仓代码、不发版。

import (
	"encoding/json"
	"fmt"
	"path"
	"strings"

	"github.com/quanttide/qtcloud-data-provider/internal/store"
)

// VerifySpec 是持久层里那份 verify.json。
type VerifySpec struct {
	// Collect 是取数入口命令（相对配方目录执行），stdout 要打出 JSON：
	// {"records": [...], "series": [...], "keywords": [...]}，字段与交付包内的 dataset 同形。
	Collect []string `json:"collect"`
	// Window 是"近 N 个月齐全"这类判定的窗口；0 表示该配方不判窗口
	Window int `json:"window"`
	// Source 是来源标注必须等于的串；空表示不校验来源
	Source string `json:"source"`
	// Keywords 是采集用的筛选词，由取数脚本自行读取（工具只透传）
	Keywords []string `json:"keywords"`
}

// recipeKey 拼配方文件的 key，如 recipe/<slug>/verify.json。
func recipeKey(slug, name string) string {
	return path.Join("recipe", slug, name)
}

// checkSlug 挡住会逃出配方目录的 slug：空、分隔符、. 与 .. 一律拒绝。
func checkSlug(slug string) error {
	if slug == "" || slug == "." || slug == ".." || strings.ContainsAny(slug, `/\`) {
		return fmt.Errorf("配方 slug 不合法: %q", slug)
	}
	return nil
}

// LoadSpec 读某条配方的验证声明。
func LoadSpec(objs store.Objects, slug string) (VerifySpec, error) {
	if err := checkSlug(slug); err != nil {
		return VerifySpec{}, err
	}
	raw, err := objs.Get(recipeKey(slug, "verify.json"))
	if err != nil {
		return VerifySpec{}, err
	}
	if raw == nil {
		return VerifySpec{}, fmt.Errorf("持久层里没有 %s/verify.json：取数入口与判定参数归配方所有，不由工具内置", slug)
	}
	var spec VerifySpec
	if err := json.Unmarshal(raw, &spec); err != nil {
		return VerifySpec{}, fmt.Errorf("verify.json 不是合法 JSON: %w", err)
	}
	if len(spec.Collect) == 0 {
		return VerifySpec{}, fmt.Errorf("%s/verify.json 没声明 collect 取数入口", slug)
	}
	return spec, nil
}
