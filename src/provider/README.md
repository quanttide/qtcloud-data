# `qtcloud-provider`

`qtcloud-provider` 是量潮数据云的 Go 后端服务：配方清单与交付包下发、配方验证、Pipeline 执行与传输。数据正本在它自己的 OSS 桶（`qtcloud-data-provider`）里，本服务不依赖任何外部资料仓。

## 当前能力

- 读取 CLI 生成的 legacy Blueprint YAML 和 Specification envelope YAML。
- `GET /healthz`：存活检查（免鉴权），FC 与 k8s 探活打这个路径。
- `GET /blueprints`：返回 Blueprint 列表。
- `GET /blueprints/{name}`：返回单个 Blueprint 详情。
- `POST /blueprints/{name}/runs`：执行一次带 `resource` 的 Blueprint pipeline。
- `GET /process/jobs`：返回 Provider 侧执行记录。
- `GET /process/jobs/{id}`：返回单条执行记录、输入输出和 step 详情。
- `GET /recipes`：从持久层列配方（契约、蓝图、交付包条数），lite 与 studio 的清单读它。
- `GET /recipe-bundles`：交付包列表（配方、采集时间、条数、判定进度、artifact_type），Studio 的「配方数据」页读它。
- `GET /recipe-bundles/{name}`：包内 `contract.json` / `dataset.json` / `manifest.json` 原文，供人工逐条校验。

## 配方验证任务

验证配方是量潮数据云（qtcloud-data）的活，不是人勾出来的（2026-12-09 定）。qtdata 只存证与公布：认领是企业侧动作，结论由跑过一遍的验证方用机器令牌写回。

- 验收标准从 qtdata 的 `GET /content` 取，代码里不写死标准文字与 id；新增而未实现的标准判「未实现」并写回 `passed:false`，不静默跳过。
- **零依赖**：契约与取数入口都来自持久层，不请求任何外部接口也能跑完一轮验证；认领与写回是对外对接，配了 `-provider` 才做。
- **元工具边界**：本服务不内置任何配方的取数实现，取数入口与判定参数由 `recipe/<slug>/verify.json` 声明；执行前把该目录铺到临时目录跑脚本，跑完即清。
- 一轮验证做四件事：取契约 → 真跑一遍采集 → 打成交付包 → 逐条 `PUT /api/v1/qtdata/recipe-claims/{id}/acceptance`。
- **交付单元是 Recipe + Dataset 成对**：一次验证打一个 zip，内含 `contract.json`、`dataset.json`、`manifest.json`；没通过也打包，同名不覆盖。
- 交付包落持久层两处：`delivery/<slug>-<UTC>.zip` 留每轮历史，`delivery/<slug>/` 放三份原文作定稿，覆盖上一轮。
- 交付包登记进 `catalog/registry.json`，`recipe` 绑配方，`artifact_type` 全通过为 `final_delivery` 否则 `pre_review`。
- 判定不通过也写回，`evidence` 必填；被 WAF 安全验证页挡住（567）时记成「被挡」，与能力缺陷分开写。
- 没有认领就不验：验证方不代造认领记录。

配方以持久层 `recipe/` 下的目录为准，当前是 `cpi-monthly-index`。加配方不改本服务代码：把契约、蓝图、`verify.json` 与取数脚本放进一个目录，导入持久层即可。

```bash
# 自检：只跑判定不写回
QTDATA_PROVIDER=https://<qtdata 基址> go run ./cmd/qtcloud-verify -slug cpi-monthly-index -dry-run

# 正式跑：结论写回，退出码 0 全通过 / 1 有标准未通过（已写回）/ 2 跑批本身失败
QTDATA_PROVIDER=https://<qtdata 基址> VERIFY_TOKEN=<机器令牌> go run ./cmd/qtcloud-verify -slug cpi-monthly-index
```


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

数据分两层，都在 `internal/store`，按驱动分发（配置集中在 `internal/config`）：

- 数据对象（配方、交付包、catalog）走 `Objects`：`oss` 驱动落桶 `qtcloud-data-provider`（生产），`file` 驱动落本地 `data/` 目录（开发，已 gitignore）。key 即路径：`recipe/<slug>/<文件>`、`delivery/<包名>.zip`、`delivery/<slug>/<文件>`（定稿）、`catalog/registry.json`。
- job 记录走 `Store`，同样 `file` / `oss` 两驱动，配置项共用下表。

| 项 | 缺省 | 含义 |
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
- `QTCLOUD_DATA_PIPELINE_WORK_ROOT`：设置后 `run` API 的 `work_dir` 必须位于该目录下，未传时按 job id 在其下创建；目录不存在会自动创建。
- `QTCLOUD_DATA_PIPELINE_SCRIPT_DIR`：脚本资源必须位于该目录下；Provider 会解析真实路径，拒绝 symlink/junction 逃逸。

## 本地运行

```bash
cd src/provider
QTCLOUD_DATA_ADDR=:8080 go run ./cmd/qtcloud-provider
```

本地默认 `file` 驱动，数据对象在 `data/`、job 记录在 `<catalog>/provider-jobs.json`。要读生产桶（如导出配方快照）时切 `oss` 驱动：

```bash
QTCLOUD_DATA_STORE_DRIVER=oss QTCLOUD_DATA_STORE_PATH=qtcloud-data-provider \
QTCLOUD_OSS_ACCESS_KEY_ID=<AK> QTCLOUD_OSS_ACCESS_KEY_SECRET=<SK> \
go run ./cmd/qtcloud-export -out /tmp/snap
```

运行一次 Blueprint：

```bash
curl -X POST http://127.0.0.1:8080/blueprints/customer-chat/runs \
  -H 'Content-Type: application/json' \
  -d '{"customer_id":"demo","input_path":"/path/to/demo-raw.csv"}'
```

## 验证

```bash
go test ./...
go vet ./...
```
