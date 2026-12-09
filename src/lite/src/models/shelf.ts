/**
 * 上架模型：库存交给货架的那份载荷，以及挡不挡得住上架。
 *
 * 一件库存要拆成三样东西才交得出去：方案本身（Recipe）、交付结构（Contract）、
 * 跑法（Blueprint）。货架只摆前两样——蓝图是内部实现面，不上架。
 * 缺口分两类：挡上架的（货架要的字段不齐）、内部要修的（不挡上架但过程不成立）。
 */
import { blueprintIssues, blueprintsOf } from './blueprint'
import { contractIssues, contracts, contractsOf, toContractPayload, type ContractPayload } from './contract'
import { belongsTo, solutions, type Solution, type SolutionStatus } from './solution'

/** 货架配方：字段名与货架 provider 的配方条目一致，多一个 contracts */
export interface RecipePayload {
  slug: string
  name: string
  belongsTo: string
  summary: string
  status: SolutionStatus
  steps: string[]
  contracts: ContractPayload[]
}

export interface ShelfReadiness {
  solution: Solution
  recipe: RecipePayload
  /** 挡上架：货架要的字段不齐 */
  blocking: string[]
  /** 不挡上架，但库存侧过程不成立 */
  internal: string[]
}

export function toRecipePayload(solution: Solution): RecipePayload {
  return {
    slug: solution.slug,
    name: solution.name,
    belongsTo: belongsTo(solution.direction),
    summary: solution.summary,
    status: solution.status,
    steps: solution.steps,
    contracts: contractsOf(solution.slug).map(toContractPayload),
  }
}

export function shelfReadiness(solution: Solution): ShelfReadiness {
  const blocking: string[] = []
  const internal: string[] = []
  const ownContracts = contractsOf(solution.slug)
  const ownBlueprints = blueprintsOf(solution.slug)

  if (!solution.slug) blocking.push('缺 slug：货架按配方 slug 定位')
  if (!solution.summary) blocking.push('缺摘要：货架列表只凭摘要判断要不要点进去')
  if (solution.steps.length === 0) blocking.push('缺步骤：客户取用靠步骤照做')
  if (solution.status !== 'live') blocking.push('状态未确认：库存标在研，货架只摆已确认')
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

  return { solution, recipe: toRecipePayload(solution), blocking, internal }
}

export function allReadiness(): ShelfReadiness[] {
  return solutions.map(shelfReadiness)
}
