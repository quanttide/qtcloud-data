/**
 * 契约模型：一份契约定死一次交付的结构——输入有哪些字段、输出承诺什么。
 *
 * 契约随配方一起从数据云取（`/recipes` 的 `input` / `output`），本端不存常量。
 * 字段形状与 handbook 的 Contract 格式一致：type / doc / constraint / guarantee。
 */

import type { ContractField, Recipe } from '../api/recipes'

export type { ContractField, FieldType } from '../api/recipes'

/** 一条配方的契约视图：名字、输入、输出 */
export interface Contract {
  name: string
  recipe: string
  input: ContractField[]
  output: ContractField[]
}

export function contractOf(recipe: Recipe): Contract {
  return {
    name: recipe.contract ?? recipe.slug,
    recipe: recipe.slug,
    input: recipe.input,
    output: recipe.output,
  }
}

/** 契约的缺口：没有字段、字段没名、输出没写承诺 */
export function contractIssues(contract: Contract): string[] {
  const issues: string[] = []
  if (contract.input.length === 0) issues.push('没有输入字段')
  if (contract.output.length === 0) issues.push('没有输出字段')
  for (const field of [...contract.input, ...contract.output]) {
    if (!field.name) issues.push('有字段缺名字')
    if (!field.type) issues.push(`${field.name} 缺类型`)
  }
  for (const field of contract.output) {
    if (!field.guarantee) issues.push(`${field.name} 没写承诺`)
  }
  return issues
}

/** 交给货架的契约载荷：input/output 转成以字段名为键的 map，与 handbook 的 YAML 同形 */
export interface ContractPayload {
  name: string
  input: Record<string, Omit<ContractField, 'name'>>
  output: Record<string, Omit<ContractField, 'name'>>
}

export function toContractPayload(contract: Contract): ContractPayload {
  return {
    name: contract.name,
    input: toMap(contract.input),
    output: toMap(contract.output),
  }
}

function toMap(fields: ContractField[]): Record<string, Omit<ContractField, 'name'>> {
  const map: Record<string, Omit<ContractField, 'name'>> = {}
  for (const { name, ...rest } of fields) {
    map[name] = rest
  }
  return map
}
