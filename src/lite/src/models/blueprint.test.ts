import { describe, expect, it } from 'vitest'
import { blueprintIssues, executionOrder } from './blueprint'
import { contractOf } from './contract'
import { cpiRecord } from '../test/fixture'

function blueprintOf() {
  return cpiRecord().blueprint!
}

describe('蓝图模型', () => {
  it('按 depends 排出执行次序', () => {
    const blueprint = {
      ...blueprintOf(),
      steps: [
        { name: '第二步', depends: ['第一步'] },
        { name: '第一步' },
      ],
    }
    expect(executionOrder(blueprint).map((step) => step.name)).toEqual(['第一步', '第二步'])
  })

  it('成环时只给出排得出的那几步', () => {
    const blueprint = {
      ...blueprintOf(),
      steps: [
        { name: 'A', depends: ['B'] },
        { name: 'B', depends: ['A'] },
        { name: 'C' },
      ],
    }
    expect(executionOrder(blueprint).map((step) => step.name)).toEqual(['C'])
  })

  it('契名对不上、依赖悬空、成环都记缺口', () => {
    const contract = contractOf(cpiRecord().recipe)
    const wrongContract = { ...blueprintOf(), contract: 'other' }
    expect(blueprintIssues(wrongContract, contract)[0]).toContain('不一致')

    const dangling = { ...blueprintOf(), steps: [{ name: 'A', depends: ['不存在'] }] }
    expect(blueprintIssues(dangling, contract)).toContain('A 依赖的 不存在 不在步骤里')

    const cyclic = {
      ...blueprintOf(),
      steps: [
        { name: 'A', depends: ['B'] },
        { name: 'B', depends: ['A'] },
      ],
    }
    expect(blueprintIssues(cyclic, contract)).toContain('步骤依赖成环，排不出执行顺序')
  })
})
