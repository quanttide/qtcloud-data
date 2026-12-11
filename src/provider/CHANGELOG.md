# CHANGELOG


## [0.1.1-alpha.2] - 2026-12-11

## Added
- 新增量潮数据云门户站点及小程序定位介绍页，首页按路线图改版，突出产品定位与核心能力
- 用户文档新增 API 接口参考，以 CPI 配方为例，文档结构调整为以配方为中心，并上线 GitHub Pages 与 OSS/CDN 部署
- 数据服务接入 API 网关 api.quanttide.com/qtdata
- CORS 默认允许 studio 子域跨域访问

## Changed
- 数据目录默认根由 `.quanttide/data` 迁至 `data/`，本地持久层与业务数据统一存放，运行数据纳入忽略清单
- 持久层数据迁移至自有 OSS，不再依赖档案目录读取
- 文档补全文档写作约定并移入开发指南，配方页改为用户视角，精简重复叙述、补全入口网址
- README 与持久层现状对齐，新增 CONTRIBUTING 与 AGENTS 说明
- CHANGELOG 仅保留用户可见变更，移除部署链路与端点信息

## Fixed
- 修复 studio 部署 CDN 刷新域名错误，改指向 studio 子域
- 修复入口 HTML 缓存策略，改为 no-cache 并对产物使用短缓存，解决发版后白屏问题
- 修复接口参考文档失效锚点

## Removed
- 移除 qtcloud-devops skill
- 删除 qtcloud-import 迁移命令及相关引用
## [Unreleased]

### 变更
- 补完「数据根不再落 `.quanttide/`」（0.1.1-alpha.1 的遗留）：`CatalogDir` / `DeliveryDir` / `PipelinesDir` / `StorePath` 的兜底值与 `specstore` 的 SpecDir 兜底全部改指 `data/`，代码不再引用 `.quanttide/`。

## [0.1.1-alpha.1] - 2026-12-10

### 变更
- 数据搬进自己的 OSS：配方、交付包、catalog 全走 `store.Objects` 持久层（file/oss 双驱动，key 即路径/对象键），生产读写 provider 自己的桶。
- 下线档案目录读取：删 `ProfileDir`，镜像不再打包档案快照，FC 不再挂本地 catalog/delivery 路径；deploy-lite / deploy-studio 构建期改从 provider 桶导出快照。
- 本地开发的数据根改用 provider 目录下的 `data/`（gitignore 过滤），不再落 `.quanttide/`。
- 删除迁移命令 `qtcloud-import`。

## [0.1.0] - 2026-12-10

### 变更
- 首个正式版，功能同 0.1.0-alpha.1。

## [0.1.0-alpha.1] - 2026-12-09

### Changed
- 零依赖：契约快照改从档案目录读（`<PROFILE_DIR>/<slug>/contract.json`），不再请求 qtdata 的 `/content`；认领与写回降为可选——不配 `-provider` 就只判定、打包、落档。`qtcloud-verify` 因此可以完全本地跑。
- 新增 `GET /recipes`：从档案目录列配方（契约 + 蓝图 + 交付包条数），界面层不再各存一份常量。
- 采集去配方化：删掉 `mckinseyCollector` / `nbsCollector` / `eastmoneyCollector` 与 `collectors`、`judgeSets`、`keywordsBySlug` 三张按 slug 分叉的表，改为执行档案目录 `verify.json` 声明的取数入口（子进程，stdout 输出 JSON）。
- 判定去配方化：`nbsJudges` / `eastmoneyJudges` 合并成一套通用实现，窗口、来源串等差异由 `verify.json` 的参数给；`JudgeAll` 不再需要 slug。
- 依据见 `docs/deviation-2026-12-09-recipe-verify.md`：元工具不持具体配方实现。

### Changed
- 持久化按驱动分发：`internal/store` 的 `New(Config{Driver,Path,Key})` 支持 `file`（默认，本地 JSON）与 `oss`（对象存储）；`Config.Path` 语义随驱动变——`file` 是文件路径，`oss` 是桶名。「读不到」一律当错误上报，不再伪装成 0 条。
- 配置统一收口到 `internal/config`：默认值 + 环境变量覆盖，前缀 `<应用>_` 改为 `QTCLOUD_DATA_`（原 `PORT` / `JOB_STORE_PATH` / `PROFILE_DIR` / `CATALOG_DIR` / `DELIVERY_DIR` / `DATA_ROOT` / `SPEC_DIR` / `PIPELINE_*` / `PYTHON_BIN` / `ALLOWED_ORIGINS` / `DROPBOX_ACCESS_TOKEN`），OSS 凭证沿用组织统一前缀 `QTCLOUD_OSS_*`。
- Go module 改为 `github.com/quanttide/qtcloud-data-provider`，与镜像名、FC 函数名同一短名（原裸名 `qtcloud-provider` 是历史遗留）。
- FC 上 job 记录改走对象存储（桶 `qtcloud-data-provider`），实例回收不再丢历史 job。
- 跨域缺省放行名单加 studio 线上域名（`https://data.cloud.quanttide.com`），studio 可直接读接口。
- FC 上的 `QTCLOUD_DATA_DELIVERY_DIR` 指向镜像内的档案快照（`/app/profile`），`GET /recipe-bundles` 才读得到定稿；指到 `/tmp` 等于永远空列表。
- `/recipes` 里的 `bundles` 计数改与交付包列表同一口径：数交付目录里的定稿与历轮 zip（有定稿时 zip 不重复计），catalog 的 `registry.json` 只补登记未落档的；原口径只读 catalog，线上 catalog 在临时盘，计数恒为 0。

### Added
- `Dockerfile` 与 `.github/workflows/deploy-provider.yml`：provider 首次上线阿里云 FC（函数 `qtcloud-data-prod`，端口 8080），档案快照构建期打进镜像（`PROFILE_DIR=/app/profile`），job store 与 catalog 落 `/tmp`（FC 只有 `/tmp` 可写）。
- `cmd/qtcloud-export`：把配方清单与交付包导出成静态 JSON，供没有后端的静态站直接读；导出内容来自档案目录。
- `ListBundles` 与 `ReadBundle` 认档案里的定稿目录（`<slug>/` 三份原文），同一配方有定稿时它的历轮 zip 只作留档、不进列表。

- CPI 转录源：`cpi-monthly-index` 配方改从东方财富数据中心的转载库取数（原国家统计局接口在本网络被 WAF 按 UrlACL 一律 403，浏览器同样 403）。采集器 `eastmoneyCollector` + 判定集 `eastmoneyJudges`，`provenance` 要求来源标注写全「国家统计局（东方财富数据中心转载）」，只写一手来源判不通过。
- 交付包 `dataset.json` 增设 `series` 字段承接时间序列点（`records` 仍留给网页抓取型配方），`count` 为两者之和。
- 只读接口 `GET /recipe-bundles` 与 `GET /recipe-bundles/{name}`：交付包列表与包内三份原文，供 Studio 展示与人工校验。
- `Judgment` 的 JSON 字段改为 `criterion` / `passed` / `evidence`，与 qtdata 的 acceptance 请求体同形，交付包 manifest 直接可读。
- 新配方 `nbs-cpi-index`（国家统计局 CPI 月度指数采集）：接口型采集器走国家数据平台 `QueryData`，判定集 `reachable` / `series-window` / `values-numeric` / `fields` / `provenance`。
- 判定按配方分派（`judgeSets`）：同一个标准 id 在不同配方下读不同字段，网页抓取读 Records，接口取数读 Series。
- `Result` 增加 `Series`（序列点）与显式 `Blocked`/`BlockedWhy`：被挡原因由采集器写明，判定层统一加「被挡：」前缀，不再各处重复。
- 交付包：一轮验证打成 `<slug>-<UTC>.zip`，内含 contract.json（契约原文）、dataset.json（本次记录）、manifest.json（sha256 与判定结论）；没通过也打包，同名不覆盖。
- 交付包登记进 catalog 的 registry.json，`recipe` 字段绑配方，`artifact_type` 按判定结果取 final_delivery / pre_review。
- 配方验证任务 `cmd/qtcloud-verify` 与 `internal/recipeverify`：取 qtdata 契约的验收标准 id、真跑一遍采集、逐条写回结论与证据。
- 判定按契约 id 分发（reachable / url-intact / coverage / fields / no-body），契约新增未实现的标准判「未实现」并写回，不静默跳过。
- 被 WAF 安全验证页挡住（567）时记「被挡」，与能力缺陷分开写进 evidence；判定不通过同样写回。
- 没有认领就不验，验证方不代造认领记录；`-dry-run` 只判不写。
- 读取 CLI 生成的 legacy Blueprint YAML 与 Specification envelope YAML。
- 新增 `GET /blueprints` 和 `GET /blueprints/{name}`，供 Studio 浏览蓝图列表和详情。
- 支持 Blueprint `pipeline.start_at` / `pipeline.states` 状态机字段，兼容旧 `pipeline.steps`。
- 新增 `POST /blueprints/{name}/runs`，从 Blueprint 读取 Pipeline 并执行一次本地 run。
- 新增 `GET /process/jobs/{id}`，返回单条 job 的输入、输出、错误和 step 详情。
- Pipeline 执行器支持 `builtin:copy`，以及受 `PIPELINE_SCRIPT_DIR` 限制的 `python:<script>` / `bash:<script>` 脚本资源。
- process job 记录扩展为包含 blueprint、pipeline、input、output、status、started_at、finished_at 和 step 结果。
- process job 支持文件持久化；Provider 启动时通过 `JOB_STORE_PATH` / `CATALOG_DIR` / `DATA_ROOT` 定位 catalog job 文件并加载历史记录。
- Pipeline 某一步失败时，job 会保留已完成步骤和失败步骤的输入、输出、资源与状态，便于 Studio 展开排查。
- 设置 `PIPELINE_WORK_ROOT` 且目录尚不存在时，Provider 会自动创建工作根目录，再按 job id 创建本次 run 的工作目录。

### Changed
- 文档：端根 `ROADMAP.md` 并入 `docs/dev-guide/roadmap.md` 后删除；新增 `docs/dev-guide/index.md`（代码落位、一次 run 走哪几段、文档怎么分）。README 的文档索引随之更新。

### Security
- Blueprint 执行接口不会直接执行任意 shell 字符串；脚本资源只按参数化方式调用解释器，并限制脚本真实路径位于 `PIPELINE_SCRIPT_DIR` 下。
- 支持用 `PIPELINE_INPUT_DIR` / `PIPELINE_WORK_ROOT` 收紧 run API 的输入和工作目录边界，并解析真实路径以拒绝 symlink/junction 逃逸。
- Pipeline 执行失败时 HTTP 响应只返回泛化错误，详细错误记录在服务端日志。

## [0.0.1] - 2026-07-10

### Added
- Provider 接口定义（对应 Rust StorageProvider trait）。
- Dropbox 传输实现。
- S3 传输实现（stub）。
- HTTP API 骨架（4 个端点）。
- Pipeline 执行引擎（stub）。
- 内存存储（process job 记录）。
- Go 项目结构和模块化架构。
