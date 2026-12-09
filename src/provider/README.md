# `qtcloud-provider`

`qtcloud-provider` 是 Data Cloud 的 Go 后端服务。当前发布版 `v0.0.1` 仍是骨架；本地 `[Unreleased]` 已开始承接 CLI 生成的 Specification/Blueprint YAML，并提供最小可运行的 Pipeline API，供 Studio 浏览和演示。

## 当前能力

- 读取 CLI 生成的 legacy Blueprint YAML 和 Specification envelope YAML。
- `GET /blueprints`：返回 Blueprint 列表。
- `GET /blueprints/{name}`：返回单个 Blueprint 详情。
- `POST /blueprints/{name}/runs`：执行一次带 `resource` 的 Blueprint pipeline。
- `GET /process/jobs`：返回 Provider 侧执行记录。
- `GET /process/jobs/{id}`：返回单条执行记录、输入输出和 step 详情。
- `GET /recipes`：从档案目录列配方（契约、蓝图、交付包条数），lite 与 studio 的清单读它。
- `GET /recipe-bundles`：交付包列表（配方、采集时间、条数、判定进度、artifact_type），Studio 的「配方数据」页读它。
- `GET /recipe-bundles/{name}`：包内 `contract.json` / `dataset.json` / `manifest.json` 原文，供人工逐条校验。

## 配方验证任务

验证配方是量潮数据云（qtcloud-data）的活，不是人勾出来的（2026-12-09 定）。qtdata 只存证与公布：认领是企业侧动作，结论由跑过一遍的验证方用机器令牌写回。

- 验收标准从 qtdata 的 `GET /content` 取（`recipes[].acceptance[].id`），代码里不写死标准文字与 id；契约新增了标准而验证方没实现，判「未实现」并写回 `passed:false`，不静默跳过。
- **零依赖**：契约与取数入口都来自档案目录（`QTCLOUD_DATA_PROFILE_DIR/<slug>/contract.json`、`verify.json`），本服务不请求任何外部接口也能跑完一轮验证；认领与写回是对外对接，配了 `-provider` 才做。
- **元工具边界**：本服务不内置任何一条配方的取数实现。取数入口与判定参数由档案目录 `<QTCLOUD_DATA_PROFILE_DIR>/<slug>/verify.json` 声明（`collect` 命令、`window` 窗口、`source` 来源串），按声明执行脚本、按参数判标准。加一条配方只改档案仓与货架，本服务零改动。
- 一轮验证做四件事：取契约 → 真跑一遍采集 → 打成交付包 → 逐条 `PUT /api/v1/qtdata/recipe-claims/{id}/acceptance`。
- **交付单元是 Recipe + Dataset 成对**：一次验证打一个 zip（`<slug>-<UTC 时间>.zip`），内含 `contract.json`（契约原文，对方照着复核）、`dataset.json`（本次采到的记录）、`manifest.json`（每文件 sha256 与判定结论）。没通过也打包，同名不覆盖。
- 交付包落两处：`<QTCLOUD_DATA_DELIVERY_DIR>/<slug>-<UTC>.zip` 留每轮历史，`<QTCLOUD_DATA_DELIVERY_DIR>/<slug>/` 放 `contract.json` / `dataset.json` / `manifest.json` 三份原文并覆盖上一轮。后者就是档案仓按配方 slug 收定稿的位置——把 `QTCLOUD_DATA_DELIVERY_DIR` 指到档案目录，交付即直接落库，不另存一套。
- 交付包登记进 catalog 的 `registry.json`（`QTCLOUD_DATA_CATALOG_DIR` 或 `QTCLOUD_DATA_ROOT/catalog`），`recipe` 字段绑配方，`source` 记认领，`artifact_type` 五条全通过为 `final_delivery`、否则 `pre_review`。catalog 口径与 CLI 的 `catalog add --recipe` 共用，改字段两边一起改。
- 判定不通过也写回，`evidence` 必填；被 WAF 安全验证页挡住（567）时记成「被挡」，与能力缺陷分开写。
- 没有认领就不验：验证方不代造认领记录。

```bash
# 自检：只跑判定不写回
QTDATA_PROVIDER=https://<qtdata 基址> go run ./cmd/qtcloud-verify -slug market-management -dry-run

# 正式跑：结论写回，退出码 0 全通过 / 1 有标准未通过（已写回）/ 2 跑批本身失败
QTDATA_PROVIDER=https://<qtdata 基址> VERIFY_TOKEN=<机器令牌> go run ./cmd/qtcloud-verify -slug market-management
```

新增配方要加三处：`internal/recipeverify` 里登记采集器（`collectors`）、主题关键词（`keywordsBySlug`，接口型配方可留空）、以及该配方的判定集（`judgeSets`，同一个 id 在不同配方下读的字段不同）。

现有配方：

- `market-management`（麦肯锡营销案例采集）：网页抓取型，判定 id `reachable` / `url-intact` / `coverage` / `fields` / `no-body`。
- `nbs-cpi-index`（国家统计局 CPI 月度指数采集）：接口取数型，走平台 `easyquery.htm?m=QueryData`（`dbcode=hgyd` 月度），判定 id `reachable` / `series-window` / `values-numeric` / `fields` / `provenance`。`series-window` 按末点往前数 12 个月查缺口，缺哪个月就点名哪个月；`provenance` 核「国家统计局 国家数据平台」的来源标注是否齐全。

案例事实：国家数据平台的取数接口对非浏览器来源有 WAF 规则（`UrlACL`），常见回 403 且响应里带 Client IP 与 eventID。按要求这属于「被挡」，evidence 写明状态与原因，不混成数据缺陷。

## 文档

- [开发指南](docs/dev-guide/index.md)：代码落位、一次 run 走哪几段、文档怎么分。
- [版本计划](docs/dev-guide/roadmap.md)：0.0.3 的产品能力与取舍判断（原 `ROADMAP.md` 已并入此篇）。
- [TODO](TODO.md)：Provider scope 未完成任务和对应文件位置。
- [CHANGELOG](CHANGELOG.md)：Provider scope 的已完成变更记录。

## Pipeline 模型

Provider 优先读取 `pipeline.start_at` / `pipeline.states`，并兼容旧的 `pipeline.steps` 线性步骤。这个模型参考 AWS Step Functions / Amazon States Language 的核心结构，但只是内部简化 YAML DSL，不是完整 ASL 实现。

当前支持的最小状态机字段：

- `start_at`：起始 state。
- `states`：state map。
- `type: task`：当前唯一可执行 state 类型。
- `resource`：执行资源，如 `builtin:copy`、`python:<script>`、`bash:<script>`。
- `next` / `end`：顺序转移或终止。

当前暂不实现 `Choice`、`Parallel`、`Map`、`Retry`、`Catch`、`InputPath`、`ResultPath`、`OutputPath`、AWS ARN/IAM 等完整 Step Functions 能力。

## 执行资源

- `builtin:copy`：把当前输入文件复制到当前步骤输出，适合 smoke test 和内部演示。
- `python:<script>`：用 `QTCLOUD_DATA_PYTHON_BIN` 或系统默认 Python 运行脚本，参数为 `<input> <output>`。
- `bash:<script>`：用 `bash` 运行脚本，参数为 `<input> <output>`。

Pipeline 执行时，上一步输出文件会作为下一步输入文件。

## 持久化与路径边界

job 记录走 `internal/store`，按驱动分发（配置集中在 `internal/config`）：

| 项 | 缺省 | 说明 |
|----|------|------|
| `QTCLOUD_DATA_STORE_DRIVER` | `file` | `file` 写本地 JSON 文件；`oss` 写对象存储（生产 FC 用） |
| `QTCLOUD_DATA_STORE_PATH` | `<catalog>/provider-jobs.json` | 含义随驱动变：`file` 是文件路径，`oss` 是桶名（规范 `<应用>-provider`） |
| `QTCLOUD_DATA_STORE_KEY` | `provider-jobs.json` | 仅 `oss` 驱动：对象键 |
| `QTCLOUD_OSS_ENDPOINT` / `QTCLOUD_OSS_ACCESS_KEY_ID` / `QTCLOUD_OSS_ACCESS_KEY_SECRET` | 空 | 仅 `oss` 驱动：连接信息，缺了让进程启动失败，不静默降级 |

「读不到」一律当错误上报，不伪装成 0 条——对象存储会失联。

其余环境变量一律 `QTCLOUD_DATA_` 前缀，可用以下收紧本地执行边界：

- `QTCLOUD_DATA_SPEC_DIR`：Blueprint/Specification YAML 目录。
- `QTCLOUD_DATA_ROOT`：默认数据根目录。
- `QTCLOUD_DATA_PIPELINE_INPUT_DIR`：设置后，run API 的 `input_path` 必须位于该目录下。
- `QTCLOUD_DATA_PIPELINE_WORK_ROOT`：设置后，run API 的 `work_dir` 必须位于该目录下；未传 `work_dir` 时按 job id 在该目录下创建。该根目录不存在时 Provider 会自动创建。
- `QTCLOUD_DATA_PIPELINE_SCRIPT_DIR`：脚本资源必须位于该目录下；Provider 会解析真实路径，拒绝 symlink/junction 逃逸。

## 本地运行

从仓库根目录进入 Provider：

```powershell
cd src/provider
$repoRoot = (Resolve-Path ..\..).Path
$env:QTCLOUD_DATA_ADDR = ":8080"
$env:QTCLOUD_DATA_SPEC_DIR = Join-Path $repoRoot "src\cli\.quanttide\data\spec"
$env:QTCLOUD_DATA_ROOT = Join-Path $repoRoot "src\cli\.quanttide\data"
$env:QTCLOUD_DATA_PIPELINE_WORK_ROOT = Join-Path $repoRoot ".codex-run\provider-work"
go run .\cmd\qtcloud-provider
```

运行一次 Blueprint：

```powershell
$repoRoot = (Resolve-Path ..\..).Path
$inputPath = Join-Path $repoRoot ".codex-run\demo-raw.csv"
Invoke-RestMethod -Method Post `
  -Uri "http://127.0.0.1:8080/blueprints/customer-chat/runs" `
  -ContentType "application/json" `
  -Body (@{
    customer_id = "demo"
    input_path = $inputPath
  } | ConvertTo-Json)
```

## 验证

```powershell
go test ./...
go vet ./...
```
