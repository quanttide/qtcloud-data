/**
 * 方案模型：quanttide-data 领域积累的在研方案，库存侧的原料。
 *
 * 字段是货架配方（qtdata `/recipes/{slug}`）的子集加库存侧附加，
 * 上架即按 `toShelfRecipe` 的形状交给货架，不改字段名、不另立一套。
 * 方法本体在 data handbook（docs/handbook），这里只存定位、步骤与事实源入口。
 */

export type Direction = 'market-management' | 'data-engineering'

/** 与货架同口径：`wip` 在研，`live` 已确认可上架 */
export type SolutionStatus = 'wip' | 'live'

export interface DirectionGroup {
  key: Direction
  label: string
  note: string
}

export interface Solution {
  /** 货架 `/recipes/:slug` 的定位；一条方案在货架只有一条配方 */
  slug: string
  name: string
  direction: Direction
  status: SolutionStatus
  summary: string
  steps: string[]
  /** 内部事实源入口：只给库存侧指路，不上架 */
  source?: string
  sourceLabel?: string
}

/** 货架配方：字段名与 qtdata provider 的 `recipes.json` 一致 */
export interface ShelfRecipe {
  slug: string
  name: string
  belongsTo: string
  summary: string
  status: SolutionStatus
  steps: string[]
}

export const directions: DirectionGroup[] = [
  {
    key: 'market-management',
    label: '营销管理',
    note: '为营销决策供给外部案例与数据。',
  },
  {
    key: 'data-engineering',
    label: '数据工程',
    note: '需求、规格、实施三段的数据方法沉淀。',
  },
]

export function directionLabel(direction: Direction): string {
  return directions.find((group) => group.key === direction)?.label ?? direction
}

/** 货架的归属串，形如 `market-management 营销管理` */
export function belongsTo(direction: Direction): string {
  return `${direction} ${directionLabel(direction)}`
}

export const solutions: Solution[] = [
  {
    // 货架上这条已用方向名当 slug 上架，库存侧沿用以免上架后出两条
    slug: 'market-management',
    name: '获取麦肯锡官网的营销案例',
    direction: 'market-management',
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
    direction: 'data-engineering',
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
    direction: 'data-engineering',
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
    direction: 'data-engineering',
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

/** 按方向分组取方案，分组顺序与 `directions` 一致 */
export function solutionsOf(direction: Direction): Solution[] {
  return solutions.filter((solution) => solution.direction === direction)
}

/** 按 slug 取一条方案（详情页）；没有即 undefined */
export function getSolution(slug: string): Solution | undefined {
  return solutions.find((solution) => solution.slug === slug)
}

/** 交给货架的那条配方：字段与形状即 `recipes.json` 的条目 */
export function toShelfRecipe(solution: Solution): ShelfRecipe {
  return {
    slug: solution.slug,
    name: solution.name,
    belongsTo: belongsTo(solution.direction),
    summary: solution.summary,
    status: solution.status,
    steps: solution.steps,
  }
}

export interface ShelfReadiness {
  solution: Solution
  recipe: ShelfRecipe
  /** 还差什么才摆得上货架；空数组即可上架 */
  missing: string[]
}

/** 上架检查：只认货架要的字段，库存侧的身份（方向、事实源入口）不算缺口 */
export function shelfReadiness(solution: Solution): ShelfReadiness {
  const missing: string[] = []
  if (!solution.slug) {
    missing.push('缺 slug：货架按 /recipes/{slug} 定位')
  }
  if (!solution.summary) {
    missing.push('缺摘要：货架列表只凭摘要判断要不要点进去')
  }
  if (solution.steps.length === 0) {
    missing.push('缺步骤：客户取用靠步骤照做')
  }
  if (solution.status !== 'live') {
    missing.push('状态未确认：库存标在研，货架只摆已确认')
  }
  return { solution, recipe: toShelfRecipe(solution), missing }
}
