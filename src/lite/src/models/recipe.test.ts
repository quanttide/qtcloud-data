import { describe, expect, it } from 'vitest'
import { categoriesOf, findRecipe } from './recipe'
import { cpiRecord } from '../test/fixture'

describe('Recipe 模型', () => {
  it('按类别归组：组的先后照数据出现顺序', () => {
    const a = cpiRecord().recipe
    const b = { ...a, slug: 'b', belongsTo: 'data-engineering 数据工程' }
    const c = { ...a, slug: 'c', belongsTo: 'data-engineering 数据工程' }
    const groups = categoriesOf([a, b, c])
    expect(groups.map((group) => group.belongsTo)).toEqual([
      'macro-data 宏观数据',
      'data-engineering 数据工程',
    ])
    expect(groups.map((group) => group.recipes.length)).toEqual([1, 2])
  })

  it('归组不依赖写死的类别名', () => {
    const base = cpiRecord().recipe
    const groups = categoriesOf([
      { ...base, slug: 'a', belongsTo: 'asset 资产' },
      { ...base, slug: 'b', belongsTo: 'asset 资产' },
    ])
    expect(groups).toHaveLength(1)
    expect(groups[0].recipes.map((recipe) => recipe.slug)).toEqual(['a', 'b'])
  })

  it('按 slug 取配方，取不到返回 undefined', () => {
    const recipe = cpiRecord().recipe
    expect(findRecipe([recipe], 'cpi-monthly-index')?.name).toBe('CPI 月度指数采集')
    expect(findRecipe([recipe], 'nope')).toBeUndefined()
  })
})
