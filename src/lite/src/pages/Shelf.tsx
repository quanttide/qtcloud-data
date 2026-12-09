// 上架页：库存交给货架的那条载荷，以及还差什么才摆得上。
// 货架的内容由它自己的 provider 下发，改条目 = 改 provider 内容再发一版，货架端不重部署。
import { shelfReadiness, solutions } from '../models/solution'

export default function Shelf() {
  const rows = solutions.map(shelfReadiness)

  return (
    <section className="litePage">
      <h1>上架</h1>
      <p className="liteNote">
        库存要交给货架的是配方条目：一条方案一条配方，客户在货架按 slug 取用。库存侧多出来的东西（方向分组、事实源入口）不上架。
      </p>

      <ul className="liteList">
        {rows.map(({ solution, recipe, missing }) => (
          <li key={solution.slug} className="liteItem">
            <p className="liteTag">{recipe.belongsTo}</p>
            <h3>{recipe.name}</h3>
            <p className="liteMeta">
              slug <code>{recipe.slug}</code> · {recipe.steps.length} 步 · 状态 {recipe.status}
            </p>
            {missing.length === 0 ? (
              <p className="liteReady">可上架</p>
            ) : (
              <ul className="liteGap">
                {missing.map((item) => (
                  <li key={item}>{item}</li>
                ))}
              </ul>
            )}
            <details className="litePayload">
              <summary>交给货架的载荷</summary>
              <pre>{JSON.stringify(recipe, null, 2)}</pre>
            </details>
          </li>
        ))}
      </ul>
    </section>
  )
}
