/**
 * 蓝图模型：一个 workflow——数据从哪来、经过哪几步、每步产出什么。
 *
 * 蓝图随配方一起从数据云取（`/recipes` 的 `blueprint`），本端不存常量。
 * 步骤执行语义按 handbook：列表顺序即串行顺序，depends 优先于列表顺序，
 * from/to 是数据流的输入与输出。蓝图必须引用一份已存在的契约。
 */

import type { Blueprint, BlueprintStep } from '../api/recipes'
import type { Contract } from './contract'

export type { Blueprint, BlueprintStep } from '../api/recipes'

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

/** 蓝图的缺口：引用的契约对不上、步骤没名、depends 悬空或成环 */
export function blueprintIssues(blueprint: Blueprint, contract: Contract): string[] {
  const issues: string[] = []
  if (blueprint.contract !== contract.name) {
    issues.push(`引用的契约 ${blueprint.contract} 与配方契约 ${contract.name} 不一致`)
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
