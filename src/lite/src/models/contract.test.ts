import { describe, expect, it } from 'vitest'
import { contractIssues, contracts, contractsOf, getContract, toContractPayload } from './contract'

describe('契约模型', () => {
  it('麦肯锡一份契约，挂在市场管理方案上', () => {
    expect(contractsOf('mckinsey-marketing-cases')).toHaveLength(1)
    expect(getContract('mckinsey-marketing-case')?.recipe).toBe('mckinsey-marketing-cases')
    expect(contractsOf('data-requirement-clarification')).toHaveLength(0)
  })

  it('契约自身无缺口', () => {
    for (const contract of contracts) {
      expect(contractIssues(contract)).toEqual([])
    }
  })

  it('载荷转成以字段名为键的 map，与 handbook 同形', () => {
    const payload = toContractPayload(contracts[0])
    expect(Object.keys(payload.input)).toEqual(['site', 'keyword'])
    expect(Object.keys(payload.output)).toEqual([
      'title',
      'url',
      'published_at',
      'theme',
      'body_copied',
    ])
    expect(payload.output.theme.values).toContain('营销')
    expect(payload.output.body_copied.guarantee).toBe('恒为 false：只存元数据')
  })

  it('输出侧带承诺，输入侧带约束', () => {
    const contract = contracts[0]
    expect(contract.input.every((field) => field.constraint)).toBe(true)
    expect(contract.output.every((field) => field.guarantee)).toBe(true)
  })

  it('空输入与 enum 缺取值都记缺口', () => {
    const broken = {
      name: 'broken',
      recipe: 'mckinsey-marketing-cases',
      input: [],
      output: [{ name: 'theme', type: 'enum' as const, doc: '主题' }],
    }
    expect(contractIssues(broken)).toEqual([
      'input 为空：契约两头都得有字段',
      'output.theme 是 enum 却没给取值',
    ])
  })
})
