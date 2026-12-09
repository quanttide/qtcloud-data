// 路由路径与页签的唯一来源：页签即路由，页内路由不进页签。

export const ROUTE_PATHS = {
  catalog: '/',
  solutionDetail: '/solutions/:slug',
  contractDetail: '/contracts/:name',
  blueprintDetail: '/blueprints/:name',
  shelf: '/shelf',
} as const

/** 页签：名字即库存侧要干的两件事——看清单、看能上架什么。最多四个。 */
export interface Tab {
  label: string
  path: string
}

export const TABS: Tab[] = [
  { label: '清单', path: ROUTE_PATHS.catalog },
  { label: '上架', path: ROUTE_PATHS.shelf },
]
