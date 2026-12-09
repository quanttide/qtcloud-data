// 清单页：按方向分组，卡片进详情——页内路由，不另开页签。
import { Link } from 'react-router-dom'
import { directionLabel, directions, solutionsOf, type Solution } from '../models/solution'

function SolutionCard({ solution }: { solution: Solution }) {
  return (
    <li className="liteItem">
      <Link to={`/solutions/${solution.slug}`}>
        <p className="liteTag">{directionLabel(solution.direction)}</p>
        <h3>{solution.name}</h3>
        <p>{solution.summary}</p>
      </Link>
    </li>
  )
}

export default function Catalog() {
  return (
    <section className="litePage">
      <h1>解决方案清单</h1>
      <p className="liteNote">
        quanttide-data 领域积累的在研方案，按方向、方案、步骤三层展开；方法本体在 data
        handbook，这里只存定位、步骤与事实源入口。
      </p>

      {directions.map((group) => (
        <section key={group.key} className="liteTrack" aria-labelledby={`dir-${group.key}`}>
          <div className="liteTrackHead">
            <h2 id={`dir-${group.key}`}>{group.label}</h2>
            <p>{group.note}</p>
          </div>
          <ul className="liteList">
            {solutionsOf(group.key).map((solution) => (
              <SolutionCard key={solution.slug} solution={solution} />
            ))}
          </ul>
        </section>
      ))}

      <p className="liteFoot">这些是库存；客户能看到的成品在货架，点底栏「上架」看能交什么。</p>
    </section>
  )
}
