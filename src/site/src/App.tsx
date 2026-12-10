import './App.css'

const products: {
  name: string
  description: string
  url?: string
  live: boolean
  status?: string
}[] = [
  {
    name: '工作台',
    description: 'CoWork 形态：配方、契约与交付包在同一页推进',
    url: 'https://studio.data.cloud.quanttide.com',
    live: true,
    status: '入口',
  },
  {
    name: '配方清单',
    description: '每条配方的契约、蓝图与交付进度',
    url: 'https://lite.data.cloud.quanttide.com',
    live: true,
  },
  {
    name: '代码仓库',
    description: 'CLI、服务与前端的全部实现，知识即代码',
    url: 'https://github.com/quanttide/qtcloud-data',
    live: true,
  },
]

export default function App() {
  return (
    <main className="app">
      <section className="hero">
        <h1>量潮数据云</h1>
        <p className="tagline">把数据采集做成可复跑的配方，交付可验收的数据</p>
        <p className="intro">
          配方声明取数与判定，一轮验证打一个交付包：契约原文与数据成对，逐条标准留证。
        </p>
      </section>
      <section className="clouds">
        <h2>产品</h2>
        <div className="cloud-grid">
          {products.map((product) => {
            const card = (
              <>
                <div className="card-head">
                  <h3>{product.name}</h3>
                  <span className={product.live ? 'status live' : 'status planned'}>
                    {product.status ?? (product.live ? '已上线' : '规划中')}
                  </span>
                </div>
                <p className="description">{product.description}</p>
              </>
            )
            return product.live && product.url ? (
              <a key={product.name} className="cloud-card" href={product.url}>
                {card}
              </a>
            ) : (
              <div key={product.name} className="cloud-card disabled">
                {card}
              </div>
            )
          })}
        </div>
      </section>
    </main>
  )
}
