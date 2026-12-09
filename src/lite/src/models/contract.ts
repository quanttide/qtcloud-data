/**
 * 契约模型：一份契约定死一次交付的结构——输入有哪些字段、输出承诺什么。
 *
 * 与 handbook 的 Contract 格式同一套字段（type / doc / constraint / guarantee），
 * 差异只有两处：`recipe` 是本端加的归属（这份契约服务哪条方案），
 * 字段在内存里用数组保序、交给货架时再转成以字段名为键的 map。
 */

export type FieldType = 'string' | 'number' | 'integer' | 'boolean' | 'date' | 'datetime' | 'enum'

export interface ContractField {
  name: string
  type: FieldType
  /** 业务含义，一句话 */
  doc: string
  /** 输入侧：格式要求、值域、必填/可选 */
  constraint?: string
  /** 输出侧：去重率、空值率、精度 */
  guarantee?: string
  /** type 为 enum 时的合法取值 */
  values?: string[]
}

export interface Contract {
  name: string
  /** 归属方案 slug */
  recipe: string
  description?: string
  input: ContractField[]
  output: ContractField[]
}

export const contracts: Contract[] = [
  {
    name: 'mckinsey-marketing-case',
    recipe: 'mckinsey-marketing-cases',
    description: '一条营销案例的元数据：从官网列表取条目，进详情补主题与发布日期，不复制正文。',
    input: [
      {
        name: 'site',
        type: 'string',
        doc: '采集站点域名',
        constraint: '必填，限定 www.mckinsey.com.cn',
      },
      {
        name: 'keyword',
        type: 'string',
        doc: '主题筛选关键词',
        constraint: '必填，多个词以逗号分隔',
      },
    ],
    output: [
      {
        name: 'title',
        type: 'string',
        doc: '案例标题',
        guarantee: '非空，去重后唯一',
      },
      {
        name: 'url',
        type: 'string',
        doc: '原文链接',
        guarantee: 'percent-encoded 原样保留，不改写',
      },
      {
        name: 'published_at',
        type: 'date',
        doc: '发布日期',
        guarantee: '取详情页发布字段，取不到留空不猜',
      },
      {
        name: 'theme',
        type: 'enum',
        doc: '所属主题',
        values: ['品牌', '营销', '消费', '增长', '客户', '体验'],
        guarantee: '命中关键词才收录',
      },
      {
        name: 'body_copied',
        type: 'boolean',
        doc: '是否复制了正文',
        guarantee: '恒为 false：只存元数据',
      },
    ],
  },
]

export function getContract(name: string): Contract | undefined {
  return contracts.find((contract) => contract.name === name)
}

export function contractsOf(recipe: string): Contract[] {
  return contracts.filter((contract) => contract.recipe === recipe)
}

/** 交给货架的契约载荷：input/output 转成以字段名为键的 map，与 handbook 的 YAML 同形 */
export interface ContractPayload {
  name: string
  description?: string
  input: Record<string, Omit<ContractField, 'name'>>
  output: Record<string, Omit<ContractField, 'name'>>
}

function toMap(fields: ContractField[]): Record<string, Omit<ContractField, 'name'>> {
  const map: Record<string, Omit<ContractField, 'name'>> = {}
  for (const { name, ...rest } of fields) {
    map[name] = rest
  }
  return map
}

export function toContractPayload(contract: Contract): ContractPayload {
  return {
    name: contract.name,
    description: contract.description,
    input: toMap(contract.input),
    output: toMap(contract.output),
  }
}

/** 契约自身的缺口：字段没名、没类型、没含义，或 enum 没给取值 */
export function contractIssues(contract: Contract): string[] {
  const issues: string[] = []
  for (const side of ['input', 'output'] as const) {
    if (contract[side].length === 0) {
      issues.push(`${side} 为空：契约两头都得有字段`)
      continue
    }
    for (const field of contract[side]) {
      if (!field.name) issues.push(`${side} 有字段缺名字`)
      if (!field.doc) issues.push(`${side}.${field.name} 缺含义：字段名不解释自己`)
      if (field.type === 'enum' && (!field.values || field.values.length === 0)) {
        issues.push(`${side}.${field.name} 是 enum 却没给取值`)
      }
    }
  }
  return issues
}
