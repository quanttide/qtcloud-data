/**
 * 配方清单的加载状态：三个页面共用一份，避免各拉一次。
 *
 * 读不到不兜底：数据云没有这条配方，本端就不该显示它。
 */
import { useEffect, useState } from 'react'
import { fetchRecipes, type RecipeRecord } from '../api/recipes'

export interface RecipesState {
  records: RecipeRecord[]
  loading: boolean
  error: string | null
}

export function useRecipes(): RecipesState {
  const [state, setState] = useState<RecipesState>({
    records: [],
    loading: true,
    error: null,
  })

  useEffect(() => {
    const controller = new AbortController()
    fetchRecipes(controller.signal)
      .then((records) => setState({ records, loading: false, error: null }))
      .catch((error: unknown) => {
        if (controller.signal.aborted) return
        setState({
          records: [],
          loading: false,
          error: error instanceof Error ? error.message : String(error),
        })
      })
    return () => controller.abort()
  }, [])

  return state
}
