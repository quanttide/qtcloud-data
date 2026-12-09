/** 测试用的配方全貌：形状与 `/recipes` 返回一致，内容照 CPI 那条。 */
import type { RecipeRecord } from '../api/recipes'

export function cpiRecord(overrides: Partial<RecipeRecord> = {}): RecipeRecord {
  return {
    recipe: {
      slug: 'cpi-monthly-index',
      name: 'CPI 月度指数采集',
      belongsTo: 'macro-data 宏观数据',
      status: 'wip',
      summary: '取居民消费价格指数月度序列',
      contract: 'cpi-monthly',
      source: 'https://data.eastmoney.com/cjsj/cpi.html',
      sourceLabel: '东方财富数据中心',
      acceptance: [
        { id: 'reachable', standard: '转载库接口能返回数据', check: '请求取数接口' },
        { id: 'series-window', standard: '近 12 个月齐全', check: '查缺口' },
      ],
      input: [
        { name: 'report', type: 'string', doc: '报表名', constraint: '必填' },
      ],
      output: [
        { name: 'period', type: 'string', doc: '统计期别', guarantee: '按时间升序' },
        { name: 'source', type: 'string', doc: '数据来源', guarantee: '写转载链路' },
      ],
      ...overrides.recipe,
    },
    // 显式传 undefined 表示这条配方没有蓝图，不能被默认值盖回
    blueprint:
      'blueprint' in overrides
        ? overrides.blueprint
        : {
            name: 'cpi-monthly-fetch',
            recipe: 'cpi-monthly-index',
            contract: 'cpi-monthly',
            description: '向转载库取数并整理',
            steps: [
              { name: '查转载库', description: '请求接口', from: 'source_url', to: 'raw' },
              { name: '记录成型', description: '补来源标注', depends: ['查转载库'] },
            ],
          },
    bundles: overrides.bundles ?? 1,
  }
}

/** 返回固定响应的 fetch 桩：界面测试不碰网络。 */
export function stubFetch(body: unknown, status = 200): typeof fetch {
  return (async () =>
    new Response(JSON.stringify(body), {
      status,
      headers: { 'content-type': 'application/json' },
    })) as unknown as typeof fetch
}
