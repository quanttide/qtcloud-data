// 外壳底栏：页签即路由，页内路由不上栏。
import { NavLink } from 'react-router-dom'
import { ROUTE_PATHS, TABS } from '../routes'

export default function TabBar() {
  return (
    <nav className="liteTabBar">
      {TABS.map((tab) => (
        <NavLink
          key={tab.path}
          to={tab.path}
          end={tab.path === ROUTE_PATHS.catalog}
          className={({ isActive }) => (isActive ? 'liteTab liteTabActive' : 'liteTab')}
        >
          {tab.label}
        </NavLink>
      ))}
    </nav>
  )
}
