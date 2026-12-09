import '@testing-library/jest-dom/vitest'
import { cleanup, render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import Shelf from './Shelf'
import { ROUTE_PATHS } from '../routes'
import { cpiRecord, stubFetch } from '../test/fixture'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  vi.unstubAllEnvs()
})

function renderShelf() {
  return render(
    <MemoryRouter initialEntries={[ROUTE_PATHS.shelf]}>
      <Shelf />
    </MemoryRouter>,
  )
}

describe('上架页', () => {
  beforeEach(() => {
    vi.stubEnv('VITE_PROVIDER_URL', 'http://provider.test')
    vi.stubGlobal('fetch', stubFetch([cpiRecord()]))
  })

  it('每条配方一条载荷，在研状态挡上架', async () => {
    renderShelf()
    await waitFor(() => expect(screen.getByText('CPI 月度指数采集')).toBeInTheDocument())

    expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent('上架')
    expect(screen.getAllByText('交给货架的载荷')).toHaveLength(1)
    expect(screen.getByText('状态未确认：库存标在研，货架只摆已确认')).toBeInTheDocument()
    expect(screen.queryByText('可上架')).not.toBeInTheDocument()
  })

  it('档案里没有配方时不出载荷', async () => {
    vi.stubEnv('VITE_PROVIDER_URL', 'http://provider.test')
    vi.stubGlobal('fetch', stubFetch([]))
    renderShelf()
    await waitFor(() =>
      expect(screen.getByText(/还没有配方：档案目录里没有可上架的内容/)).toBeInTheDocument(),
    )
    expect(screen.queryByText('交给货架的载荷')).not.toBeInTheDocument()
  })
})
