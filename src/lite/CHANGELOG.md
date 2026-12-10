# CHANGELOG

所有显著变更都将记录在此文件中。

格式基于 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.0.0/)。

---

## [0.1.0]

### 变更
- 首个正式版，功能同 0.1.0-beta.12。

## [0.1.0-beta.12]

### 变更
- 构建期注入 `VITE_PROVIDER_URL`（仓库变量 `PROVIDER_URL`）：页面直接读数据云 provider 的 `GET /recipes`，不再只认构建时快照；后端没配时仍回落到快照，静态站照旧独立可用。

## [0.1.0-beta.11]

### 修复
- 配方快照改为构建期打进 bundle：静态文件走 CDN 会被静态网站错误页吞成 index.html，页面读不到数据。
- CI 的导出目标、校验与档案来源一并修正：从档案仓只读拉一份正本再导出，空清单直接失败，不悄悄上线空白页。

## [0.1.0-beta.8]

### 修复
- 部署时从档案仓（profile-of-data-engineering）只读拉一份配方正本再导出快照：档案不在本仓，先前在 CI 里读不到，导出 0 条却照样上线。

## [0.1.0-beta.6]

### 新增
- 没有后端时读同域静态快照 `data/recipes.json`：由 provider 的 `qtcloud-export` 在构建时从档案目录导出，数据仍是同一批，不是手写常量。配了 `VITE_PROVIDER_URL` 则直连接口。

## [0.1.0-beta.5]

### 修复
- 页标题与描述改「配方清单」：原先写的是「解决方案清单」，Solution 不是本端术语。
- 连不上数据云时写明是哪个基址不可达，不再只显示浏览器的 `Failed to fetch`。

### 变更
- 去掉内置的 8 条配方、契约与蓝图常量：清单改读 provider 的 `GET /recipes`（数据来自档案目录）。加配方只改档案，本端不改代码、不重发版；读不到时空态说明原因，不拿旧数据兜底。
- 详情页补「验收标准」一节（标准 id、怎么判、留什么证），契约字段与蓝图步骤照旧一页展示。

### 新增
- 配方「CPI 月度指数采集」（`cpi-monthly-index`，类别 `macro-data 宏观数据`）：契约 `cpi-monthly`、蓝图 `cpi-monthly-fetch`，来源为东方财富数据中心转载的国家统计局月度数据，来源字段要求写全转载链路。
- 新增配方「国家统计局 CPI 月度指数采集」（`nbs-cpi-index`，类别 `macro-data 宏观数据`）：契约 `nbs-cpi-monthly` 五个输出字段，蓝图 `nbs-cpi-fetch` 四步（建会话 → 接口取数 → 解析序列 → 记录成型）。库存清单从四条变五条、类别从两个变三个。

## [0.1.0-beta.3] - 2026-12-09

- 清单卡片去掉重复的类别标签：类别只作分组标题，卡片上只留配方名与摘要

- 配方详情回到一页展示：契约与蓝图不再各开一页（去掉 `/contracts/{name}`、`/blueprints/{name}`），同页看交付结构与数据流

- 作业步骤并进蓝图：Recipe 去掉 `steps` 字段，做法写进蓝图对应步骤的 `description`；货架载荷的 `steps` 由蓝图按执行次序导出

- 契约字段改用表格：输入、输出各一张，列为「字段 / 类型 / 含义 / 约束或承诺」

- 数据流画成流程图：步骤作节点，节点间连接器标出流过去的数据名，depends 写进节点；上架页载荷默认展开，不再多一层折叠

## [0.1.0-beta.2] - 2026-12-09

- 配方改回功能名：「麦肯锡营销案例采集」，slug 随功能名走 `mckinsey-marketing-cases`，不再用类别名当 slug；类别是粗分类，只为方便业务理解功能

- 命名对齐 DataOps 术语：`Solution` 全部改为 `Recipe`——`models/recipe.ts`、`/recipes/{slug}`、`RecipeDetail`、`recipes` / `getRecipe` / `recipesOf`，中文文案统一叫「配方」

- 类别（category）移出代码：删掉 `Direction` 枚举与 `directions` 常量，配方自带 `belongsTo`，清单按它归组，代码里不存类别表与类别说明

- Recipe 拆开做：配方、契约、蓝图三个实体各自成模型（`recipe.ts` / `contract.ts` / `blueprint.ts`）与各自一页（`/recipes/{slug}`、`/contracts/{name}`、`/blueprints/{name}`）

- 契约页：输入与输出两侧字段，带 type、约束、承诺，enum 摊开合法取值

- 蓝图页：workflow 竖链，按 depends 与列表顺序排执行次序，每步标 `from → to`、预期与前置

- 上架载荷加 `contracts`（按字段名为键的 map，与 handbook 同形）；蓝图不上架，上架缺口分「挡上架」与「内部要修」两类

- 按 lite 初始化方案重建外壳：顶栏（量潮数据云 Lite）、底栏两个页签（清单、上架）、页签即路由，详情走页内路由

- 新增上架页：库存每条方案的货架载荷（slug/name/belongsTo/summary/status/steps）与缺口清单，事实源入口与方向分组不上架

- 目录按 lite 惯例分层：`components/`、`pages/`、`models/`、`routes.ts`；`solutions.ts` 并入 `models/solution.ts` 并补 slug

## [0.1.0-beta.1] - 2026-11-27

- 正式上架：去掉「研发中」状态标记；首页改聚合列表打包单元

- 麦肯锡营销案例方案落地实做：六步方案（可达性、UA 反爬、栏目定位、列表解析、主题筛选、详情元数据），状态转研发中

- 初始化：qtcloud-data-lite 数据解决方案清单（营销管理与数据工程两方向、四个在研方案）
