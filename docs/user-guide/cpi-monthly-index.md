# CPI 月度指数采集

从东方财富数据中心转载的库取居民消费价格指数（月度、全国同比），整理成可入库、可引用出处的时间序列。用它说明一条配方里有什么、怎么用。

## 概览

| 项 | 值 |
|:---|:---|
| 名称 | CPI 月度指数采集 |
| 标识 | `cpi-monthly-index` |
| 契约 | `cpi-monthly` |
| 归属 | `macro-data` 宏观数据 |
| 状态 | `wip`（进行中） |
| 来源 | [东方财富数据中心 CPI 页面](https://data.eastmoney.com/cjsj/cpi.html) |

## 在哪看

配方清单站 <https://lite.data.cloud.quanttide.com> 直接浏览；程序侧读接口：

```bash
curl -s https://api.quanttide.com/qtdata/recipes
```

返回的每条记录含 `recipe`（规格）与 `blueprint`（取数蓝图）两部分，CPI 这条如下读出：

```bash
curl -s https://api.quanttide.com/qtdata/recipes \
  | python3 -c "import json,sys; print(json.dumps(json.load(sys.stdin)[0]['recipe'], ensure_ascii=False, indent=2))"
```

## 字段与口径

输出五列，每列带保证：

| 字段 | 含义 | 保证 |
|:-----|:-----|:-----|
| `period` | 统计期别，形如 `2026-11` | 不重复，按时间升序 |
| `indicator` | 指标名称 | 与接口返回一致，不改写 |
| `value` | 指数值（上年同月=100） | 可解析为数字；缺测留空，不按上期补 |
| `unit` | 计量口径 | 恒为「上年同月=100」 |
| `source` | 数据来源 | 恒为「国家统计局（东方财富数据中心转载）」，转载链路不省略 |

`value` 缺测留空、不补值，`source` 写全转载链路——引用时出处可直接落到原始来源。

## 取数参数

| 参数 | 类型 | 说明 |
|:-----|:-----|:-----|
| `report` | string | 必填，固定 `RPT_ECONOMY_CPI` |
| `window` | integer | 必填，取最近 1–120 个月，缺省 12 |

## 取数蓝图

蓝图 `cpi-monthly-fetch` 四步，从接口取数到记录成型：

1. **查转载库**：请求数据中心接口，带 `reportName=RPT_ECONOMY_CPI`，按报告期倒序取最近若干期；接口无鉴权。期望返回 JSON 且 `result.data` 非空。
2. **取分月数据**：读 `result.data` 数组；`success` 为 `false` 时按 `message` 原话记失败原因。
3. **解析序列**：期别取 `REPORT_DATE` 前七位（`2026-11`），数值取 `NATIONAL_BASE`，原始值保留接口字面量；解析不出的行丢掉。
4. **记录成型**：补指标名、口径与来源标注，按时间升序排列，记录可直接入库。

## 验收标准

一条配方带五条验收标准，交付前逐条留证：

| 标准 | 判定 | 留证 |
|:-----|:-----|:-----|
| 可达 | 请求取数接口并解析出月度点 | 状态码、耗时、解析出的点数 |
| 序列窗口 | 以末点往前推 12 个月查缺口 | 缺哪些期别 |
| 数值可解析 | 逐点解析，缺测与失败分开数 | 缺测数、解析失败数、一个样本 |
| 字段齐全 | 期别/指标/数值/口径/来源逐点不缺 | 缺任一项的条数 |
| 出处可溯 | 逐点核来源串，漏写转载即不通过 | 异常条数 |

## 交付包

交付包走 `GET /recipe-bundles`，与配方清单同一入口。配方状态为 `wip`，交付包随验收产出。
