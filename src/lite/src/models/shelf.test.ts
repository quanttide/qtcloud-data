import { describe, expect, it } from 'vitest'
import { allReadiness, shelfReadiness, stepsOf } from './shelf'
import { cpiRecord } from '../test/fixture'

describe('上架模型', () => {
  it('载荷带配方、步骤与契约', () => {
    const { payload } = shelfReadiness(cpiRecord())
    expect(payload.slug).toBe('cpi-monthly-index')
    expect(payload.steps).toHaveLength(2)
    expect(payload.contracts[0].name).toBe('cpi-monthly')
  })

  it('在研状态挡上架，另外三样齐', () => {
    const { blocking } = shelfReadiness(cpiRecord())
    expect(blocking).toEqual(['状态未确认：库存标在研，货架只摆已确认'])
  })

  it('已确认且齐备时可上架', () => {
    const record = cpiRecord()
    const ready = shelfReadiness({ ...record, recipe: { ...record.recipe, status: 'live' } })
    expect(ready.blocking).toEqual([])
  })

  it('缺蓝图挡上架，步骤导不出来', () => {
    const record = cpiRecord({ blueprint: undefined })
    const { blocking } = shelfReadiness(record)
    expect(blocking).toContain('缺蓝图：没有可跑的数据流，货架导不出步骤')
    expect(stepsOf(undefined)).toEqual([])
  })

  it('多条配方逐条给结论', () => {
    expect(allReadiness([cpiRecord(), cpiRecord()])).toHaveLength(2)
  })
})
