// 上架页：库存交给货架的那条载荷，以及还差什么才摆得上。
// 货架的内容由它自己的 provider 下发，改条目 = 改 provider 内容再发一版，货架端不重部署。
import { useRecipes } from '../api/useRecipes'
import { allReadiness } from '../models/shelf'

export default function Shelf() {
  const { records, loading, error } = useRecipes()
  const rows = allReadiness(records)

  return (
    <section className="litePage">
      <h1>上架</h1>
      <p className="liteNote">
        一条配方交两样：配方本身（含摘要）与交付结构（契约）。货架要的步骤文本由蓝图按执行次序导出，蓝图本身不上架。
      </p>

      {loading && <p className="liteNote">读取配方清单…</p>}
      {error && <p className="liteNote">{error}</p>}
      {!loading && !error && rows.length === 0 && (
        <p className="liteNote">还没有配方：档案目录里没有可上架的内容。</p>
      )}

      <ul className="liteList">
        {rows.map(({ recipe, payload, blocking }) => (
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

            <details className="litePayload" open>
              <summary>交给货架的载荷</summary>
              <pre>{JSON.stringify(payload, null, 2)}</pre>
            </details>
          </li>
        ))}
      </ul>
    </section>
  )
}
