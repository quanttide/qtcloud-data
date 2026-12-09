# 设计偏差反思：验证逻辑把具体配方写进了元工具

日期：2026-12-09
范围：`src/provider/internal/recipeverify/`、`src/lite/src/models/`

## 偏差

量潮数据云是元工具：它该提供机制——读契约、跑取数、判标准、打包、登记、对外接口与界面壳——而不该持有任何一条具体配方的实现。现在反了，具体配方以 Go 类型和 TS 常量表的形式长在工具里。

## 现状（对照代码）

**provider 里按配方硬编码**

| 位置 | 内容 |
|---|---|
| `internal/recipeverify/harvest.go:190` | `mckinseyCollector` 采麦肯锡列表页 |
| `internal/recipeverify/nbs.go:108` | `nbsCollector` 采国家统计局接口 |
| `internal/recipeverify/eastmoney.go:111` | `eastmoneyCollector` 采东方财富转载库 |
| `internal/recipeverify/harvest.go:235` | `collectors` 表把配方 slug 映射到上面三个 |
| `internal/recipeverify/judge.go:123` | `judgeSets` 表把配方 slug 映射到判定集 |
| `internal/recipeverify/nbs.go:137` | `nbsJudges` 五条判定 |
| `internal/recipeverify/eastmoney.go:138` | `eastmoneyJudges` 五条判定，与 `nbsJudges` 近乎逐行重复 |

**lite 里把配方当数据代码**

`src/lite/src/models/{recipe,contract,blueprint}.ts` 存了 8 条配方、对应契约与蓝图，全是字面量。加一条配方要改代码、重新构建、重新部署。

## 后果

1. **加一条配方要改三个仓**：档案仓放资料、qtdata 放契约、数据云改代码发版。最后这一条与「元工具」不相容。
2. **同一事实两份实现**：档案目录里已经有取数脚本（`fetch_cpi.py`），provider 里又有一份等价 Go 实现，靠人肉对齐口径。2026-12-09 写 `eastmoneyCollector` 时，正是把档案里已存在的东西又写了一遍。
3. **判定重复**：`nbsJudges` 与 `eastmoneyJudges` 五条里四条逐行相同，差异只有来源串和证据文案。多一条配方就多一份复制。
4. **工具随配方膨胀**：每接一个新数据源，元工具的体积与发版频率跟着涨，这与「元」相反。

## 边界（正确形态）

| 谁 | 持有什么 |
|---|---|
| 元工具（qtcloud-data） | 契约读取、取数入口的执行、通用判定原子、打包、catalog、接口、界面壳 |
| 档案（profile 的 `<slug>/`） | 配方说明、取数脚本、判定参数、数据定稿 |
| 货架（qtdata） | 配方条目与验收标准原文 |

关键区分：**「怎么判」的算法是通用能力，归工具；「判什么、判到几分」是配方的事，归档案。** 窗口是 12 个月还是 6 个月、来源串认哪个、缺口算不算不通过——这些是参数，不是代码。

## 改法

分三步，每步都可独立验证：

1. **判定去配方化**：按验收标准 id 分派通用实现（`reachable` / `series-window` / `values-numeric` / `fields` / `provenance` / `coverage` / `url-intact` / `no-body`），配方差异走参数。删掉 `nbsJudges`、`eastmoneyJudges` 这类配方专属判定集。
2. **取数入口脚本化**：工具不再内置采集器，改为执行档案目录里声明的入口（子进程，约定输出 JSON），把结果读成统一的序列点与记录。删掉 `mckinseyCollector` / `nbsCollector` / `eastmoneyCollector`。
3. **lite 去掉内容**：8 条配方与契约蓝图改为读接口，不再以字面量存在代码里。

## 验收

加一条新配方只改档案仓与货架，qtcloud-data 零改动、零发版。做不到就说明还没元。

## 不做的事

- 不引入插件框架、不定义新概念词。入口就是一个脚本 + 约定输出，判定就是原子 + 参数。
- 不为了抽象而抽象：只有通用性被第二条配方验证过的能力才进工具。`nbsJudges` 与 `eastmoneyJudges` 逐行相同，这就是证据；单个配方独有的判定（如麦肯锡的 `url-intact` 需要正文比对）在没有第二个案例前不急着通用化。
