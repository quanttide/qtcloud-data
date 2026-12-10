# CHANGELOG

## [0.1.0] - 2026-12-10

### Added
- 数据云门户首版：定位一句话与产品矩阵（工作台、配方清单、代码仓库），照量潮云门户（qtcloud site）惯例初始化。
- 部署链路：`site/**` tag 触发构建，上传 OSS 桶 `qtcloud-data-site` 并刷新 CDN，入口文件 `no-cache`、哈希资源长缓存。
