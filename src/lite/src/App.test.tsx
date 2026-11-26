import '@testing-library/jest-dom/vitest'
import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import App from './App'
import { solutions, directions } from './solutions'

describe('数据解决方案清单', () => {
  it('两个方向：营销管理在前、数据工程在后', () => {
    render(<App />)

    const headings = screen.getAllByRole('heading', { level: 2 })
    expect(headings.map((h) => h.textContent)).toEqual(['营销管理', '数据工程'])
    expect(directions.map((d) => d.key)).toEqual(['market-management', 'data-engineering'])
  })

  it('四个方案：三个研发中、一个待分解', () => {
    render(<App />)

    expect(screen.getAllByText('研发中')).toHaveLength(3)
    expect(screen.getAllByText('待分解')).toHaveLength(1)
    expect(solutions).toHaveLength(4)
  })

  it('麦肯锡方案属营销管理且标待分解', () => {
    render(<App />)

    const card = screen.getByText('获取麦肯锡官网的营销案例').closest('article') as HTMLElement
    expect(card).toHaveTextContent('待分解')
    expect(solutions[0].direction).toBe('market-management')
  })

  it('data handbook 方案带事实源入口', () => {
    render(<App />)

    const previews = screen.getAllByRole('link', { name: /data handbook/ })
    expect(previews).toHaveLength(3)
    for (const link of previews) {
      expect(link.getAttribute('href')).toMatch(/quanttide\/quanttide-data\/blob\/main\/docs\/handbook\//)
    }
  })
})
