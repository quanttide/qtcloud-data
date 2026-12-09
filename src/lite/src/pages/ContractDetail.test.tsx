import '@testing-library/jest-dom/vitest'
import { cleanup, render, screen } from '@testing-library/react'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { afterEach, describe, expect, it } from 'vitest'
import ContractDetail from './ContractDetail'
import { ROUTE_PATHS } from '../routes'

afterEach(() => cleanup())

function renderAt(name: string) {
  return render(
    <MemoryRouter initialEntries={[`/contracts/${name}`]}>
      <Routes>
        <Route path={ROUTE_PATHS.contractDetail} element={<ContractDetail />} />
      </Routes>
    </MemoryRouter>,
  )
}

describe('契约页', () => {
  it('输入两项、输出五项，两侧分开列', () => {
    renderAt('mckinsey-marketing-case')

    expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent('mckinsey-marketing-case')
    expect(screen.getByRole('heading', { name: '输入' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: '输出' })).toBeInTheDocument()
    for (const field of ['site', 'keyword', 'title', 'url', 'published_at', 'theme', 'body_copied']) {
      expect(screen.getByText(field)).toBeInTheDocument()
    }
  })

  it('enum 字段摊开合法取值，输出字段带承诺', () => {
    renderAt('mckinsey-marketing-case')

    expect(screen.getByText(/取值：品牌 \/ 营销 \/ 消费 \/ 增长 \/ 客户 \/ 体验/)).toBeInTheDocument()
    expect(screen.getByText(/承诺：恒为 false：只存元数据/)).toBeInTheDocument()
    expect(screen.getByText(/约束：必填，限定 www.mckinsey.com.cn/)).toBeInTheDocument()
  })

  it('能回到所属配方', () => {
    renderAt('mckinsey-marketing-case')

    expect(screen.getByRole('link', { name: /麦肯锡营销案例采集/ })).toHaveAttribute(
      'href',
      '/recipes/mckinsey-marketing-cases',
    )
  })
})
