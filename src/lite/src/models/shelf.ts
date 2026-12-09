/**
 * 上架模型：库存交给货架的那份载荷，以及挡不挡得住上架。
 *
 * 一条配方拆成两样交：配方本身（含摘要）、交付结构（契约）。
 * 货架要的步骤文本由蓝图按执行次序导出。蓝图本身不进载荷：它是内部实现面。
 */
import type { RecipeRecord } from '../api/recipes'
import { blueprintIssues, executionOrder, type Blueprint } from './blueprint'
import { contractIssues, contractOf, toContractPayload, type ContractPayload } from './contract'
import type { Recipe, RecipeStatus } from './recipe'

/** 货架配方：字段名与货架 provider 的配方条目一致，多一个 contracts */
export interface RecipePayload {
  slug: string
  name: string
  belongsTo: string
  summary: string
  status: RecipeStatus
  steps: string[]
  contracts: ContractPayload[]
}

export interface ShelfReadiness {
  recipe: Recipe
  /** 交给货架的那条载荷 */
  payload: RecipePayload
  /** 挡上架：货架要的字段不齐 */
  blocking: string[]
}

/** 货架看的步骤：按执行次序把蓝图每步拼成一句 */
export function stepsOf(blueprint?: Blueprint): string[] {
  if (!blueprint) return []
  return executionOrder(blueprint).map((step) =>
    step.description ? `${step.name}：${step.description}` : step.name,
  )
}

export function toRecipePayload(record: RecipeRecord): RecipePayload {
  const { recipe } = record
  return {
    slug: recipe.slug,
    name: recipe.name,
    belongsTo: recipe.belongsTo,
    summary: recipe.summary,
    status: recipe.status,
    steps: stepsOf(record.blueprint),
    contracts: [toContractPayload(contractOf(recipe))],
  }
}

export function shelfReadiness(record: RecipeRecord): ShelfReadiness {
  const { recipe } = record
  const blocking: string[] = []
  const contract = contractOf(recipe)

  if (!recipe.slug) blocking.push('缺 slug：货架按配方 slug 定位')
  if (!recipe.summary) blocking.push('缺摘要：货架列表只凭摘要判断要不要点进去')
  if (recipe.status !== 'live') blocking.push('状态未确认：库存标在研，货架只摆已确认')

  for (const issue of contractIssues(contract)) {
    blocking.push(`契约 ${contract.name}：${issue}`)
  }

  if (!record.blueprint) {
    blocking.push('缺蓝图：没有可跑的数据流，货架导不出步骤')
  } else {
    for (const issue of blueprintIssues(record.blueprint, contract)) {
      blocking.push(`蓝图 ${record.blueprint.name}：${issue}`)
    }
  }

  return { recipe, payload: toRecipePayload(record), blocking }
}

export function allReadiness(records: RecipeRecord[]): ShelfReadiness[] {
  return records.map(shelfReadiness)
}
