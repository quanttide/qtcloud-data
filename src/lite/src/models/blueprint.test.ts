import { describe, expect, it } from 'vitest'
import {
  blueprintIssues,
  blueprints,
  blueprintsOf,
  executionOrder,
  getBlueprint,
  type Blueprint,
} from './blueprint'
import { contracts } from './contract'

const contractNames = contracts.map((contract) => contract.name)

describe('蓝图模型', () => {
  it('麦肯锡一份蓝图，四步', () => {
    expect(blueprintsOf('mckinsey-marketing-cases')).toHaveLength(1)
    const blueprint = getBlueprint('mckinsey-case-collection')
    expect(blueprint?.steps).toHaveLength(4)
    expect(blueprint?.contract).toBe('mckinsey-marketing-case')
  })

  it('现有蓝图无缺口', () => {
    for (const blueprint of blueprints) {
      expect(blueprintIssues(blueprint, contractNames)).toEqual([])
    }
  })

  it('执行顺序按 depends：列表顺序以外也排得对', () => {
    const shuffled: Blueprint = {
      name: 'shuffled',
      recipe: 'mckinsey-marketing-cases',
      contract: 'mckinsey-marketing-case',
      steps: [
        { name: '拼接', from: 'items', to: 'records', depends: ['抓取'] },
        { name: '抓取', from: 'url', to: 'items' },
      ],
    }
    expect(executionOrder(shuffled).map((step) => step.name)).toEqual(['抓取', '拼接'])
  })

  it('数据流首尾相接：上一步的 to 是下一步的 from', () => {
    const blueprint = getBlueprint('mckinsey-case-collection')
    const steps = executionOrder(blueprint!)
    for (let i = 1; i < steps.length; i += 1) {
      expect(steps[i].from).toBe(steps[i - 1].to)
    }
  })

  it('契约不存在、依赖悬空、依赖自己都记缺口', () => {
    const broken: Blueprint = {
      name: 'broken',
      recipe: 'mckinsey-marketing-cases',
      contract: 'ghost-contract',
      steps: [
        { name: '甲', depends: ['乙'] },
        { name: '乙', depends: ['甲'] },
        { name: '丙', depends: ['丙'] },
      ],
    }
    expect(blueprintIssues(broken, contractNames)).toEqual([
      '引用的契约 ghost-contract 不存在',
      '丙 依赖自己',
      '步骤依赖成环，排不出执行顺序',
    ])
  })
})
