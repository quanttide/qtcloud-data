import '@testing-library/jest-dom/vitest'
import { cleanup, render, screen } from '@testing-library/react'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { afterEach, describe, expect, it } from 'vitest'
import Catalog from './Catalog'
import SolutionDetail from './SolutionDetail'
import { ROUTE_PATHS } from '../routes'

afterEach(() => cleanup())

function renderDetail(slug: string) {
  return render(
    <MemoryRouter initialEntries={[`/solutions/${slug}`]}>
      <Routes>
        <Route path={ROUTE_PATHS.solutionDetail} element={<SolutionDetail />} />
      </Routes>
    </MemoryRouter>,
  )
}

function renderCatalog() {
  return render(
    <MemoryRouter initialEntries={[ROUTE_PATHS.catalog]}>
      <Catalog />
    </MemoryRouter>,
  )
}

describe('清单页', () => {
  it('两个方向：营销管理在前、数据工程在后', () => {
    renderCatalog()

    const headings = screen.getAllByRole('heading', { level: 2 })
    expect(headings.map((h) => h.textContent)).toEqual(['营销管理', '数据工程'])
  })

  it('四个方案在架，卡片链接到详情', () => {
    renderCatalog()

    const links = screen.getAllByRole('link', {
      name: /获取麦肯锡|数据需求澄清|数据规格|数据管道实施/,
    })
    expect(links).toHaveLength(4)
    expect(links[0]).toHaveAttribute('href', '/solutions/market-management')
  })
})

describe('详情页', () => {
  it('麦肯锡方案六步，且不带事实源入口', () => {
    renderDetail('market-management')

    expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent('获取麦肯锡官网的营销案例')
    expect(screen.getAllByRole('listitem')).toHaveLength(6)
    expect(screen.getByText(/可达性探测/)).toBeInTheDocument()
    expect(screen.queryByRole('link', { name: /data handbook/ })).toBeNull()
  })

  it('data handbook 三条方案带事实源入口', () => {
    for (const slug of [
      'data-requirement-clarification',
      'data-specification-blueprint',
      'data-pipeline-catalog',
    ]) {
      renderDetail(slug)
      const link = screen.getByRole('link', { name: /data handbook/ })
      expect(link.getAttribute('href')).toMatch(
        /quanttide\/quanttide-data\/blob\/main\/docs\/handbook\//,
      )
      cleanup()
    }
  })
})
