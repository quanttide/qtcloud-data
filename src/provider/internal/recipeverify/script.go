package recipeverify

// 取数执行：按配方声明跑档案目录里的入口脚本，把它打到 stdout 的 JSON 读成一轮结果。
//
// 工具里不写任何站点相关的取数逻辑——换成哪个数据源是配方的事。脚本失败分两种：
// 退出非零属实现有问题，照原话带出；退出零但没产出属这一轮没拿到数据，记被挡。

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"time"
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
	dir  string
}

func (c scriptCollector) Collect(ctx context.Context, _ Fetcher, _ []string) (Result, error) {
	result := Result{Window: c.spec.Window, ExpectSource: c.spec.Source, Keywords: c.spec.Keywords}
	if len(c.spec.Keywords) > 0 {
		result.Keywords = c.spec.Keywords
	}

	runCtx, cancel := context.WithTimeout(ctx, defaultTimeout)
	defer cancel()

	started := time.Now()
	cmd := exec.CommandContext(runCtx, c.spec.Collect[0], c.spec.Collect[1:]...)
	cmd.Dir = c.dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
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
