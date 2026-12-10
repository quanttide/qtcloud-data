# 用户指南

量潮数据云把数据采集写成配方。一条配方声明从哪取数、取什么、怎么算通过，验收随交付留证。本指南讲配方的读法与取数入口，配方的完整规格见 [配方](recipe.md)。

## 入口

| 入口 | 地址 | 用途 |
|:-----|:-----|:-----|
| 清单站 | <https://lite.data.cloud.quanttide.com> | 浏览配方与状态 |
| 配方清单接口 | <https://api.quanttide.com/qtdata/recipes> | 程序读取全量配方 |
| 交付包接口 | <https://api.quanttide.com/qtdata/recipe-bundles> | 取打包后的交付物 |
| 接口参考 | <https://docs.data.cloud.quanttide.com/api-references/provider/> | 端点与字段说明 |

## 读一条配方

1. **看身份**：`slug` 是唯一标识，`contract` 指它遵守的契约，`status` 说明进展。
2. **读输入输出**：输入列取数参数与约束，输出列交付字段与保证，口径以这里为准。
3. **对验收**：五条验收标准逐条判定，判定方法与留证要求写在配方里。
4. **取交付**：交付包按配方标识取，验收留证与数据成对。

## 当前配方

- [CPI 月度指数采集](recipe.md)：从东方财富数据中心转载的库取居民消费价格指数（月度、全国同比）。本文各节以它的具体值为例。
