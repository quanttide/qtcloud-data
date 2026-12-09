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
 * 2. 没配 → 读同域静态快照 `data/recipes.json`，由 provider 的导出命令在构建时生成。
 * 前者要后端在线，后者让静态站独立可用；数据都来自档案目录，不是手写常量。
 */
const RAW_BASE = (import.meta.env.VITE_PROVIDER_URL ?? '').trim()
const BASE_URL = RAW_BASE.replace(/\/$/, '')
const SNAPSHOT = `${import.meta.env.BASE_URL}data/recipes.json`

export async function fetchRecipes(signal?: AbortSignal): Promise<RecipeRecord[]> {
  const url = BASE_URL === '' ? SNAPSHOT : `${BASE_URL}/recipes`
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
  const rows = (await response.json()) as RecipeRecord[]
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
