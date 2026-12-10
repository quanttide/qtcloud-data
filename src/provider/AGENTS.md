# AGENTS.md

本文件为 AI Agent 提供 provider（`src/provider`）的工作规则。

## 规则

- 数据只从持久层读写：配方、交付包、catalog 一律走 `internal/store` 的 `Objects`，不引入档案仓、外部目录或一次性导出文件作为数据来源。
- 本地数据根是 `data/`（已 gitignore）；不往 `.quanttide/` 写任何运行数据。
- 不自造迁移、导入、导出一类的辅助命令；确有需要先向用户提议，命令归 CLI，通过 skill 使用。
- 改 `registry.json` 字段时与 CLI 侧口径一起改，不单边变更。
- 提交前在本目录跑 `gofmt -l .`、`go vet ./...`、`go test ./...`，三者干净再提交。
- 发布走 `qtcloud-devops release`：`version.go`、`CHANGELOG.md` 条目、tag 三者一致，先 audit 后 publish，不跳过预检。
