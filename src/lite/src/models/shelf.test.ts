import { describe, expect, it } from 'vitest'
import { allReadiness, shelfReadiness } from './shelf'
import { getSolution } from './solution'

describe('上架模型', () => {
  it('四条方案各有载荷', () => {
    expect(allReadiness()).toHaveLength(4)
  })

  it('麦肯锡：契约齐、蓝图齐，只差状态确认', () => {
    const { blocking, internal, recipe } = shelfReadiness(getSolution('market-management')!)
    expect(blocking).toEqual(['状态未确认：库存标在研，货架只摆已确认'])
    expect(internal).toEqual([])
    expect(recipe.contracts).toHaveLength(1)
    expect(recipe.contracts[0].name).toBe('mckinsey-marketing-case')
  })

  it('载荷只有货架字段：方向分组与事实源入口不上架', () => {
    const { recipe } = shelfReadiness(getSolution('data-requirement-clarification')!)
    expect(Object.keys(recipe).sort()).toEqual(
      ['belongsTo', 'contracts', 'name', 'slug', 'status', 'steps', 'summary'].sort(),
    )
  })

  it('没契约的挡上架，没蓝图的记内部缺口', () => {
    const { blocking, internal } = shelfReadiness(getSolution('data-requirement-clarification')!)
    expect(blocking).toContain('状态未确认：库存标在研，货架只摆已确认')
    expect(blocking).toContain('缺契约：客户靠契约验收交付结构')
    expect(internal).toContain('缺蓝图：没有可跑的数据流，作业步骤只是人的做法')
  })

  it('状态转 live 且契约齐，即无挡项', () => {
    const live = { ...getSolution('market-management')!, status: 'live' as const }
    const { blocking } = shelfReadiness(live)
    expect(blocking).toEqual([])
  })
})
