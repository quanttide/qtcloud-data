import '@testing-library/jest-dom/vitest'
import { cleanup, render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import Catalog from './Catalog'
import RecipeDetail from './RecipeDetail'
import { ROUTE_PATHS } from '../routes'
import { cpiRecord, stubFetch } from '../test/fixture'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  vi.unstubAllEnvs()
})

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
  beforeEach(() => {
    vi.stubEnv('VITE_PROVIDER_URL', 'http://provider.test')
    vi.stubGlobal('fetch', stubFetch([cpiRecord()]))
  })

  it('按接口返回的类别归组，卡片带配方的功能名与摘要', async () => {
    renderCatalog()
    await waitFor(() => expect(screen.getByText('CPI 月度指数采集')).toBeInTheDocument())

    const headings = screen.getAllByRole('heading', { level: 2 })
    expect(headings.map((h) => h.textContent)).toEqual(['macro-data 宏观数据'])
    expect(screen.getByText('取居民消费价格指数月度序列')).toBeInTheDocument()
  })

  it('接口失败时空态并说明不兜底', async () => {
    vi.stubEnv('VITE_PROVIDER_URL', 'http://provider.test')
    vi.stubGlobal('fetch', stubFetch({}, 500))
    renderCatalog()
    await waitFor(() =>
      expect(screen.getByText(/读取配方清单失败：500/)).toBeInTheDocument(),
    )
    expect(screen.getByText(/不拿旧数据兜底/)).toBeInTheDocument()
    expect(screen.queryByText('CPI 月度指数采集')).not.toBeInTheDocument()
  })

  it('档案里没有配方时说明怎么产生', async () => {
    vi.stubEnv('VITE_PROVIDER_URL', 'http://provider.test')
    vi.stubGlobal('fetch', stubFetch([]))
    renderCatalog()
    await waitFor(() =>
      expect(screen.getByText(/还没有配方：在档案目录里建一个配方目录/)).toBeInTheDocument(),
    )
  })
})

describe('详情页', () => {
  beforeEach(() => {
    vi.stubEnv('VITE_PROVIDER_URL', 'http://provider.test')
    vi.stubGlobal('fetch', stubFetch([cpiRecord()]))
  })

  it('一页给全：契约字段表、验收标准、数据流步骤', async () => {
    renderDetail('cpi-monthly-index')
    await waitFor(() => expect(screen.getByText('交付结构')).toBeInTheDocument())

    // 契约字段表：输入与输出各一张
    expect(screen.getByRole('table', { name: '输入' })).toBeInTheDocument()
    expect(screen.getByRole('table', { name: '输出' })).toBeInTheDocument()
    expect(screen.getByText('period')).toBeInTheDocument()

    // 验收标准原文照登
    expect(screen.getByText('转载库接口能返回数据')).toBeInTheDocument()

    // 数据流按执行次序排列
    expect(screen.getByText('查转载库')).toBeInTheDocument()
    expect(screen.getByText('记录成型')).toBeInTheDocument()
  })

  it('配方不存在时回清单', async () => {
    renderDetail('nope')
    await waitFor(() => expect(screen.queryByText('交付结构')).not.toBeInTheDocument())
  })
})
