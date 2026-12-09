// 清单页：按配方自带的类别归组，卡片进详情——页内路由，不另开页签。
import { Link } from 'react-router-dom'
import { categoriesOf, type Recipe } from '../models/recipe'

function RecipeCard({ recipe }: { recipe: Recipe }) {
  return (
    <li className="liteItem">
      <Link to={`/recipes/${recipe.slug}`}>
        <p className="liteTag">{recipe.belongsTo}</p>
        <h3>{recipe.name}</h3>
        <p>{recipe.summary}</p>
      </Link>
    </li>
  )
}

export default function Catalog() {
  const groups = categoriesOf()

  return (
    <section className="litePage">
      <h1>配方清单</h1>
      <p className="liteNote">
        quanttide-data 领域积累的在研配方，按类别归组；方法本体在 data handbook，这里只存定位、步骤与事实源入口。
      </p>

      {groups.map((group) => (
        <section key={group.belongsTo} className="liteTrack" aria-labelledby={`cat-${group.belongsTo}`}>
          <div className="liteTrackHead">
            <h2 id={`cat-${group.belongsTo}`}>{group.belongsTo}</h2>
          </div>
          <ul className="liteList">
            {group.recipes.map((recipe) => (
              <RecipeCard key={recipe.slug} recipe={recipe} />
            ))}
          </ul>
        </section>
      ))}
    </section>
  )
}
