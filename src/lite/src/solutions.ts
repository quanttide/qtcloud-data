/**
 * 数据解决方案清单：quanttide-data 领域积累的在研方案。
 *
 * 方向 → 方案 → 步骤，与咨询档案同一结构。
 * 方法本体在 data handbook（docs/handbook），这里只存定位、步骤与事实源入口。
 */

export type Direction = 'market-management' | 'data-engineering'

export interface Solution {
  name: string
  direction: Direction
  status: 'wip' | 'draft'
  summary: string
  steps: string[]
  source?: string
  sourceLabel?: string
}

export interface DirectionGroup {
  key: Direction
  label: string
  note: string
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

export const solutions: Solution[] = [
  {
    name: '获取麦肯锡官网的营销案例',
    direction: 'market-management',
    status: 'draft',
    summary: '从麦肯锡官网采集营销案例，沉淀为营销管理的外部对标素材。',
    steps: ['待分解——方案已登记，采集范围与结构化口径随实施补充。'],
  },
  {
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
