import { describe, expect, it } from 'vitest'
import { contractIssues, contractOf, toContractPayload } from './contract'
import { cpiRecord } from '../test/fixture'

describe('契约模型', () => {
  it('契约从配方自带字段取出', () => {
    const contract = contractOf(cpiRecord().recipe)
    expect(contract.name).toBe('cpi-monthly')
    expect(contract.input.map((field) => field.name)).toEqual(['report'])
    expect(contract.output.map((field) => field.name)).toEqual(['period', 'source'])
    expect(contractIssues(contract)).toEqual([])
  })

  it('载荷转成以字段名为键的 map', () => {
    const payload = toContractPayload(contractOf(cpiRecord().recipe))
    expect(payload.name).toBe('cpi-monthly')
    expect(Object.keys(payload.output)).toEqual(['period', 'source'])
    expect(payload.output.source.guarantee).toBe('写转载链路')
  })

  it('缺输出字段或没写承诺都记缺口', () => {
    const record = cpiRecord()
    const contract = contractOf({ ...record.recipe, output: [] })
    expect(contractIssues(contract)).toContain('没有输出字段')

    const noGuarantee = contractOf({
      ...record.recipe,
      output: [{ name: 'period', type: 'string' }],
    })
    expect(contractIssues(noGuarantee)).toContain('period 没写承诺')
  })
})
