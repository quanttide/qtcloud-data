# CHANGELOG

## [0.1.0-alpha.2] - 2026-12-10

### Changed
- 接口基址改走 API 网关 `https://api.quanttide.com/qtdata`，不再直连函数计算域名；旧端点自仓库历史移除。

## [0.1.0-alpha.1] - 2026-12-10

### Added
- 文档站首版：用户指南与配方规格（以 CPI 月度指数采集的值为例），MyST 构建。
- 部署链路：`docs/**` tag 触发构建，上传 OSS 桶 `qtcloud-data-docs` 并刷新 CDN `docs.data.cloud.quanttide.com`。
