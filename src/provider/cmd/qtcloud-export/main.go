// qtcloud-export 把配方清单与交付包导出成静态 JSON，供静态站直接读。
//
// 前端从数据云的接口取数；站点部署在没有后端的环境里时，就用本命令把同一批数据
// 导成静态快照，构建时一并上传。导出的是持久层里的内容，不是手写常量。
//
// 用法：
//
//	QTCLOUD_DATA_STORE_DRIVER=oss qtcloud-export -out <前端目录>/public/data
//
// 产出：
//
//	recipes.json                配方清单（契约、验收标准、蓝图步骤）
//	recipe-bundles.json         交付包列表
//	bundles/<包名>.json         每个包的契约、数据、判定原文
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/quanttide/qtcloud-data-provider/internal/recipeverify"
	"github.com/quanttide/qtcloud-data-provider/internal/store"
)

func main() {
	out := flag.String("out", "", "输出目录（必填）")
	flag.Parse()
	if *out == "" {
		fmt.Fprintln(os.Stderr, "✗ 缺 -out：要写到哪个目录")
		os.Exit(2)
	}
	if err := os.MkdirAll(filepath.Join(*out, "bundles"), 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "✗ 建目录失败：%v\n", err)
		os.Exit(2)
	}

	objs, err := store.ObjectsFromEnv()
	if err != nil {
		fmt.Fprintf(os.Stderr, "✗ 打开持久层失败：%v\n", err)
		os.Exit(2)
	}

	recipes, err := recipeverify.ListRecipes(objs)
	if err != nil {
		fmt.Fprintf(os.Stderr, "✗ 读配方清单失败：%v\n", err)
		os.Exit(2)
	}
	if len(recipes) == 0 {
		// 导出空清单等于把线上页面换成空白，属配置错误：持久层指错了或配方还没导入
		fmt.Fprintln(os.Stderr, "✗ 配方清单为空：检查持久层配置（QTCLOUD_DATA_STORE_DRIVER / STORE_PATH）与配方是否已导入")
		os.Exit(2)
	}
	if err := writeJSON(filepath.Join(*out, "recipes.json"), recipes); err != nil {
		fmt.Fprintf(os.Stderr, "✗ 写配方清单失败：%v\n", err)
		os.Exit(2)
	}

	bundles, err := recipeverify.ListBundles(objs)
	if err != nil {
		fmt.Fprintf(os.Stderr, "✗ 读交付包失败：%v\n", err)
		os.Exit(2)
	}
	if err := writeJSON(filepath.Join(*out, "recipe-bundles.json"), bundles); err != nil {
		fmt.Fprintf(os.Stderr, "✗ 写交付包列表失败：%v\n", err)
		os.Exit(2)
	}

	written := 0
	for _, summary := range bundles {
		content, err := recipeverify.ReadBundle(objs, summary.Name)
		if err != nil {
			// 单个坏包跳过，不让整次导出失败
			fmt.Fprintf(os.Stderr, "  跳过 %s：%v\n", summary.Name, err)
			continue
		}
		if err := writeJSON(filepath.Join(*out, "bundles", summary.Name+".json"), content); err != nil {
			fmt.Fprintf(os.Stderr, "✗ 写 %s 失败：%v\n", summary.Name, err)
			os.Exit(2)
		}
		written++
	}

	fmt.Printf("已导出：配方 %d 条、交付包 %d 条（其中 %d 个包带原文）→ %s\n",
		len(recipes), len(bundles), written, *out)
}

func writeJSON(path string, value any) error {
	payload, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(payload, '\n'), 0o644)
}
