# AGENTS.md - Agent 工作指南

本文件为 AI Agent 提供本仓库的长期工作规则。

## 规则

- **mcp-server 已移除，禁止单独新建**：`src/mcp-server` 已于 2026-12-10 移除，不再作为独立 scope。如再需要 MCP 能力，并入 `src/provider`，不开独立目录、不单独发版。
- **不随意使用 `.quanttide/`**：该目录只放它本职的元数据与契约文件（见 `.quanttide/README.md`）；agent 不得主动往里写运行数据或建目录，持久化数据的落点由用户指定。
- **每次重新部署都要升版本号**：内容有变动就发新版本（预发布顺延 `alpha.N`/`beta.N`），不复用已有 tag 重推部署；`deploy-*` 只认 tag，重部署就等于发新版本。
