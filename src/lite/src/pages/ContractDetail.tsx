// 契约页：一份交付结构的全貌——输入有哪些字段、输出承诺什么。
import { Link, Navigate, useParams } from 'react-router-dom'
import { contractIssues, getContract, type ContractField } from '../models/contract'
import { getSolution } from '../models/solution'
import { ROUTE_PATHS } from '../routes'

function FieldRow({ field }: { field: ContractField }) {
  return (
    <li className="liteField">
      <p className="liteFieldHead">
        <code>{field.name}</code>
        <span className="liteType">{field.type}</span>
      </p>
      <p>{field.doc}</p>
      {field.values && <p className="liteMeta">取值：{field.values.join(' / ')}</p>}
      {field.constraint && <p className="liteMeta">约束：{field.constraint}</p>}
      {field.guarantee && <p className="liteMeta">承诺：{field.guarantee}</p>}
    </li>
  )
}

export default function ContractDetail() {
  const { name } = useParams()
  const contract = name ? getContract(name) : undefined
  if (!contract) return <Navigate to={ROUTE_PATHS.catalog} replace />

  const solution = getSolution(contract.recipe)
  const issues = contractIssues(contract)

  return (
    <section className="litePage">
      <Link to={`/solutions/${contract.recipe}`} className="liteBack">
        ← {solution?.name ?? contract.recipe}
      </Link>
      <p className="liteTag">契约</p>
      <h1>{contract.name}</h1>
      {contract.description && <p className="liteSummary">{contract.description}</p>}

      {issues.length > 0 && (
        <ul className="liteGap">
          {issues.map((issue) => (
            <li key={issue}>{issue}</li>
          ))}
        </ul>
      )}

      <h2 className="liteSection">输入</h2>
      <ul className="liteList">
        {contract.input.map((field) => (
          <FieldRow key={field.name} field={field} />
        ))}
      </ul>

      <h2 className="liteSection">输出</h2>
      <ul className="liteList">
        {contract.output.map((field) => (
          <FieldRow key={field.name} field={field} />
        ))}
      </ul>
    </section>
  )
}
