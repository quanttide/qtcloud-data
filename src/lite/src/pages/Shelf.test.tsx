import '@testing-library/jest-dom/vitest'
import { cleanup, render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, describe, expect, it } from 'vitest'
import Shelf from './Shelf'
import { solutions } from '../models/solution'
import { ROUTE_PATHS } from '../routes'

afterEach(() => cleanup())

describe('上架页', () => {
  it('库存四条方案各出一条配方载荷', () => {
    render(
      <MemoryRouter initialEntries={[ROUTE_PATHS.shelf]}>
        <Shelf />
      </MemoryRouter>,
    )

    expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent('上架')
    expect(screen.getAllByText('交给货架的载荷')).toHaveLength(solutions.length)
  })

  it('在研方案标缺口，不谎称可上架', () => {
    render(
      <MemoryRouter initialEntries={[ROUTE_PATHS.shelf]}>
        <Shelf />
      </MemoryRouter>,
    )

    expect(screen.queryByText('可上架')).toBeNull()
    expect(screen.getAllByText('状态未确认：库存标在研，货架只摆已确认')).toHaveLength(solutions.length)
  })

  it('载荷只带货架字段：方向分组与事实源入口不上架', () => {
    render(
      <MemoryRouter initialEntries={[ROUTE_PATHS.shelf]}>
        <Shelf />
      </MemoryRouter>,
    )

    const payload = screen.getAllByText(/"slug"/)[0]
    const text = payload.textContent ?? ''
    expect(text).toContain('"belongsTo": "market-management 营销管理"')
    expect(text).not.toContain('direction')
    expect(text).not.toContain('source')
  })
})
