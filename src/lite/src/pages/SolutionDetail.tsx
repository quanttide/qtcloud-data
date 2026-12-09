// 详情页：一条方案的步骤与事实源入口——库内看，不上架的内容（事实源入口）留在这里。
import { Link, Navigate, useParams } from 'react-router-dom'
import { directionLabel, getSolution } from '../models/solution'
import { ROUTE_PATHS } from '../routes'

export default function SolutionDetail() {
  const { slug } = useParams()
  const solution = slug ? getSolution(slug) : undefined
  if (!solution) return <Navigate to={ROUTE_PATHS.catalog} replace />

  return (
    <section className="litePage">
      <Link to={ROUTE_PATHS.catalog} className="liteBack">
        ← 清单
      </Link>
      <p className="liteTag">{directionLabel(solution.direction)}</p>
      <h1>{solution.name}</h1>
      <p className="liteSummary">{solution.summary}</p>
      <ol className="liteSteps">
        {solution.steps.map((step) => (
          <li key={step}>{step}</li>
        ))}
      </ol>
      {solution.source && (
        <a className="liteSource" href={solution.source} target="_blank" rel="noopener">
          {solution.sourceLabel} →
        </a>
      )}
    </section>
  )
}
