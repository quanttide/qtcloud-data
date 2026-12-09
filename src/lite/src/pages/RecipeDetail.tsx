// 详情页：一条配方全在一页——交付结构（契约字段表）与数据流（流程图）。
// 作业步骤已并进蓝图，不再单列；契约与蓝图都不另开页。
import { Link, Navigate, useParams } from 'react-router-dom'
import { useRecipes } from '../api/useRecipes'
import { executionOrder, type BlueprintStep } from '../models/blueprint'
import { contractOf, type ContractField } from '../models/contract'
import { ROUTE_PATHS } from '../routes'

function FieldTable({ side, fields }: { side: '输入' | '输出'; fields: ContractField[] }) {
  return (
    <table className="liteTable" aria-label={side}>
      <thead>
        <tr>
          <th>{side}</th>
          <th>类型</th>
          <th>含义</th>
          <th>{side === '输入' ? '约束' : '承诺'}</th>
        </tr>
      </thead>
      <tbody>
        {fields.map((field) => (
          <tr key={field.name}>
            <td>
              <code>{field.name}</code>
            </td>
            <td>
              {field.type}
              {field.values && <span className="liteEnum">（{field.values.join(' / ')}）</span>}
            </td>
            <td>{field.doc}</td>
            <td>{field.constraint ?? field.guarantee ?? '—'}</td>
          </tr>
        ))}
      </tbody>
    </table>
  )
}

function StepNode({ step, index, total }: { step: BlueprintStep; index: number; total: number }) {
  return (
    <li className="flowStep">
      <div className="flowNode">
        <p className="flowNodeHead">
          <span className="flowIndex">{index + 1}</span>
          {step.name}
        </p>
        {step.description && <p className="flowDesc">{step.description}</p>}
        {step.expectation && <p className="flowExpect">预期：{step.expectation}</p>}
        {step.depends && step.depends.length > 0 && (
          <p className="flowExpect">在 {step.depends.join('、')} 之后</p>
        )}
      </div>
      {index < total - 1 && (
        <div className="flowLink">
          <span className="flowData">{step.to ?? '（未标产出）'}</span>
          <span className="flowArrow" aria-hidden="true" />
        </div>
      )}
    </li>
  )
}

export default function RecipeDetail() {
  const { slug } = useParams()
  const { records, loading, error } = useRecipes()
  const record = records.find((row) => row.recipe.slug === slug)

  if (loading) {
    return (
      <section className="litePage">
        <p className="liteNote">读取配方…</p>
      </section>
    )
  }
  if (error) {
    return (
      <section className="litePage">
        <p className="liteNote">{error}</p>
      </section>
    )
  }
  if (!record) return <Navigate to={ROUTE_PATHS.catalog} replace />

  const { recipe } = record
  const contract = contractOf(recipe)
  const blueprint = record.blueprint

  return (
    <section className="litePage">
      <Link to={ROUTE_PATHS.catalog} className="liteBack">
        ← 清单
      </Link>
      <p className="liteTag">{recipe.belongsTo}</p>
      <h1>{recipe.name}</h1>
      <p className="liteSummary">{recipe.summary}</p>

      <h2 className="liteSection">交付结构</h2>
      {contract.input.length + contract.output.length === 0 ? (
        <p className="liteEmpty">还没有契约：交付什么结构没定下来，上不了架。</p>
      ) : (
        <div className="liteBlock">
          <h3 className="liteBlockHead">{contract.name}</h3>
          <FieldTable side="输入" fields={contract.input} />
          <FieldTable side="输出" fields={contract.output} />
        </div>
      )}

      {recipe.acceptance.length > 0 && (
        <>
          <h2 className="liteSection">验收标准</h2>
          <ul className="liteList">
            {recipe.acceptance.map((criterion) => (
              <li key={criterion.id} className="liteItem">
                <h3>
                  <code>{criterion.id}</code> {criterion.standard}
                </h3>
                {criterion.check && <p className="liteMeta">怎么判：{criterion.check}</p>}
                {criterion.evidence && <p className="liteMeta">留什么证：{criterion.evidence}</p>}
              </li>
            ))}
          </ul>
        </>
      )}

      <h2 className="liteSection">数据流</h2>
      {!blueprint ? (
        <p className="liteEmpty">还没有蓝图：这条配方没有可跑的数据流，货架导不出步骤。</p>
      ) : (
        <div className="liteBlock">
          <h3 className="liteBlockHead">{blueprint.name}</h3>
          <p className="liteNote">
            {executionOrder(blueprint).length} 步 · 引用契约 {blueprint.contract}
            {blueprint.description ? ` · ${blueprint.description}` : ''}
          </p>
          <ol className="flow">
            {executionOrder(blueprint).map((step, index) => (
              <StepNode
                key={step.name}
                step={step}
                index={index}
                total={executionOrder(blueprint).length}
              />
            ))}
          </ol>
        </div>
      )}

      {recipe.source && (
        <a className="liteSource" href={recipe.source} target="_blank" rel="noopener">
          {recipe.sourceLabel} →
        </a>
      )}
    </section>
  )
}
