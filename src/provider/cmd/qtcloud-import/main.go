// qtcloud-import 把一个配方目录灌进持久层：档案里有的，持久层里就有。
//
// 下线档案目录读取后的迁移入口——配方的契约、蓝图、取数声明与脚本整目录导入，
// 之后 provider 只读持久层（file 驱动是本地目录，oss 驱动是对象存储），不再碰档案。
//
// 用法：
//
//	PROFILE_DIR=data/profile qtcloud-import                    # 导入默认档案目录
//	QTCLOUD_DATA_STORE_DRIVER=oss qtcloud-import -src data/profile   # 灌进对象存储
//
// 源目录下每个子目录是一条配方，整目录按 recipe/<slug>/<文件> 导入；已存在的同名文件覆盖。
package main

import (
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/quanttide/qtcloud-data-provider/internal/store"
)

func main() {
	src := flag.String("src", "", "配方源目录（缺省 PROFILE_DIR 环境变量，再缺省 data/profile）")
	flag.Parse()

	root := *src
	if root == "" {
		root = os.Getenv("PROFILE_DIR")
	}
	if root == "" {
		root = "data/profile"
	}
	info, err := os.Stat(root)
	if err != nil || !info.IsDir() {
		fmt.Fprintf(os.Stderr, "✗ 配方源目录不存在或不是目录：%s\n", root)
		os.Exit(2)
	}

	objs, err := store.ObjectsFromEnv()
	if err != nil {
		fmt.Fprintf(os.Stderr, "✗ 打开持久层失败：%v\n", err)
		os.Exit(2)
	}

	imported, files := 0, 0
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		key := filepath.ToSlash(rel)
		// 顶层散文件（如 README）不属于任何配方，跳过
		if !strings.Contains(key, "/") {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if err := objs.Put("recipe/"+key, raw); err != nil {
			return fmt.Errorf("写 %s 失败: %w", key, err)
		}
		files++
		return nil
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "✗ 导入失败：%v\n", err)
		os.Exit(2)
	}
	imported = countSlugs(root)

	fmt.Printf("已导入：%d 条配方、%d 个文件 → 持久层 recipe/\n", imported, files)
}

// countSlugs 数源目录下有几个配方子目录，导入结果对账用。
func countSlugs(root string) int {
	entries, err := os.ReadDir(root)
	if err != nil {
		return 0
	}
	count := 0
	for _, entry := range entries {
		if entry.IsDir() {
			count++
		}
	}
	return count
}
