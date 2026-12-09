// 蓝图页：一条 workflow，按 depends 与列表顺序排出执行次序，每步标出数据从哪来、到哪去。
import { Link, Navigate, useParams } from 'react-router-dom'
import { blueprintIssues, executionOrder, getBlueprint } from '../models/blueprint'
import { contracts } from '../models/contract'
import { getSolution } from '../models/solution'
import { ROUTE_PATHS } from '../routes'

export default function BlueprintDetail() {
  const { name } = useParams()
  const blueprint = name ? getBlueprint(name) : undefined
  if (!blueprint) return <Navigate to={ROUTE_PATHS.catalog} replace />

  const solution = getSolution(blueprint.recipe)
  const issues = blueprintIssues(
    blueprint,
    contracts.map((contract) => contract.name),
  )
  const steps = executionOrder(blueprint)

  return (
    <section className="litePage">
      <Link to={`/solutions/${blueprint.recipe}`} className="liteBack">
        ← {solution?.name ?? blueprint.recipe}
      </Link>
      <p className="liteTag">蓝图</p>
      <h1>{blueprint.name}</h1>
      {blueprint.description && <p className="liteSummary">{blueprint.description}</p>}
      <p className="liteMeta">
        引用契约 <Link to={`/contracts/${blueprint.contract}`}>{blueprint.contract}</Link>
      </p>

      {issues.length > 0 && (
        <ul className="liteGap">
          {issues.map((issue) => (
            <li key={issue}>{issue}</li>
          ))}
        </ul>
      )}

      <ol className="liteFlow">
        {steps.map((step, index) => (
          <li key={step.name} className="liteFlowStep">
            <p className="liteFlowHead">
              <span className="liteFlowIndex">{index + 1}</span>
              {step.name}
            </p>
            {(step.from || step.to) && (
              <p className="liteFlowData">
                {step.from ?? '外部'} → {step.to ?? '（未标产出）'}
              </p>
            )}
            {step.description && <p>{step.description}</p>}
            {step.expectation && <p className="liteMeta">预期：{step.expectation}</p>}
            {step.depends && step.depends.length > 0 && (
              <p className="liteMeta">在 {step.depends.join('、')} 之后</p>
            )}
          </li>
        ))}
      </ol>
    </section>
  )
}
