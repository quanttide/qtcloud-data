/**
 * 蓝图模型：一个 workflow——数据从哪来、经过哪几步、每步产出什么。
 *
 * 步骤执行语义按 handbook：列表顺序即串行顺序，depends 优先于列表顺序，
 * from/to 是数据流的输入与输出。蓝图 MUST 引用一份已存在的契约。
 *
 * 作业步骤不再是配方自己的字段：人怎么干就写进对应蓝图步骤的 description，
 * 一条配方只有数据流一种步骤，货架要的步骤文本由蓝图按执行次序导出。
 */

export interface BlueprintStep {
  name: string
  /** 这步干什么、不合规的数据怎么处理 */
  description?: string
  /** 完成后的预期产出，描述性验收，不是自动断言 */
  expectation?: string
  /** 输入数据 */
  from?: string
  /** 输出数据 */
  to?: string
  /** 前置步骤名；执行时先于本步完成 */
  depends?: string[]
}

export interface Blueprint {
  name: string
  /** 归属方案 slug */
  recipe: string
  description?: string
  /** 引用的契约名 */
  contract: string
  steps: BlueprintStep[]
}

export const blueprints: Blueprint[] = [
  {
    name: 'mckinsey-case-collection',
    recipe: 'mckinsey-marketing-cases',
    description: '把官网 insights 列表页跑成一条条案例记录：先探可达，再抓列表，筛选后回详情补元数据。',
    contract: 'mckinsey-marketing-case',
    steps: [
      {
        name: '可达性探测',
        description:
          '国际站 www.mckinsey.com 直连与代理均超时，改走中国站 www.mckinsey.com.cn；必须带浏览器 User-Agent，默认 UA 被 567 拒绝。',
        expectation: '拿到一个能返回 200 的站点入口',
        from: 'site',
        to: 'entry_url',
      },
      {
        name: '列表抓取',
        description:
          '定位 /insights 列表页（WordPress 结构），从标题链接提取条目，URL 为 percent-encoded，原样保留。',
        expectation: '列表页上的全部条目，一条不漏',
        from: 'entry_url',
        to: 'raw_items',
      },
      {
        name: '主题筛选',
        description:
          '按品牌、营销、消费、增长、客户、体验等关键词过滤主题，不命中的条目丢弃，24 条命中 6 条。',
        expectation: '命中条目带 theme 字段',
        from: 'raw_items',
        to: 'matched_items',
        depends: ['列表抓取'],
      },
      {
        name: '详情补元数据',
        description:
          '进详情页取发布日期与主题（日期字段模式待实施补充），与列表字段合并成案例记录；结构化为 JSON 元数据，不复制正文。',
        expectation: '每条案例记录字段齐全，取不到的留空',
        from: 'matched_items',
        to: 'case_records',
        depends: ['主题筛选'],
      },
    ],
  },
  {
    name: 'nbs-cpi-fetch',
    recipe: 'nbs-cpi-index',
    contract: 'nbs-cpi-monthly',
    description: '按指标码与时间窗向国家数据平台取数，把返回的分月数据整理成一条条记录。',
    steps: [
      {
        name: '建立会话',
        description:
          '先访问站点首页拿到入口与会话上下文；取数接口对非浏览器来源有 WAF 规则（UrlACL），403 要单独记成被挡。',
        expectation: '拿到可用的站点入口与会话',
        from: 'source_url',
        to: 'session',
      },
      {
        name: '接口取数',
        description:
          '按 dbcode=hgyd（月度）与指标码查 QueryData，取返回的 datanodes 数组；参数错或缺指标码时 datanodes 为空。',
        expectation: '返回 JSON，datanodes 非空',
        from: 'session',
        to: 'raw_payload',
        depends: ['建立会话'],
      },
      {
        name: '解析序列',
        description:
          '逐节点取期别（sj）与数值（strdata），缺测原样保留不补；解析不出期别的节点丢掉。',
        expectation: '每条含期别与数值',
        from: 'raw_payload',
        to: 'points',
        depends: ['接口取数'],
      },
      {
        name: '记录成型',
        description: '补指标名、计量口径与来源标注，按时间升序去重，整理成可入库的记录。',
        expectation: '记录可直接入库，且能标注数据来源',
        from: 'points',
        to: 'cpi_records',
        depends: ['解析序列'],
      },
    ],
  },
  {
    name: 'cpi-monthly-fetch',
    recipe: 'cpi-monthly-index',
    contract: 'cpi-monthly',
    description: '按报表名与时间窗向转载库取数，把返回的分月数据整理成一条条记录，来源写成转载链路。',
    steps: [
      {
        name: '查转载库',
        description:
          '请求数据中心接口，带 reportName=RPT_ECONOMY_CPI，按报告期倒序取最近若干期；接口无鉴权，不需要会话。',
        expectation: '返回 JSON，result.data 非空',
        from: 'source_url',
        to: 'raw_payload',
      },
      {
        name: '取分月数据',
        description: '读 result.data 数组；success 为 false 时 message 会写明报表配置问题，按原话记失败原因。',
        expectation: '拿到 monthly 数组',
        from: 'raw_payload',
        to: 'rows',
        depends: ['查转载库'],
      },
      {
        name: '解析序列',
        description:
          '期别取 REPORT_DATE 前七位（2026-11），数值取 NATIONAL_BASE，原始值保留接口字面量；解析不出的行丢掉。',
        expectation: '每条含期别与数值',
        from: 'rows',
        to: 'points',
        depends: ['取分月数据'],
      },
      {
        name: '记录成型',
        description: '补指标名、口径与来源标注，来源写全「国家统计局（东方财富数据中心转载）」，按时间升序排列。',
        expectation: '记录可直接入库，且转载链路写清',
        from: 'points',
        to: 'cpi_records',
        depends: ['解析序列'],
      },
    ],
  },
]

export function getBlueprint(name: string): Blueprint | undefined {
  return blueprints.find((blueprint) => blueprint.name === name)
}

export function blueprintsOf(recipe: string): Blueprint[] {
  return blueprints.filter((blueprint) => blueprint.recipe === recipe)
}

/** 按 depends 与列表顺序排出执行次序；成环时只给出排得出的那些步。 */
export function executionOrder(blueprint: Blueprint): BlueprintStep[] {
  const pending = [...blueprint.steps]
  const done = new Set<string>()
  const ordered: BlueprintStep[] = []

  while (pending.length > 0) {
    const index = pending.findIndex((step) =>
      (step.depends ?? []).every(
        (dep) => done.has(dep) || !blueprint.steps.some((s) => s.name === dep),
      ),
    )
    if (index === -1) break
    const [step] = pending.splice(index, 1)
    done.add(step.name)
    ordered.push(step)
  }
  return ordered
}

/** 蓝图的缺口：契约不存在、步骤没名、depends 悬空或成环 */
export function blueprintIssues(blueprint: Blueprint, contractNames: string[]): string[] {
  const issues: string[] = []
  if (!contractNames.includes(blueprint.contract)) {
    issues.push(`引用的契约 ${blueprint.contract} 不存在`)
  }
  if (blueprint.steps.length === 0) {
    issues.push('没有步骤：蓝图至少要跑一步')
    return issues
  }

  const names = blueprint.steps.map((step) => step.name)
  for (const step of blueprint.steps) {
    if (!step.name) issues.push('有步骤缺名字')
    for (const dep of step.depends ?? []) {
      if (dep === step.name) issues.push(`${step.name} 依赖自己`)
      else if (!names.includes(dep)) issues.push(`${step.name} 依赖的 ${dep} 不在步骤里`)
    }
  }

  if (executionOrder(blueprint).length !== blueprint.steps.length) {
    issues.push('步骤依赖成环，排不出执行顺序')
  }
  return issues
}
