package recipeverify

// 取数执行：按配方声明跑取数入口，把它打到 stdout 的 JSON 读成一轮结果。
//
// 工具里不写任何站点相关的取数逻辑——换成哪个数据源是配方的事。脚本本身也归配方：
// 执行前把持久层里 recipe/<slug>/ 下的文件铺到临时目录，脚本在其中运行，跑完即清。
// 脚本失败分两种：退出非零属实现有问题，照原话带出；退出零但没产出属这一轮没拿到数据，记被挡。

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/quanttide/qtcloud-data-provider/internal/store"
)

// collected 是取数脚本的产出约定，与交付包内的 dataset 同形。
type collected struct {
	Records  []Record      `json:"records"`
	Series   []SeriesPoint `json:"series"`
	Keywords []string      `json:"keywords"`
}

// scriptCollector 执行一条配方声明的取数入口。
type scriptCollector struct {
	spec VerifySpec
	objs store.Objects
	slug string
}

func (c scriptCollector) Collect(ctx context.Context, _ Fetcher, _ []string) (Result, error) {
	result := Result{Window: c.spec.Window, ExpectSource: c.spec.Source, Keywords: c.spec.Keywords}
	if len(c.spec.Keywords) > 0 {
		result.Keywords = c.spec.Keywords
	}

	runCtx, cancel := context.WithTimeout(ctx, defaultTimeout)
	defer cancel()

	// 配方目录铺到临时目录：脚本可能依赖同目录的其他文件，跑完即清
	workDir, cleanup, err := materialize(c.objs, c.slug)
	if err != nil {
		return result, err
	}
	defer cleanup()

	started := time.Now()
	cmd := exec.CommandContext(runCtx, c.spec.Collect[0], c.spec.Collect[1:]...)
	cmd.Dir = workDir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err = cmd.Run()
	result.Probe = Probe{
		URL: strings.Join(c.spec.Collect, " "),
		Ms:  time.Since(started).Milliseconds(),
	}

	if err != nil {
		if runCtx.Err() == context.DeadlineExceeded {
			result.Probe.Err = fmt.Sprintf("超时 %s", defaultTimeout)
		} else {
			result.Probe.Err = strings.TrimSpace(stderr.String())
			if result.Probe.Err == "" {
				result.Probe.Err = err.Error()
			}
		}
		result.Probe.Err = strings.Join(strings.Fields(result.Probe.Err), " ")
		result.Blocked = true
		result.BlockedWhy = fmt.Sprintf("取数入口没有正常退出（%s）", result.Probe.Err)
		return result, nil
	}
	result.Probe.Status = 200

	var payload collected
	if err := json.Unmarshal(stdout.Bytes(), &payload); err != nil {
		// 脚本跑完了但没按约定输出，属实现问题，不当成被挡
		return result, fmt.Errorf("取数入口的输出不是约定的 JSON（%v）：%s", err, head(stdout.String()))
	}
	result.Records = payload.Records
	result.Series = payload.Series
	if len(payload.Keywords) > 0 {
		result.Keywords = payload.Keywords
	}
	if len(result.Records) == 0 && len(result.Series) == 0 {
		result.Blocked = true
		result.BlockedWhy = "取数入口跑通了但没有产出数据"
	}
	return result, nil
}

// materialize 把持久层里 recipe/<slug>/ 下的文件铺到临时目录，返回目录与清理函数。
func materialize(objs store.Objects, slug string) (string, func(), error) {
	keys, err := objs.List(recipeKey(slug, ""))
	if err != nil {
		return "", func() {}, fmt.Errorf("列配方 %s 的文件失败: %w", slug, err)
	}
	dir, err := os.MkdirTemp("", "qtcloud-recipe-")
	if err != nil {
		return "", func() {}, err
	}
	cleanup := func() { _ = os.RemoveAll(dir) }
	prefix := recipeKey(slug, "")
	for _, key := range keys {
		raw, err := objs.Get(key)
		if err != nil {
			cleanup()
			return "", func() {}, fmt.Errorf("读 %s 失败: %w", key, err)
		}
		rel := strings.TrimPrefix(key, prefix)
		path := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			cleanup()
			return "", func() {}, err
		}
		if err := os.WriteFile(path, raw, 0o644); err != nil {
			cleanup()
			return "", func() {}, err
		}
	}
	return dir, cleanup, nil
}

// head 截一段输出放进报错，避免整页日志糊在错误信息里。
func head(text string) string {
	trimmed := strings.TrimSpace(text)
	if len(trimmed) > 200 {
		return trimmed[:200] + "…"
	}
	if trimmed == "" {
		return "（无输出）"
	}
	return trimmed
}
