// qtcloud-verify 跑一次配方验证并把结论写回 qtdata provider。
//
// 用法：
//
//	QTDATA_PROVIDER=https://… VERIFY_TOKEN=<机器令牌> qtcloud-verify -slug market-management
//
// 参数：
//
//	-slug      要验证的配方 slug，缺省 market-management
//	-claim     只验指定认领 id；缺省取该配方全部未验证的认领
//	-dry-run   只跑判定不写回，用于本地复跑
//
// 退出码：0 全部标准判通过并已写回；1 有标准没通过（结论已写回，属于该回的偏差）；2 跑批本身失败。
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/quanttide/qtcloud-provider/internal/recipeverify"
)

func main() {
	var (
		slug     = flag.String("slug", "market-management", "要验证的配方 slug")
		claimID  = flag.String("claim", "", "只验指定认领 id")
		provider = flag.String("provider", os.Getenv("QTDATA_PROVIDER"), "qtdata provider 基址")
		token    = flag.String("token", os.Getenv("VERIFY_TOKEN"), "机器令牌（或设 VERIFY_TOKEN）")
		dryRun   = flag.Bool("dry-run", false, "只跑判定不写回")
	)
	flag.Parse()

	if *provider == "" {
		fmt.Fprintln(os.Stderr, "✗ 缺 provider 基址：传 -provider 或设 QTDATA_PROVIDER")
		os.Exit(2)
	}
	if *token == "" && !*dryRun {
		fmt.Fprintln(os.Stderr, "✗ 缺机器令牌：写结论只认机器令牌（人身份会 401）。先用 -dry-run 自检")
		os.Exit(2)
	}

	ctx, cancel := context.WithTimeout(context.Background(), recipeverify.Timeout())
	defer cancel()

	client := recipeverify.NewClient(*provider, *token)
	started := time.Now()
	report, err := recipeverify.Verify(ctx, client, recipeverify.NewFetcher(), recipeverify.Options{
		Slug:    *slug,
		ClaimID: *claimID,
		DryRun:  *dryRun,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "✗ 跑批失败：%v\n", err)
		os.Exit(2)
	}

	fmt.Printf("── 验证配方 %s（%s，%d 条标准，耗时 %s）\n",
		report.Recipe.Slug, report.Recipe.Name, len(report.Judgments), time.Since(started).Round(time.Second))
	fmt.Printf("   采集：%s\n", report.Collected)
	for _, judgment := range report.Judgments {
		verdict := "FAIL"
		if judgment.Passed {
			verdict = "PASS"
		}
		fmt.Printf("  %s  %-12s %s\n", verdict, judgment.Criterion, judgment.Evidence)
	}
	if report.Bundle != nil {
		fmt.Printf("   交付包：%s（%s，%d 字节，sha256 %s…）\n",
			report.Bundle.Path, report.Bundle.ArtifactType(), report.Bundle.Size, report.Bundle.SHA256[:8])
	}
	fmt.Printf("── 判定 %s", report.Progress())
	if len(report.Claims) > 0 {
		fmt.Printf("；认领 %v", report.Claims)
	}
	if report.Skipped != "" {
		fmt.Printf("；%s", report.Skipped)
	}
	if report.Written > 0 {
		fmt.Printf("；写回 %d 条", report.Written)
	}
	fmt.Println()

	if report.Passed() != len(report.Judgments) {
		os.Exit(1)
	}
}
