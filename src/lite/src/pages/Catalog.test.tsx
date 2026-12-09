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

describe('方案详情页', () => {
  it('三段分开：交付结构、数据流、作业步骤', () => {
    const { container } = renderDetail('market-management')

    const headings = screen.getAllByRole('heading', { level: 2 })
    expect(headings.map((h) => h.textContent)).toEqual(['交付结构', '数据流', '作业步骤'])
    expect(container.querySelector('.liteSteps')?.querySelectorAll('li')).toHaveLength(6)
  })

  it('契约与蓝图各自链到自己的页', () => {
    renderDetail('market-management')

    expect(screen.getByRole('link', { name: /^mckinsey-marketing-case/ })).toHaveAttribute(
      'href',
      '/contracts/mckinsey-marketing-case',
    )
    expect(screen.getByRole('link', { name: /^mckinsey-case-collection/ })).toHaveAttribute(
      'href',
      '/blueprints/mckinsey-case-collection',
    )
  })

  it('没契约没蓝图的方案如实说缺，不补白', () => {
    const { container } = renderDetail('data-requirement-clarification')

    expect(screen.getByText(/还没有契约/)).toBeInTheDocument()
    expect(screen.getByText(/还没有蓝图/)).toBeInTheDocument()
    expect(container.querySelectorAll('.liteEmpty')).toHaveLength(2)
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
