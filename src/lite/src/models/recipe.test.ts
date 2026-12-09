import { describe, expect, it } from 'vitest'
import { categoriesOf, getRecipe, recipes } from './recipe'

describe('Recipe 模型', () => {
  it('六条配方，slug 唯一', () => {
    expect(recipes).toHaveLength(6)
    expect(new Set(recipes.map((recipe) => recipe.slug)).size).toBe(6)
  })

  it('类别是配方自带的数据，代码里不存类别表', () => {
    for (const recipe of recipes) {
      expect(recipe.belongsTo).toMatch(/^[a-z-]+ \S+$/)
    }
  })

  it('清单按类别归组，组的先后照数据出现顺序', () => {
    const groups = categoriesOf()
    expect(groups.map((group) => group.belongsTo)).toEqual([
      'market-management 营销管理',
      'data-engineering 数据工程',
      'macro-data 宏观数据',
    ])
    expect(groups.map((group) => group.recipes.length)).toEqual([1, 3, 2])
  })

  it('归组不依赖写死的类别名：换个类别也照归', () => {
    const fixture = [
      { ...recipes[0], slug: 'a', belongsTo: 'asset 资产' },
      { ...recipes[1], slug: 'b', belongsTo: 'asset 资产' },
    ]
    const groups = categoriesOf(fixture)
    expect(groups).toHaveLength(1)
    expect(groups[0].belongsTo).toBe('asset 资产')
    expect(groups[0].recipes.map((recipe) => recipe.slug)).toEqual(['a', 'b'])
  })

  it('按 slug 取配方', () => {
    expect(getRecipe('data-requirement-clarification')?.name).toBe('数据需求澄清（DRD）')
    expect(getRecipe('nope')).toBeUndefined()
  })
})
