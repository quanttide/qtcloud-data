import '@testing-library/jest-dom/vitest'
import { cleanup, render, screen } from '@testing-library/react'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { afterEach, describe, expect, it } from 'vitest'
import Catalog from './Catalog'
import RecipeDetail from './RecipeDetail'
import { ROUTE_PATHS } from '../routes'

afterEach(() => cleanup())

function renderDetail(slug: string) {
  return render(
    <MemoryRouter initialEntries={[`/recipes/${slug}`]}>
      <Routes>
        <Route path={ROUTE_PATHS.recipeDetail} element={<RecipeDetail />} />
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
  it('三个类别：按配方数据的出现顺序归组', () => {
    renderCatalog()

    const headings = screen.getAllByRole('heading', { level: 2 })
    expect(headings.map((h) => h.textContent)).toEqual([
      'market-management 营销管理',
      'data-engineering 数据工程',
      'macro-data 宏观数据',
    ])
  })

  it('类别只作分组标题，卡片上不再重复标签', () => {
    const { container } = renderCatalog()

    expect(screen.getAllByText('data-engineering 数据工程')).toHaveLength(1)
    expect(container.querySelectorAll('.liteItem .liteTag')).toHaveLength(0)
  })

  it('五条配方在架，卡片链接到详情', () => {
    renderCatalog()

    const links = screen.getAllByRole('link', {
      name: /麦肯锡营销案例采集|国家统计局|数据需求澄清|数据规格|数据管道实施/,
    })
    expect(links).toHaveLength(5)
    expect(links[0]).toHaveAttribute('href', '/recipes/mckinsey-marketing-cases')
  })
})

describe('配方详情页', () => {
  it('两段分开：交付结构、数据流；配方上不再单列作业步骤', () => {
    const { container } = renderDetail('mckinsey-marketing-cases')

    const headings = screen.getAllByRole('heading', { level: 2 })
    expect(headings.map((h) => h.textContent)).toEqual(['交付结构', '数据流'])
    expect(container.querySelector('.liteSteps')).toBeNull()
  })

  it('契约与蓝图都在本页，不跳别的页', () => {
    const { container } = renderDetail('mckinsey-marketing-cases')

    expect(screen.getByRole('heading', { name: 'mckinsey-marketing-case' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'mckinsey-case-collection' })).toBeInTheDocument()
    expect(container.querySelectorAll('a[href^="/contracts"], a[href^="/blueprints"]')).toHaveLength(0)
  })

  it('字段用表格：输入一张、输出一张，列头分约束与承诺', () => {
    const { container } = renderDetail('mckinsey-marketing-cases')

    const tables = container.querySelectorAll('table')
    expect(tables).toHaveLength(2)
    expect(tables[0].getAttribute('aria-label')).toBe('输入')
    expect(tables[1].getAttribute('aria-label')).toBe('输出')
    expect(tables[0].textContent).toContain('约束')
    expect(tables[1].textContent).toContain('承诺')
    expect(tables[0].querySelectorAll('tbody tr')).toHaveLength(2)
    expect(tables[1].querySelectorAll('tbody tr')).toHaveLength(5)
    expect(tables[1].textContent).toContain('品牌 / 营销 / 消费 / 增长 / 客户 / 体验')
  })

  it('数据流画成流程：四节点、三道连接器带数据名', () => {
    const { container } = renderDetail('mckinsey-marketing-cases')

    expect(container.querySelectorAll('.flowStep')).toHaveLength(4)
    expect(container.querySelectorAll('.flowLink')).toHaveLength(3)
    const links = [...container.querySelectorAll('.flowData')].map((node) => node.textContent)
    expect(links).toEqual(['entry_url', 'raw_items', 'matched_items'])
  })

  it('没契约没蓝图的配方如实说缺，不补白', () => {
    const { container } = renderDetail('data-requirement-clarification')

    expect(screen.getByText(/还没有契约/)).toBeInTheDocument()
    expect(screen.getByText(/还没有蓝图/)).toBeInTheDocument()
    expect(container.querySelectorAll('.liteEmpty')).toHaveLength(2)
  })

  it('data handbook 三条配方带事实源入口', () => {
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
