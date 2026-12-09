/**
 * 上架模型：库存交给货架的那份载荷，以及挡不挡得住上架。
 *
 * 一条 Recipe 拆成三样才交得出去：配方本身、交付结构（Contract）、跑法（Blueprint）。
 * 货架只摆前两样——蓝图是内部实现面，不上架。
 * 缺口分两类：挡上架的（货架要的字段不齐）、内部要修的（不挡上架但过程不成立）。
 */
import { blueprintIssues, blueprintsOf } from './blueprint'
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
  /** 不挡上架，但库存侧过程不成立 */
  internal: string[]
}

export function toRecipePayload(recipe: Recipe): RecipePayload {
  return {
    slug: recipe.slug,
    name: recipe.name,
    belongsTo: recipe.belongsTo,
    summary: recipe.summary,
    status: recipe.status,
    steps: recipe.steps,
    contracts: contractsOf(recipe.slug).map(toContractPayload),
  }
}

export function shelfReadiness(recipe: Recipe): ShelfReadiness {
  const blocking: string[] = []
  const internal: string[] = []
  const ownContracts = contractsOf(recipe.slug)
  const ownBlueprints = blueprintsOf(recipe.slug)

  if (!recipe.slug) blocking.push('缺 slug：货架按配方 slug 定位')
  if (!recipe.summary) blocking.push('缺摘要：货架列表只凭摘要判断要不要点进去')
  if (recipe.steps.length === 0) blocking.push('缺步骤：客户取用靠步骤照做')
  if (recipe.status !== 'live') blocking.push('状态未确认：库存标在研，货架只摆已确认')
  if (ownContracts.length === 0) blocking.push('缺契约：客户靠契约验收交付结构')

  for (const contract of ownContracts) {
    for (const issue of contractIssues(contract)) {
      blocking.push(`契约 ${contract.name}：${issue}`)
    }
  }

  if (ownBlueprints.length === 0) {
    internal.push('缺蓝图：没有可跑的数据流，作业步骤只是人的做法')
  }
  const contractNames = contracts.map((contract) => contract.name)
  for (const blueprint of ownBlueprints) {
    for (const issue of blueprintIssues(blueprint, contractNames)) {
      internal.push(`蓝图 ${blueprint.name}：${issue}`)
    }
  }

  return { recipe, payload: toRecipePayload(recipe), blocking, internal }
}

export function allReadiness(): ShelfReadiness[] {
  return recipes.map(shelfReadiness)
}
