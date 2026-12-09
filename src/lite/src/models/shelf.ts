/**
 * 上架模型：库存交给货架的那份载荷，以及挡不挡得住上架。
 *
 * 一条 Recipe 拆成两样交：配方本身（含摘要）、交付结构（Contract）。
 * 货架要的步骤文本由蓝图按执行次序导出——作业步骤已并进蓝图，配方自己不带步骤。
 * 蓝图本身不进载荷：它是内部实现面，只在导出步骤时被读一次。
 */
import { blueprintIssues, blueprintsOf, executionOrder } from './blueprint'
import { contractIssues, contracts, contractsOf, toContractPayload, type ContractPayload } from './contract'
import { recipes, type Recipe, type RecipeStatus } from './recipe'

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

/** 货架看的步骤：取配方的第一条蓝图，按执行次序把每步拼成一句 */
export function stepsOf(recipe: Recipe): string[] {
  const [blueprint] = blueprintsOf(recipe.slug)
  if (!blueprint) return []
  return executionOrder(blueprint).map((step) =>
    step.description ? `${step.name}：${step.description}` : step.name,
  )
}

export function toRecipePayload(recipe: Recipe): RecipePayload {
  return {
    slug: recipe.slug,
    name: recipe.name,
    belongsTo: recipe.belongsTo,
    summary: recipe.summary,
    status: recipe.status,
    steps: stepsOf(recipe),
    contracts: contractsOf(recipe.slug).map(toContractPayload),
  }
}

export function shelfReadiness(recipe: Recipe): ShelfReadiness {
  const blocking: string[] = []
  const ownContracts = contractsOf(recipe.slug)
  const ownBlueprints = blueprintsOf(recipe.slug)

  if (!recipe.slug) blocking.push('缺 slug：货架按配方 slug 定位')
  if (!recipe.summary) blocking.push('缺摘要：货架列表只凭摘要判断要不要点进去')
  if (recipe.status !== 'live') blocking.push('状态未确认：库存标在研，货架只摆已确认')
  if (ownContracts.length === 0) blocking.push('缺契约：客户靠契约验收交付结构')

  for (const contract of ownContracts) {
    for (const issue of contractIssues(contract)) {
      blocking.push(`契约 ${contract.name}：${issue}`)
    }
  }

  if (ownBlueprints.length === 0) {
    blocking.push('缺蓝图：没有可跑的数据流，货架导不出步骤')
  }
  const contractNames = contracts.map((contract) => contract.name)
  for (const blueprint of ownBlueprints) {
    for (const issue of blueprintIssues(blueprint, contractNames)) {
      blocking.push(`蓝图 ${blueprint.name}：${issue}`)
    }
  }

  return { recipe, payload: toRecipePayload(recipe), blocking }
}

export function allReadiness(): ShelfReadiness[] {
  return recipes.map(shelfReadiness)
}
