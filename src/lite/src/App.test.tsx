import '@testing-library/jest-dom/vitest'
import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import App from './App'
import { cpiRecord, stubFetch } from './test/fixture'

beforeEach(() => {
  vi.stubEnv('VITE_PROVIDER_URL', 'http://provider.test')
    vi.stubGlobal('fetch', stubFetch([cpiRecord()]))
})

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  vi.unstubAllEnvs()
})

describe('外壳三件套', () => {
  it('顶栏写应用名，底栏两个页签', () => {
    window.history.pushState({}, '', '/')
    render(<App />)

    expect(screen.getByText('量潮数据云 Lite')).toBeInTheDocument()
    const tabs = screen.getAllByRole('link', { name: /清单|上架/ })
    expect(tabs.map((tab) => tab.textContent)).toEqual(['清单', '上架'])
  })

  it('页内详情不上栏，未知路径回清单', () => {
    window.history.pushState({}, '', '/whatever')
    render(<App />)

    expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent('配方清单')
    expect(screen.getAllByRole('link', { name: /清单|上架/ })).toHaveLength(2)
  })

  it('点页签切到上架页', () => {
    window.history.pushState({}, '', '/')
    render(<App />)

    fireEvent.click(screen.getByRole('link', { name: '上架' }))
    expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent('上架')
  })
})
