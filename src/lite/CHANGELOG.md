# CHANGELOG

所有显著变更都将记录在此文件中。

格式基于 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.0.0/)。

---

## [Unreleased]

- 按 lite 初始化方案重建外壳：顶栏（量潮数据云 Lite）、底栏两个页签（清单、上架）、页签即路由，详情走页内路由

- 新增上架页：库存每条方案的货架载荷（slug/name/belongsTo/summary/status/steps）与缺口清单，事实源入口与方向分组不上架

- 目录按 lite 惯例分层：`components/`、`pages/`、`models/`、`routes.ts`；`solutions.ts` 并入 `models/solution.ts` 并补 slug

- 正式上架：去掉「研发中」状态标记；首页改聚合列表打包单元

- 麦肯锡营销案例方案落地实做：六步方案（可达性、UA 反爬、栏目定位、列表解析、主题筛选、详情元数据），状态转研发中

- 初始化：qtcloud-data-lite 数据解决方案清单（营销管理与数据工程两方向、四个在研方案）
