/**
 * Recipe 模型：数据配方——一条可交付配方的定位与归组。
 *
 * 数据只有一份来源：数据云 provider 的 `/recipes`（它从档案目录读）。
 * 本端不存配方常量，也不存类别表——类别是配方自带的 `belongsTo`，清单按它归组。
 *
 * 类别是粗分类，只为方便业务理解功能；`name` 是功能名，`slug` 跟着功能名走。
 */

import type { Recipe } from '../api/recipes'

export type { Recipe, RecipeStatus } from '../api/recipes'

export interface CategoryGroup {
  belongsTo: string
  recipes: Recipe[]
}

/** 按类别归组的清单视图：归哪些组、组的先后全部照数据来 */
export function categoriesOf(recipes: Recipe[]): CategoryGroup[] {
  const groups: CategoryGroup[] = []
  for (const recipe of recipes) {
    const group = groups.find((item) => item.belongsTo === recipe.belongsTo)
    if (group) {
      group.recipes.push(recipe)
    } else {
      groups.push({ belongsTo: recipe.belongsTo, recipes: [recipe] })
    }
  }
  return groups
}

/** 按 slug 取一条配方；没有即 undefined */
export function findRecipe(recipes: Recipe[], slug: string): Recipe | undefined {
  return recipes.find((recipe) => recipe.slug === slug)
}
