import '@testing-library/jest-dom/vitest'
import { cleanup, render, screen } from '@testing-library/react'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { afterEach, describe, expect, it } from 'vitest'
import BlueprintDetail from './BlueprintDetail'
import { ROUTE_PATHS } from '../routes'

afterEach(() => cleanup())

function renderAt(name: string) {
  return render(
    <MemoryRouter initialEntries={[`/blueprints/${name}`]}>
      <Routes>
        <Route path={ROUTE_PATHS.blueprintDetail} element={<BlueprintDetail />} />
      </Routes>
    </MemoryRouter>,
  )
}

describe('蓝图页', () => {
  it('四步按序排开，每步标 from → to', () => {
    const { container } = renderAt('mckinsey-case-collection')

    const steps = container.querySelectorAll('.liteFlowStep')
    expect(steps).toHaveLength(4)
    expect(steps[0].textContent).toContain('可达性探测')
    expect(steps[0].textContent).toContain('site → entry_url')
    expect(steps[3].textContent).toContain('matched_items → case_records')
  })

  it('引用的契约可点过去', () => {
    renderAt('mckinsey-case-collection')

    expect(screen.getByRole('link', { name: 'mckinsey-marketing-case' })).toHaveAttribute(
      'href',
      '/contracts/mckinsey-marketing-case',
    )
  })

  it('无缺口时不报红，且能回到所属配方', () => {
    const { container } = renderAt('mckinsey-case-collection')

    expect(container.querySelectorAll('.liteGap')).toHaveLength(0)
    expect(screen.getByRole('link', { name: /麦肯锡营销案例采集/ })).toHaveAttribute(
      'href',
      '/recipes/mckinsey-marketing-cases',
    )
  })
})
