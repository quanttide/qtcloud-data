// 外壳：顶栏 + 页签路由 + 底栏，页面不各自画外壳。
import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom'
import AppBar from './components/AppBar'
import TabBar from './components/TabBar'
import BlueprintDetail from './pages/BlueprintDetail'
import Catalog from './pages/Catalog'
import ContractDetail from './pages/ContractDetail'
import Shelf from './pages/Shelf'
import SolutionDetail from './pages/SolutionDetail'
import { ROUTE_PATHS } from './routes'
import './App.css'

function App() {
  return (
    <BrowserRouter>
      <div className="liteApp">
        <AppBar />
        <main className="liteMain">
          <Routes>
            <Route path={ROUTE_PATHS.catalog} element={<Catalog />} />
            <Route path={ROUTE_PATHS.solutionDetail} element={<SolutionDetail />} />
            <Route path={ROUTE_PATHS.contractDetail} element={<ContractDetail />} />
            <Route path={ROUTE_PATHS.blueprintDetail} element={<BlueprintDetail />} />
            <Route path={ROUTE_PATHS.shelf} element={<Shelf />} />
            <Route path="*" element={<Navigate to={ROUTE_PATHS.catalog} replace />} />
          </Routes>
        </main>
        <TabBar />
      </div>
    </BrowserRouter>
  )
}

export default App
