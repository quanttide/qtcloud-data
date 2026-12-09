/**
 * Recipe 模型：数据配方——quanttide-data 领域积累的一条可交付配方，库存侧的原料。
 *
 * Recipe 是 DataOps 的术语：一份配方定死「交付什么结构」（契约）与「怎么跑出来」（蓝图），
 * 这里只存配方自身——定位、摘要、作业步骤与事实源入口；契约与蓝图各自成模型。
 *
 * 类别（category）是数据，不是代码里的枚举：配方自带 `belongsTo`，清单按它归组，
 * 代码里不存类别表、不存类别的中文名与说明——那两样各有正本，本端不复制。
 *
 * 类别是粗分类，只为方便业务理解功能（营销类、数据工程类）；`name` 是这条配方的功能名，
 * `slug` 跟着功能名走，不跟类别走——多条配方可以同属一类。
 */

/** 与货架同口径：`wip` 在研，`live` 已确认可上架 */
export type RecipeStatus = 'wip' | 'live'

export interface Recipe {
  /** 货架 `/recipes/:slug` 的定位；一条配方在货架只有一条 */
  slug: string
  name: string
  /** 所属类别，与货架同名字段，形如 `market-management 营销管理` */
  belongsTo: string
  status: RecipeStatus
  summary: string
  steps: string[]
  /** 内部事实源入口：只给库存侧指路，不上架 */
  source?: string
  sourceLabel?: string
}

export interface CategoryGroup {
  belongsTo: string
  recipes: Recipe[]
}

export const recipes: Recipe[] = [
  {
    slug: 'mckinsey-marketing-cases',
    name: '麦肯锡营销案例采集',
    belongsTo: 'market-management 营销管理',
    status: 'wip',
    summary: '从麦肯锡官网采集营销案例，沉淀为营销管理的外部对标素材。',
    steps: [
      '可达性探测：国际站 www.mckinsey.com 本环境不可达（直连与代理均超时），改走中国站 www.mckinsey.com.cn',
      '反爬头：必须带浏览器 User-Agent，默认 UA 被 567 拒绝',
      '定位栏目：/insights 列表页（WordPress 结构）',
      '解析列表：从标题链接提取条目，URL 为 percent-encoded，原样保留',
      '主题筛选：按品牌、营销、消费、增长、客户、体验等关键词过滤（24 条命中 6 条营销案例）',
      '详情补元数据：进详情页取发布日期与主题（日期字段模式待实施补充），结构化为 JSON 元数据，不复制正文',
    ],
  },
  {
    slug: 'data-requirement-clarification',
    name: '数据需求澄清（DRD）',
    belongsTo: 'data-engineering 数据工程',
    status: 'wip',
    summary: '用三个问题把业务诉求翻成需求文档：为什么做、有什么输入、要什么输出。',
    steps: [
      '三问题定框架：业务目标、数据范围与输入要求、输出期望',
      '业务目标与数据范围必须写实：解决什么问题、来源类型规模与敏感度',
      '补输入要求与输出期望：客户给什么、我们交什么',
      '写约束假设与验收标准：完成判据先立',
      '落位 .quanttide/data/requirement/，纯业务 Markdown，不带技术细节',
    ],
    source:
      'https://github.com/quanttide/quanttide-data/blob/main/docs/handbook/requirement/index.md',
    sourceLabel: 'data handbook',
  },
  {
    slug: 'data-specification-blueprint',
    name: '数据规格：契约与蓝图',
    belongsTo: 'data-engineering 数据工程',
    status: 'wip',
    summary: '先定数据结构再定处理步骤，规格先行，实现照做。',
    steps: [
      'Contract 定结构：input/output 字段、类型、约束与质量承诺',
      'Blueprint 定步骤：有序 steps、depends 依赖、from/to 数据流',
      '验证规则核对：名称唯一、类型合法、步骤非空',
      'Pipeline 按 Blueprint 实现，步骤数量与名称一一对应',
    ],
    source:
      'https://github.com/quanttide/quanttide-data/blob/main/docs/handbook/specification/blueprint.md',
    sourceLabel: 'data handbook',
  },
  {
    slug: 'data-pipeline-catalog',
    name: '数据管道实施与目录注册',
    belongsTo: 'data-engineering 数据工程',
    status: 'wip',
    summary: '管道按规格执行，每个数据卷进目录注册，有哪些数据随时可查。',
    steps: [
      'Pipeline YAML 定义执行步骤与运行时，调度默认 manual',
      'Catalog 注册 Volume：路径、大小、接收时间与状态',
      '状态机推进：合法转移内更新 status',
      '执行与审计：机器可解析的注册表随时核对',
    ],
    source:
      'https://github.com/quanttide/quanttide-data/blob/main/docs/handbook/implementation/pipeline.md',
    sourceLabel: 'data handbook',
  },
]

/** 按类别归组的清单视图：归哪些组、组的先后全部照数据来 */
export function categoriesOf(list: Recipe[] = recipes): CategoryGroup[] {
  const groups: CategoryGroup[] = []
  for (const recipe of list) {
    const group = groups.find((item) => item.belongsTo === recipe.belongsTo)
    if (group) {
      group.recipes.push(recipe)
    } else {
      groups.push({ belongsTo: recipe.belongsTo, recipes: [recipe] })
    }
  }
  return groups
}

/** 按 slug 取一条配方（详情页）；没有即 undefined */
export function getRecipe(slug: string): Recipe | undefined {
  return recipes.find((recipe) => recipe.slug === slug)
}
