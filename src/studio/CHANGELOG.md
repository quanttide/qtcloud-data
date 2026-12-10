# Changelog

## [studio/v0.1.0] - 2026-12-10

### 变更
- 首个正式版，功能同 studio/v0.1.0-beta.6。

## [studio/v0.1.0-beta.6] - 2026-12-09

### 变更
- 构建期注入 `PROVIDER_URL`（仓库变量）：studio 直连数据云 provider 的 `/recipes`、`/recipe-bundles`、`/recipe-bundles/{name}`、`/providers`、`/version`，不再只认构建期快照；后端未注入时仍读 `assets/data/` 快照。

## [studio/v0.1.0-beta.5] - 2026-12-09

### 新增
- 「配方数据」页：按配方列出交付包（配方、采集时间、条数、判定进度、可交付/待审），读 provider 的 `/recipe-bundles`。
- 交付包详情页：契约验收标准原文、数据表（原始值 raw 与解析值 value 并排、口径与来源逐行）、判定逐条与证据。

### 变更
- 契约页与蓝图页改读 provider 的 `/recipes`，删掉两份 seed。
- 没有注入 PROVIDER_URL 时读构建期快照（`assets/data/`），不再兜底 localhost。

### 变更
- 契约页与蓝图页改读 provider 的 `/recipes`（数据来自档案目录），删掉 `seed_contracts.json` 与 `seed_blueprints.json`；蓝图详情页不再是独立页，步骤直接列在卡片里。
- 总览页的蓝图与契约条数改从 `/recipes` 数，其余模块仍读 seed（provider 暂无对应接口）。

### 新增
- 「配方数据」页：按配方列出交付包（配方、采集时间、条数、判定进度、可交付/待审），数据来自 provider 的 `/recipe-bundles`，不走 seed。
- 详情页数据表兼容两种产出：网页抓取型配方的 `records` 与接口取数型配方的 `series`（时间序列点）同表列出。
- 交付包详情页：契约验收标准原文（standard / check / evidence）、数据表（原始值 raw 与解析值 value 并排，口径与来源逐行）、判定逐条与证据；没采到数据时如实说明原因，不补白。

## [studio/v0.1.0-beta.4] - 2026-08-08

### 修复
- 蓝图详情页移除硬编码 mock（客户画像/问卷旧案例），改为从 seed 加载（量潮科技数字化案例）
- 传输页提供商列表与总览同源（seed_dashboard.json）
- 需求数据修正：量潮科技数字化为完整项目案例，议事决议数据需求点为项目下需求（移除伪需求，展示项目归属）

## [studio/v0.1.0-beta.3] - 2026-08-08

### 变更
- seed 数据与 qtdata 案例对齐（前后台同套数据）：量潮科技数字化 · 议事决议数据需求点
  - 需求：议事决议数据需求点 / 历史周会批量整理
  - 蓝图：决议提取与标准化 / 治理与周会报告
  - 契约：决议档案 / 治理视图 / 周会决议汇总
  - 管道：决议导入 / 治理报告
  - 执行：第33周示例上线完成 / 治理视图生成 / 历史周会批量整理进行中

## [studio/v0.1.0-beta.2] - 2026-08-08

### 修复
- 总览页版本号与发布版本对齐（seed 0.1.0-beta.1 → 0.1.0-beta.2）
- 补全 alpha.1 / alpha.2 / beta.1 三个 Release 的空 notes（工具 CHANGELOG 解析不兼容 scope 前缀格式所致）
- 部署运维文档补充「Release notes 为空」坑与修复方法

## [studio/v0.1.0-beta.1] - 2026-08-08

### 重构
- 总览页改为系统汇总：按 spec 四层框架（需求→规格→实现→执行→交付）统计各模块并展示最近执行
- 导航栏遵循 spec 流程链排序：总览→需求→契约→蓝图→管道→执行→传输
- 前端独立化：总览/传输等页面改用 seed 数据，客户端不依赖服务端（不展示连接错误）

### 新增
- 需求页（DRD 列表）与 seed 数据（需求/蓝图/管道）
- 执行记录、契约页 seed 数据（参照 qtdata 模式）
- 组件测试覆盖：总览/传输/应用冒烟（6 个）

### 修复
- Web 平台崩溃：移除 dart:io Platform.environment（改用 dart-define 注入）
- 侧边栏 ListTile Material 祖先缺失断言
- 应用名统一为「量潮数据云」（manifest + index title）

## [studio/v0.1.0-alpha.2] - 2026-08-08

### 新增
- deploy-studio CI 工作流：`studio/*` tag 触发构建，OSS 上传 + CDN 刷新（data.cloud.quanttide.com）
- Terraform IaC（`infra/studio/`）：OSS 桶 + CDN 域名定义
- 脱敏版部署运维记录（`docs/dev-guide/static-site-ops.md`）

### 修复
- OSS 桶开放公共读并开启静态网站托管（关闭新桶默认的桶级 BlockPublicAccess 后生效）

## [studio/v0.1.0-alpha.1] - 2026-08-08

### 新增
- 量潮数据云控制台首个 alpha 版本（原型阶段）
- 蓝图（Blueprint）页面：列表浏览与详情查看方向规划（见 ROADMAP.md）
- deploy-studio CI 工作流：`studio/*` tag 触发构建，部署到 OSS 并刷新 CDN（data.cloud.quanttide.com）

### 修复
- Flutter 3.24 兼容：`withValues` 替换为 `withOpacity`
