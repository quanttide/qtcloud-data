package recipeverify

// 配方的验证声明：取数入口与判定参数。
//
// 数据云是元工具，不持有任何一条具体配方的实现——取数脚本、判定参数都属于配方，
// 放在档案目录 `<PROFILE_DIR>/<slug>/verify.json` 里，工具只负责按声明执行。
// 加一条配方因此只需在档案仓加一个目录，不改本仓代码、不发版。

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/quanttide/qtcloud-data-provider/internal/config"
)

// VerifySpec 是档案目录里那份 verify.json。
type VerifySpec struct {
	// Collect 是取数入口命令（相对档案目录执行），stdout 要打出 JSON：
	// {"records": [...], "series": [...], "keywords": [...]}，字段与交付包内的 dataset 同形。
	Collect []string `json:"collect"`
	// Window 是"近 N 个月齐全"这类判定的窗口；0 表示该配方不判窗口
	Window int `json:"window"`
	// Source 是来源标注必须等于的串；空表示不校验来源
	Source string `json:"source"`
	// Keywords 是采集用的筛选词，由取数脚本自行读取（工具只透传）
	Keywords []string `json:"keywords"`
}

// ProfileDir 是档案根目录（QTCLOUD_DATA_PROFILE_DIR 的解析在 internal/config）。
func ProfileDir() string {
	return config.Load().ProfileDir
}

// LoadSpec 读某条配方的验证声明，返回声明与它的档案目录。
func LoadSpec(slug string) (VerifySpec, string, error) {
	if slug == "" || filepath.Base(slug) != slug || slug == "." || slug == ".." {
		return VerifySpec{}, "", fmt.Errorf("配方 slug 不合法: %q", slug)
	}
	dir, err := filepath.Abs(filepath.Join(ProfileDir(), slug))
	if err != nil {
		return VerifySpec{}, "", err
	}
	raw, err := os.ReadFile(filepath.Join(dir, "verify.json"))
	if err != nil {
		return VerifySpec{}, dir, fmt.Errorf("档案目录里没有 %s/verify.json：取数入口与判定参数归配方所有，不由工具内置", slug)
	}
	var spec VerifySpec
	if err := json.Unmarshal(raw, &spec); err != nil {
		return VerifySpec{}, dir, fmt.Errorf("verify.json 不是合法 JSON: %w", err)
	}
	if len(spec.Collect) == 0 {
		return VerifySpec{}, dir, fmt.Errorf("%s/verify.json 没声明 collect 取数入口", slug)
	}
	return spec, dir, nil
}
