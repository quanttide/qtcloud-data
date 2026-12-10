# 数据云接口

数据云服务对外只暴露一组 JSON 接口：配方清单、交付包与运行记录都从这里取。

## 基址与约定

| 项 | 值 |
|:---|:---|
| 基址 | `https://api.quanttide.com/qtdata` |
| 鉴权 | 匿名读，无 token |
| 跨域 | 仅放行清单站、工作台与本地开发端口 |
| 成功响应 | JSON，`Content-Type: application/json` |
| 失败响应 | 纯文本错误信息 + HTTP 状态码 |

## 端点

| 方法 | 路径 | 说明 |
|:-----|:-----|:-----|
| GET | `/version` | 服务名与版本 |
| GET | `/providers` | 可用的传输后端 |
| GET | `/recipes` | 配方清单：配方规格 + 蓝图 + 交付包条数 |
| GET | `/recipe-bundles` | 交付包列表 |
| GET | `/recipe-bundles/{name}` | 交付包原文：契约、数据、判定 |
| GET | `/blueprints` | 蓝图列表 |
| GET | `/blueprints/{name}` | 蓝图详情 |
| POST | `/blueprints/{name}/runs` | 按蓝图触发一次运行 |
| GET | `/process/jobs` | 运行记录列表 |
| GET | `/process/jobs/{id}` | 单条运行记录 |
| POST | `/transfer/send` | 本地文件上传到后端 |
| POST | `/transfer/receive` | 从 URL 取文件落地 |

## 配方与交付

### GET /version

```bash
curl https://api.quanttide.com/qtdata/version
```

```json
{"service": "qtcloud-provider", "version": "v0.1.1-alpha.1"}
```

### GET /providers

返回已接的传输后端标识。

```json
["dropbox", "s3"]
```

### GET /recipes

返回全部配方的摘要，按 `slug` 排序；单条配方解析失败时跳过，不中断整页。

```bash
curl https://api.quanttide.com/qtdata/recipes
```

```json
[
  {
    "recipe": {"slug": "cpi-monthly-index", "name": "CPI 月度指数采集", "status": "wip", "...": "..."},
    "blueprint": {"name": "cpi-monthly-fetch", "steps": []},
    "bundles": 0
  }
]
```

| 字段 | 类型 | 说明 |
|:-----|:-----|:-----|
| `recipe` | object | 配方规格，见[配方结构](#配方结构) |
| `blueprint` | object \| 缺省 | 取数蓝图，见[蓝图结构](#蓝图结构) |
| `bundles` | integer | 该配方已有交付包条数，来自 catalog |

### GET /recipe-bundles

返回已有交付包列表，当前为空数组表示尚无交付包产出。

```json
[]
```

### GET /recipe-bundles/{name}

按配方标识取交付包，返回包内三份原文：契约（`contract`）、数据（`data`）、判定（`verdict`）。

| 错误 | 状态码 | 说明 |
|:-----|:-------|:-----|
| `bundle not found` | 404 | 该配方还没有交付包 |
| 其他错误信息 | 400 | 标识不合法或包内容读取失败 |

## 蓝图与运行

### GET /blueprints

返回已注册蓝图摘要列表；蓝图为空时返回 `[]`。

### GET /blueprints/{name}

返回单个蓝图全文，结构见[蓝图结构](#蓝图结构)。

| 错误 | 状态码 |
|:-----|:-------|
| `blueprint not found` | 404 |
| `invalid blueprint name` | 400 |

### POST /blueprints/{name}/runs

按蓝图触发一次运行，成功返回 201 与运行记录（见[运行记录](#运行记录)）。

```json
{"customer_id": "demo", "input_path": "/data/in", "work_dir": "/data/out"}
```

| 参数 | 必填 | 说明 |
|:-----|:-----|:-----|
| `customer_id` | 是 | 调用方标识，写入运行记录 |
| `input_path` | 是 | 输入路径，须在允许的根目录内 |
| `work_dir` | 否 | 工作目录，须在允许的根目录内 |

| 错误 | 状态码 |
|:-----|:-------|
| `invalid request` | 400 |
| `customer_id and input_path are required` | 400 |
| `input_path is outside allowed root` | 400 |
| `blueprint not found` | 404 |
| `blueprint pipeline is not executable` | 422 |
| `pipeline execution failed` | 500 |

### GET /process/jobs · GET /process/jobs/{id}

返回运行记录列表或单条记录，未知 `id` 返回 404 `job not found`。

## 传输

| 端点 | 请求体 | 说明 |
|:-----|:-------|:-----|
| `POST /transfer/send` | `{"provider": "s3", "local_path": "...", "remote_path": "..."}` | 上传本地文件 |
| `POST /transfer/receive` | `{"provider": "s3", "url": "...", "local_path": "..."}` | 从 URL 取回文件 |

`provider` 必须是 `/providers` 列出的值，否则 400 `unknown provider`。

## 数据结构

### 配方结构

| 字段 | 类型 | 说明 |
|:-----|:-----|:-----|
| `slug` | string | 配方唯一标识 |
| `name` | string | 配方名称 |
| `contract` | string | 遵守的契约标识 |
| `belongsTo` | string | 所属数据域 |
| `status` | string | `wip` / `done` 等进展状态 |
| `summary` | string | 一句话说明取什么、整理成什么 |
| `source` `sourceLabel` | string | 来源地址与来源名称 |
| `acceptance` | array | 验收标准，见下 |
| `input` | array | 取数参数 |
| `output` | array | 交付字段 |

`input` 每项含 `name`、`type`、`doc`、`constraint`；`output` 每项含 `name`、`type`、`doc`、`guarantee`；`acceptance` 每项含 `id`、`standard`、`check`、`evidence`。

### 蓝图结构

| 字段 | 类型 | 说明 |
|:-----|:-----|:-----|
| `name` | string | 蓝图标识 |
| `recipe` | string | 所属配方 `slug` |
| `contract` | string | 遵守的契约 |
| `description` | string | 蓝图做什么 |
| `steps` | array | 步骤序列 |

每个步骤含 `name`、`description`、`expectation`（期望结果）、`from`/`to`（数据落点）、`depends`（依赖的前序步骤）。

### 运行记录

| 字段 | 类型 | 说明 |
|:-----|:-----|:-----|
| `id` | string | 运行标识 |
| `customer_id` | string | 调用方标识 |
| `blueprint` `pipeline` | string | 使用的蓝图与执行流水线 |
| `status` | string | `running` / `success` / `failed` |
| `input` `output` | string | 输入与输出位置 |
| `error` | string | 失败原因 |
| `started_at` `finished_at` | string | 起止时间 |
| `steps` | array | 步骤明细：`name`、`resource`、`input`、`output`、`status` |
