/**
 * Recipe 模型：数据配方——quanttide-data 领域积累的一条可交付配方，库存侧的原料。
 *
 * Recipe 是 DataOps 的术语：一份配方定死「交付什么结构」（契约）与「怎么跑出来」（蓝图），
 * 这里只存配方自身——定位、摘要与事实源入口；交付结构在契约，处理步骤在蓝图。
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
  },
  {
    slug: 'data-requirement-clarification',
    name: '数据需求澄清（DRD）',
    belongsTo: 'data-engineering 数据工程',
    status: 'wip',
    summary: '用三个问题把业务诉求翻成需求文档：为什么做、有什么输入、要什么输出。',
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
    source:
      'https://github.com/quanttide/quanttide-data/blob/main/docs/handbook/specification/blueprint.md',
    sourceLabel: 'data handbook',
  },
  {
    slug: 'nbs-cpi-index',
    name: '国家统计局 CPI 月度指数采集',
    belongsTo: 'macro-data 宏观数据',
    status: 'wip',
    summary: '从国家统计局「国家数据」平台取居民消费价格指数（月度），整理成可入库、可引用出处的时间序列。',
    source: 'https://data.stats.gov.cn/',
    sourceLabel: '国家数据平台',
  },
  {
    slug: 'cpi-monthly-index',
    name: 'CPI 月度指数采集',
    belongsTo: 'macro-data 宏观数据',
    status: 'wip',
    summary:
      '从东方财富数据中心转载的宏观库取居民消费价格指数（月度、全国同比），整理成可入库、可引用出处的时间序列。',
    source: 'https://data.eastmoney.com/cjsj/cpi.html',
    sourceLabel: '东方财富数据中心',
  },
  {
    slug: 'data-pipeline-catalog',
    name: '数据管道实施与目录注册',
    belongsTo: 'data-engineering 数据工程',
    status: 'wip',
    summary: '管道按规格执行，每个数据卷进目录注册，有哪些数据随时可查。',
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
