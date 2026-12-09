# qtcloud-data-lite

量潮数据云的**库存侧轻端**——手机上翻库存里有什么方案、哪些交得上货架。

与货架（量潮数据 Lite，对外消费面）区分：货架只摆已确认的成品，客户按配方取用；本端管在研方案、事实源入口与上架载荷，不对客户开放。

- 线上：<https://lite.data.cloud.quanttide.com>
- 桶：`qtcloud-data-lite`

## 服务谁

内部数据工程人员。看清单的人要知道每个方案走到哪一步、方法本体在哪；管上架的人要知道这条方案交给货架还缺什么。

## 页签

页签即路由，两个：

| 页签 | 路径 | 干什么 |
|------|------|--------|
| 清单 | `/` | 按方向（营销管理、数据工程）分组列方案；一条方案的步骤与事实源入口在 `/solutions/{slug}` |
| 上架 | `/shelf` | 每条方案要交给货架的那份载荷，以及还差哪几样才摆得上 |

页内路由（`/solutions/{slug}`）不上栏。

## 库存给货架提供什么

货架要的是一条配方，不是一整个页面。库存侧按这条形状交，字段名不改：

```json
{
  "slug": "market-management",
  "name": "获取麦肯锡官网的营销案例",
  "belongsTo": "market-management 营销管理",
  "summary": "从麦肯锡官网采集营销案例，沉淀为营销管理的外部对标素材。",
  "status": "wip",
  "steps": ["可达性探测", "…"]
}
```

- **上架的是配方，不是清单条目。** `direction`（分组用）与 `source`/`sourceLabel`（事实源入口）是库存侧身份，留在本端，不上架。
- **`belongsTo` 由方向派生**，形如 `market-management 营销管理`，不手写第二份。
- **状态只有 `wip`、`live` 两个值**，与货架同口径；库存标 `wip` 的，上架页会记一条「状态未确认」，不谎称可上架。
- **改内容不重部署货架。** 配方由货架自己的 provider 下发，库存侧确认一条就把载荷交给 provider 发一版；本端重部署只跟本端页面有关。
- **`slug` 一条一个，全端唯一。** 麦肯锡那条在货架上已用方向名 `market-management` 作 slug，库存侧沿用，避免上架后出两条同名配方。

## 开发

```bash
npm install
npm run dev      # http://localhost:5173
npm test         # vitest
npm run lint     # eslint
npm run build    # tsc -b && vite build，产物 dist/
```

目录按 lite 惯例：`components/`（AppBar、TabBar）、`pages/`（一页一文件）、`models/`（一实体一文件，同名 `.test.ts`）、`routes.ts`（路径与页签的唯一来源）。

## 发布

推送 `lite/*` tag 触发 `.github/workflows/deploy-lite.yml`：`npm ci` → `npm run build` → 上传 OSS 桶 `qtcloud-data-lite` → 刷新 CDN `lite.data.cloud.quanttide.com`。

## 许可

随仓库 [CC BY 4.0](../../LICENSE)。
