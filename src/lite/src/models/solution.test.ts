import { describe, expect, it } from 'vitest'
import {
  belongsTo,
  directions,
  getSolution,
  shelfReadiness,
  solutions,
  solutionsOf,
  toShelfRecipe,
} from './solution'

describe('方案模型', () => {
  it('四个方案，slug 唯一', () => {
    expect(solutions).toHaveLength(4)
    expect(new Set(solutions.map((s) => s.slug)).size).toBe(4)
  })

  it('方向顺序：营销管理在前、数据工程在后', () => {
    expect(directions.map((d) => d.key)).toEqual(['market-management', 'data-engineering'])
    expect(solutionsOf('market-management')).toHaveLength(1)
    expect(solutionsOf('data-engineering')).toHaveLength(3)
  })

  it('按 slug 取方案', () => {
    expect(getSolution('data-requirement-clarification')?.name).toBe('数据需求澄清（DRD）')
    expect(getSolution('nope')).toBeUndefined()
  })

  it('归属串与货架口径一致', () => {
    expect(belongsTo('market-management')).toBe('market-management 营销管理')
    expect(belongsTo('data-engineering')).toBe('data-engineering 数据工程')
  })

  it('配方形状只带货架字段，事实源入口不上架', () => {
    const recipe = toShelfRecipe(solutions[0])
    expect(Object.keys(recipe).sort()).toEqual(
      ['belongsTo', 'name', 'slug', 'status', 'steps', 'summary'].sort(),
    )
    expect(recipe.slug).toBe('market-management')
  })

  it('在研方案上架缺一条：状态未确认', () => {
    const { missing } = shelfReadiness(solutions[0])
    expect(missing).toEqual(['状态未确认：库存标在研，货架只摆已确认'])
  })

  it('状态转 live 后无缺口', () => {
    const live = { ...solutions[0], status: 'live' as const }
    expect(shelfReadiness(live).missing).toEqual([])
  })

  it('缺摘要与步骤各自记一条', () => {
    const bare = { ...solutions[0], status: 'live' as const, summary: '', steps: [] }
    expect(shelfReadiness(bare).missing).toEqual([
      '缺摘要：货架列表只凭摘要判断要不要点进去',
      '缺步骤：客户取用靠步骤照做',
    ])
  })
})
