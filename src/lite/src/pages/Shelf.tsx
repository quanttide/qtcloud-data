// 上架页：库存交给货架的那条载荷，以及还差什么才摆得上。
// 货架的内容由它自己的 provider 下发，改条目 = 改 provider 内容再发一版，货架端不重部署。
import { allReadiness } from '../models/shelf'

export default function Shelf() {
  const rows = allReadiness()

  return (
    <section className="litePage">
      <h1>上架</h1>
      <p className="liteNote">
        一条配方拆成三样交：配方本身、交付结构（契约）、跑法（蓝图）。货架只摆前两样——蓝图是内部实现面，不上架。
      </p>

      <ul className="liteList">
        {rows.map(({ recipe, payload, blocking, internal }) => (
          <li key={recipe.slug} className="liteItem">
            <p className="liteTag">{payload.belongsTo}</p>
            <h3>{payload.name}</h3>
            <p className="liteMeta">
              slug <code>{payload.slug}</code> · {payload.steps.length} 步 · {payload.contracts.length} 份契约 · 状态 {payload.status}
            </p>

            {blocking.length === 0 ? (
              <p className="liteReady">可上架</p>
            ) : (
              <ul className="liteGap">
                {blocking.map((item) => (
                  <li key={item}>{item}</li>
                ))}
              </ul>
            )}

            {internal.length > 0 && (
              <ul className="liteGap liteGapInner">
                {internal.map((item) => (
                  <li key={item}>{item}</li>
                ))}
              </ul>
            )}

            <details className="litePayload">
              <summary>交给货架的载荷</summary>
              <pre>{JSON.stringify(payload, null, 2)}</pre>
            </details>
          </li>
        ))}
      </ul>
    </section>
  )
}
