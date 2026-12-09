/**
 * 配方数据源：读数据云 provider 的 `/recipes`。
 *
 * 本端不内置任何一条配方——清单、契约字段、蓝图步骤都由数据云从档案目录读出，
 * 这里只负责取与缓存。读不到就显示空态并说明原因，不拿旧常量兜底。
 */

export type FieldType =
  | 'string'
  | 'number'
  | 'integer'
  | 'boolean'
  | 'date'
  | 'datetime'
  | 'enum'

export interface ContractField {
  name: string
  type: FieldType
  doc?: string
  constraint?: string
  guarantee?: string
  values?: string[]
}

export interface AcceptanceCriterion {
  id: string
  standard: string
  check?: string
  evidence?: string
}

export type RecipeStatus = 'wip' | 'live'

/** 配方本身：定位、摘要、契约字段与验收标准，全部来自档案里的 contract.json */
export interface Recipe {
  slug: string
  name: string
  /** 所属类别，形如 `macro-data 宏观数据` */
  belongsTo: string
  status: RecipeStatus
  summary: string
  /** 契约名，蓝图按它引用 */
  contract?: string
  source?: string
  sourceLabel?: string
  acceptance: AcceptanceCriterion[]
  input: ContractField[]
  output: ContractField[]
}

export interface BlueprintStep {
  name: string
  description?: string
  expectation?: string
  from?: string
  to?: string
  depends?: string[]
}

export interface Blueprint {
  name: string
  recipe: string
  contract: string
  description?: string
  steps: BlueprintStep[]
}

/** 一条配方全貌：契约 + 蓝图 + 已有交付包数 */
export interface RecipeRecord {
  recipe: Recipe
  blueprint?: Blueprint
  bundles: number
}

/**
 * 数据来源两种，都是同一批数据：
 * 1. 配了 provider 基址（VITE_PROVIDER_URL）→ 直接读接口；
 * 2. 没配 → 用构建时打进来的快照 `src/data/recipes.json`，由 provider 的导出命令生成。
 * 前者要后端在线，后者让静态站独立可用；两种都来自档案目录，不是手写常量。
 */
import snapshot from '../data/recipes.json'

/** 每次调用都读一次：测试可以换掉环境变量，不必重新加载模块 */
function baseUrl(): string {
  return (import.meta.env.VITE_PROVIDER_URL ?? '').trim().replace(/\/$/, '')
}

export async function fetchRecipes(signal?: AbortSignal): Promise<RecipeRecord[]> {
  const base = baseUrl()
  // 没配后端就用构建时的快照，连请求都省了
  if (base === '') {
    return normalize(snapshot as unknown as RecipeRecord[])
  }
  const url = `${base}/recipes`
  let response: Response
  try {
    response = await fetch(url, { signal })
  } catch (error) {
    if (signal?.aborted) throw error
    // 浏览器只给一句 Failed to fetch；这里补上是连不上哪个地址，省得猜
    throw new Error(`连不上数据云（${url}）`)
  }
  if (!response.ok) {
    throw new Error(`读取配方清单失败：${response.status}（${url}）`)
  }
  return normalize((await response.json()) as RecipeRecord[])
}

/** 补齐缺省字段：接口与快照两个来源形状一致，缺的都是空数组 */
function normalize(rows: RecipeRecord[]): RecipeRecord[] {
  return rows.map((row) => ({
    ...row,
    recipe: {
      ...row.recipe,
      acceptance: row.recipe.acceptance ?? [],
      input: row.recipe.input ?? [],
      output: row.recipe.output ?? [],
    },
  }))
}
