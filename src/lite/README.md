# qtcloud-data-lite

量潮数据云的**库存侧轻端**——手机上翻库存里有什么配方、哪些交得上货架。

与货架（量潮数据 Lite，对外消费面）区分：货架只摆已确认的成品，客户按配方取用；本端管在研配方、事实源入口与上架载荷，不对客户开放。

- 线上：<https://lite.data.cloud.quanttide.com>
- 桶：`qtcloud-data-lite`

## 服务谁

内部数据工程人员。看清单的人要知道每条配方走到哪一步、方法本体在哪；管上架的人要知道这条配方交给货架还缺什么。

## 页签

页签即路由，两个：

| 页签 | 路径 | 干什么 |
|------|------|--------|
| 清单 | `/` | 按配方自带的类别归组（营销管理、数据工程、宏观数据）；一条配方的步骤与事实源入口在 `/recipes/{slug}` |
| 上架 | `/shelf` | 每条配方要交给货架的那份载荷，以及还差哪几样才摆得上 |

页内路由只有一个：`/recipes/{slug}`，一条配方**全在一页**——交付结构（契约）与数据流（蓝图）都在这页，不另开页。

## 数据从哪来

本端**不内置任何配方**。清单、契约字段、蓝图步骤全部来自数据云 provider 的 `GET /recipes`——那一条接口从档案目录（`PROFILE_DIR/<slug>/` 的 `contract.json` 与 `blueprint.json`）读出。所以：

- 加一条配方只改档案目录，本端不用改代码、不用重新发布。
- provider 不可达时本页为空并说明原因，**不拿旧数据兜底**；档案里没有的配方就不显示。
- provider 基址构建时注入：`VITE_PROVIDER_URL=https://… npm run build`，缺省 `http://localhost:8080`。跨域访问需要 provider 放行本端来源。

模型分开建（`recipe.ts` / `contract.ts` / `blueprint.ts`），只放类型与派生逻辑，不放数据；数据入口在 `api/recipes.ts`，加载状态在 `api/useRecipes.ts`。页面不拆：

- **契约用表格**：输入一张、输出一张，列头是「字段 / 类型 / 含义 / 约束或承诺」，enum 的取值跟类型同格。
- **蓝图画成流程图**：节点是步骤，节点之间的连接器标出流过去的数据名（上一步的 `to` 就是下一步的 `from`），depends 写成节点内一行「在 X 之后」。
- **作业步骤不再单列**：人怎么干并进蓝图对应步骤的 `description`，一条配方只有数据流一种步骤。

## 库存给货架提供什么

货架要的是一条配方，不是一整个页面。库存侧按这条形状交，字段名不改：

```json
{
  "slug": "mckinsey-marketing-cases",
  "name": "麦肯锡营销案例采集",
  "belongsTo": "market-management 营销管理",
  "summary": "从麦肯锡官网采集营销案例，沉淀为营销管理的外部对标素材。",
  "status": "wip",
  "steps": ["可达性探测", "…"],
  "contracts": [
    {
      "name": "mckinsey-marketing-case",
      "input": { "site": { "type": "string", "doc": "采集站点域名" } },
      "output": { "title": { "type": "string", "doc": "案例标题" } }
    }
  ]
}
```

- **上架的是配方与契约，不是蓝图。** 客户拿契约验收交付结构，蓝图是内部实现面（怎么跑），不进载荷；但载荷里的 `steps` 由蓝图按执行次序导出，形如「可达性探测：…」。
- **契约的 `input`/`output` 转成以字段名为键的 map**，与 handbook 的 Contract 格式同形；内存里用数组保序，只为渲染稳定。
- **`direction`（分组用）与 `source`/`sourceLabel`（事实源入口）** 是库存侧身份，留在本端，不上架。
- **`belongsTo` 是配方自带的数据**，形如 `market-management 营销管理`；类别是粗分类，只为方便业务理解功能，配方名才是具体功能名，多条配方可以同属一类。类别不是代码里的枚举，代码里不存类别表，也不存类别的中文名与说明——那两样各有正本，本端不复制。清单按 `belongsTo` 归组，组与顺序全部照数据来。
- **状态只有 `wip`、`live` 两个值**，与货架同口径；库存标 `wip` 的，上架页会记一条「状态未确认」，不谎称可上架。
- **缺口只有一类：挡上架的。** 缺 slug / 缺摘要 / 状态未确认 / 缺契约 / 契约自身有缺口 / 缺蓝图 / 蓝图引用的契约不存在 / 依赖悬空或成环，都记在挡项里。
- **改内容不重部署货架。** 配方由货架自己的 provider 下发，库存侧确认一条就把载荷交给 provider 发一版；本端重部署只跟本端页面有关。
- **`slug` 一条一个，全端唯一，跟着配方功能名走，不跟类别走。** 「麦肯锡营销案例采集」是配方名，`mckinsey-marketing-cases` 是它的 slug；货架上那一条当初用类别名 `market-management` 作了 slug，两支不一致，上架前得先把货架那条的 slug 改过来，否则同一份配方会摆两条。

## 开发

```bash
npm install
npm run dev      # http://localhost:5173
npm test         # vitest
npm run lint     # eslint
npm run build    # tsc -b && vite build，产物 dist/
```

目录按 lite 惯例：`components/`（AppBar、TabBar）、`pages/`（一页一文件）、`models/`（一实体一文件，同名 `.test.ts`）、`routes.ts`（路径与页签的唯一来源）。模型层三个实体：`recipe.ts`（配方）、`contract.ts`（契约）、`blueprint.ts`（蓝图），`shelf.ts` 只管上架载荷与缺口。

## 发布

推送 `lite/*` tag 触发 `.github/workflows/deploy-lite.yml`：`npm ci` → `npm run build` → 上传 OSS 桶 `qtcloud-data-lite` → 刷新 CDN `lite.data.cloud.quanttide.com`。

## 许可

随仓库 [CC BY 4.0](../../LICENSE)。
