import '@testing-library/jest-dom/vitest'
import { cleanup, render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, describe, expect, it } from 'vitest'
import Shelf from './Shelf'
import { allReadiness } from '../models/shelf'
import { ROUTE_PATHS } from '../routes'

afterEach(() => cleanup())

function renderShelf() {
  return render(
    <MemoryRouter initialEntries={[ROUTE_PATHS.shelf]}>
      <Shelf />
    </MemoryRouter>,
  )
}

describe('上架页', () => {
  it('库存四条方案各出一条载荷', () => {
    renderShelf()

    expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent('上架')
    expect(screen.getAllByText('交给货架的载荷')).toHaveLength(allReadiness().length)
  })

  it('在研方案标挡项，不谎称可上架', () => {
    renderShelf()

    expect(screen.queryByText('可上架')).toBeNull()
    expect(screen.getAllByText('状态未确认：库存标在研，货架只摆已确认')).toHaveLength(
      allReadiness().length,
    )
  })

  it('没契约的挡上架，没蓝图的只记内部缺口', () => {
    const { container } = renderShelf()

    expect(screen.getAllByText('缺契约：客户靠契约验收交付结构')).toHaveLength(3)
    expect(container.querySelectorAll('.liteGapInner li')).toHaveLength(3)
  })

  it('载荷只带货架字段，契约转成按字段名为键的 map', () => {
    renderShelf()

    const payload = screen.getAllByText(/"slug"/)[0].textContent ?? ''
    expect(payload).toContain('"belongsTo": "market-management 营销管理"')
    expect(payload).toContain('"name": "mckinsey-marketing-case"')
    expect(payload).toContain('"body_copied"')
    expect(payload).not.toContain('direction')
    expect(payload).not.toContain('source')
    expect(payload).not.toContain('mckinsey-case-collection')
  })
})
