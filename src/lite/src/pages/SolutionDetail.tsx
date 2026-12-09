// 详情页：一条方案拆成三样看——交付结构（契约）、跑法（蓝图）、作业步骤，各自单独一页。
import { Link, Navigate, useParams } from 'react-router-dom'
import { blueprintsOf } from '../models/blueprint'
import { contractsOf } from '../models/contract'
import { directionLabel, getSolution } from '../models/solution'
import { ROUTE_PATHS } from '../routes'

export default function SolutionDetail() {
  const { slug } = useParams()
  const solution = slug ? getSolution(slug) : undefined
  if (!solution) return <Navigate to={ROUTE_PATHS.catalog} replace />

  const contracts = contractsOf(solution.slug)
  const blueprints = blueprintsOf(solution.slug)

  return (
    <section className="litePage">
      <Link to={ROUTE_PATHS.catalog} className="liteBack">
        ← 清单
      </Link>
      <p className="liteTag">{directionLabel(solution.direction)}</p>
      <h1>{solution.name}</h1>
      <p className="liteSummary">{solution.summary}</p>

      <h2 className="liteSection">交付结构</h2>
      {contracts.length === 0 ? (
        <p className="liteEmpty">还没有契约：交付什么结构没定下来，上不了架。</p>
      ) : (
        <ul className="liteList">
          {contracts.map((contract) => (
            <li key={contract.name} className="liteItem">
              <Link to={`/contracts/${contract.name}`}>
                <h3>{contract.name}</h3>
                <p>
                  {contract.input.length} 项输入 · {contract.output.length} 项输出
                </p>
                {contract.description && <p className="liteMeta">{contract.description}</p>}
              </Link>
            </li>
          ))}
        </ul>
      )}

      <h2 className="liteSection">数据流</h2>
      {blueprints.length === 0 ? (
        <p className="liteEmpty">还没有蓝图：这条方案只有人的作业步骤，没有可跑的数据流。</p>
      ) : (
        <ul className="liteList">
          {blueprints.map((blueprint) => (
            <li key={blueprint.name} className="liteItem">
              <Link to={`/blueprints/${blueprint.name}`}>
                <h3>{blueprint.name}</h3>
                <p>{blueprint.steps.length} 步 · 引用契约 {blueprint.contract}</p>
              </Link>
            </li>
          ))}
        </ul>
      )}

      <h2 className="liteSection">作业步骤</h2>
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
