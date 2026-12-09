// 外壳顶栏：只写应用名，不放下拉、不放配置——lite 惯例。
// 品牌口径与货架端（量潮数据 Lite）区分：本端是量潮数据云的轻端。
export default function AppBar() {
  return (
    <header className="liteAppBar">
      <span className="liteBrand">量潮数据云 Lite</span>
      <span className="liteBadge">库存</span>
    </header>
  )
}
