# 用户指南

量潮数据云把数据采集写成配方：一条配方声明从哪取、取什么字段、怎么算通过。本指南以 CPI 月度指数采集为例，走一遍从看清单到拿数据的路径。

## 三步

1. **看清单**：在 [配方清单站](https://lite.data.cloud.quanttide.com) 浏览，或请求 `GET /recipes` 拿全量 JSON。
2. **读规格**：同一条配方里写着字段口径、参数与验收标准，取数前先读。
3. **拿数据**：交付包走 `GET /recipe-bundles`，与清单同一入口。

## 入口

| 入口 | 地址 | 用途 |
|:-----|:-----|:-----|
| 配方清单站 | https://lite.data.cloud.quanttide.com | 浏览配方与状态 |
| 服务接口 | `GET https://api.quanttide.com/qtdata/recipes` | 程序读取全量配方 |

## 示例

- [CPI 月度指数采集](cpi-monthly-index.md) —— 字段、参数、验收标准与取数路径
