import { describe, expect, it } from 'vitest'
import { getRecipe } from './recipe'
import { allReadiness, shelfReadiness } from './shelf'

describe('上架模型', () => {
  it('六条配方各有载荷', () => {
    expect(allReadiness()).toHaveLength(6)
  })

  it('CPI 转转载源：契约与蓝图齐，来源标注写转载链路', () => {
    const { payload } = shelfReadiness(getRecipe('cpi-monthly-index')!)
    expect(payload.contracts[0].name).toBe('cpi-monthly')
    expect(payload.steps).toHaveLength(4)
    expect(payload.contracts[0].output.source.guarantee).toContain('转载')
  })

  it('麦肯锡：契约齐、蓝图齐，只差状态确认', () => {
    const { blocking, payload } = shelfReadiness(getRecipe('mckinsey-marketing-cases')!)
    expect(blocking).toEqual(['状态未确认：库存标在研，货架只摆已确认'])
    expect(payload.contracts).toHaveLength(1)
    expect(payload.contracts[0].name).toBe('mckinsey-marketing-case')
  })

  it('步骤由蓝图按执行次序导出，不来自配方字段', () => {
    const { payload } = shelfReadiness(getRecipe('mckinsey-marketing-cases')!)
    expect(payload.steps).toHaveLength(4)
    expect(payload.steps[0]).toMatch(/^可达性探测：/)
    expect(payload.steps[3]).toMatch(/^详情补元数据：/)
  })

  it('载荷只有货架字段：方向分组与事实源入口不上架', () => {
    const { payload } = shelfReadiness(getRecipe('data-requirement-clarification')!)
    expect(Object.keys(payload).sort()).toEqual(
      ['belongsTo', 'contracts', 'name', 'slug', 'status', 'steps', 'summary'].sort(),
    )
  })

  it('没契约、没蓝图都挡上架', () => {
    const { blocking, payload } = shelfReadiness(getRecipe('data-requirement-clarification')!)
    expect(blocking).toContain('状态未确认：库存标在研，货架只摆已确认')
    expect(blocking).toContain('缺契约：客户靠契约验收交付结构')
    expect(blocking).toContain('缺蓝图：没有可跑的数据流，货架导不出步骤')
    expect(payload.steps).toEqual([])
  })

  it('状态转 live 且契约齐，即无挡项', () => {
    const live = { ...getRecipe('mckinsey-marketing-cases')!, status: 'live' as const }
    const { blocking } = shelfReadiness(live)
    expect(blocking).toEqual([])
  })
})
