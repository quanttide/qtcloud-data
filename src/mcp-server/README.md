# qtdata 连接器前置 MCP Server

把 provider 的九条 HTTP 路由暴露成 MCP 工具（streamableHttp），补上 provider 自己没有的两件事：**令牌校验**与**客户代表权**。连接器资产（`mcp.json` / `token-schema.json` / SKILL.md）指向的就是这个服务。

## 职责边界

| 层 | 负责 | 不负责 |
|:--|:--|:--|
| 本服务 | 每请求验 PAT（qtcloud-auth `/userinfo`，不缓存）；`run_blueprint` 的 `customer_id` 过授权表；每条调用写审计行 | 业务权限、令牌签发 |
| provider | 执行蓝图、路径越界校验（`PIPELINE_INPUT_DIR` / `PIPELINE_WORK_ROOT`） | 鉴权（九条路由裸奔，靠前置） |
| qtcloud-auth | 签发/撤销 PAT，`/userinfo` 给三码结论 | 客户实体（auth 里没有） |

口径出处：连接器包 README「认证」「账号标识与客户号」两节。

## 九个工具

与 SKILL.md「工具总览」一一对应，不新增语义：

| 工具 | 转发到 |
|:--|:--|
| `list_providers` | `GET /providers` |
| `list_blueprints` | `GET /blueprints` |
| `get_blueprint` | `GET /blueprints/{name}` |
| `run_blueprint` | `POST /blueprints/{name}/runs`（先过授权表） |
| `send_file` | `POST /transfer/send` |
| `receive_file` | `POST /transfer/receive` |
| `list_jobs` | `GET /process/jobs` |
| `get_job` | `GET /process/jobs/{id}` |
| `get_version` | `GET /version` |

错误口径按状态码透传（SKILL 硬规则）：401 三码由握手层回；403 = 令牌有效但无权代表该客户；provider 的 400/404/422/500 原样进工具错误文本。

## 配置

| 环境变量 | 默认 | 说明 |
|:--|:--|:--|
| `LISTEN_ADDR` | `:8080` | 监听地址 |
| `QTDATA_PROVIDER_BASE_URL` | `http://localhost:8080` | provider 基址 |
| `QTDATA_AUTH_BASE_URL` | `https://api.quanttide.com/qtcloud-auth` | 身份云（`pkg/identity` 用它调 `/userinfo`） |
| `QTDATA_CUSTOMER_GRANTS_FILE` | 空 | 客户代表授权表 JSON：`{"<sub>": ["customer-1"]}` |

**授权表 fail-closed**：没配、文件缺失、sub 未登记，`run_blueprint` 一律 403。这张表是 qtdata 侧的业务资产，auth 不代管。

## 运行与测试

```bash
go run ./cmd/server                 # 本地起（需配授权表才可跑 run_blueprint）
go test ./...                       # 单测 + 全链路（握手/鉴权/授权/转发/审计）
```

## 部署清单（未做）

1. FC 函数（或等价 HTTPS 主机）跑本服务，注入上表环境变量 + `QTDATA_CUSTOMER_GRANTS_FILE` 挂载授权表；
2. API 网关加路由 `POST|GET /qtdata/mcp` → 本服务（网关路径前缀剥除后本地是 `/mcp`）；
3. 回填连接器包 `mcp.json` 的 `url`（远程 MCP 必须 HTTPS），再走提审（见连接器包 README「提交前待补」）。
