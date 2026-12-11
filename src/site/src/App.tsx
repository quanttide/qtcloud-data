import './App.css'

type Block = {
  name: string
  alias: string
  solves: string
  audience: string
  abilities: string[]
  url: string
}

const blocks: Block[] = [
  {
    name: '配方清单',
    alias: 'lite',
    solves: '取现成的',
    audience: '只想拿现成数据的人',
    abilities: [
      '看有哪些现成数据可以直接用',
      '看一份数据的来源与判定标准',
      '查一份配方要走的步骤',
    ],
    url: 'https://lite.data.cloud.quanttide.com',
  },
  {
    name: '工作台',
    alias: 'studio',
    solves: '干活交付',
    audience: '要在这上面走完一趟交付的人',
    abilities: [
      '登记一次需求',
      '把手上数据传进去',
      '跑作业与流水线',
      '产出可验收的交付包',
    ],
    url: 'https://studio.data.cloud.quanttide.com',
  },
  {
    name: '按需接入',
    alias: 'provider／cli',
    solves: '接口与命令行',
    audience: '有自己的系统、想把数据接过去的人',
    abilities: ['用接口直接取数', '用命令行生成蓝图、范围、报价与交付物'],
    url: 'https://docs.data.cloud.quanttide.com',
  },
  {
    name: '代码仓库',
    alias: 'GitHub',
    solves: '看实现、提问题',
    audience: '要看实现、提问题、自己跑起来的人',
    abilities: ['看实现与提交历史', '提问题与建议', '在本地跑起来'],
    url: 'https://github.com/quanttide/qtcloud-data',
  },
]

export default function App() {
  return (
    <main className="app">
      <section className="hero">
        <h1>量潮数据云</h1>
        <p className="tagline">交付加工好、能被验收的数据，按需取用、可以组合</p>
        <p className="intro">
          零散数据在这里加工成能直接使用的数据，来源与判定标准跟着数据一起给，验收时逐条对得上。
          配方是写清楚的加工步骤——先做什么、按什么判定，照着走即可，不必先学一整套平台。
        </p>
      </section>
      <section className="blocks">
        <h2>四块能力</h2>
        <ul className="block-list">
          {blocks.map((block) => (
            <li key={block.name}>
              <a className="block" href={block.url}>
                <div className="block-id">
                  <span className="block-name">{block.name}</span>
                  <span className="alias">（{block.alias}）</span>
                </div>
                <div className="block-body">
                  <div className="block-meta">
                    <span className="solves">{block.solves}</span>
                    <span className="audience">谁去用：{block.audience}</span>
                  </div>
                  <ul className="abilities">
                    {block.abilities.map((ability) => (
                      <li key={ability}>{ability}</li>
                    ))}
                  </ul>
                </div>
              </a>
            </li>
          ))}
        </ul>
        <p className="docs-note">
          怎么部署、命令怎么敲这类细节，
          <a href="https://docs.data.cloud.quanttide.com">文档站</a>
          里有。
        </p>
      </section>
    </main>
  )
}
