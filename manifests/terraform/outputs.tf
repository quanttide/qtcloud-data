output "fc_function_name" {
  description = "provider 的 FC 函数名"
  value       = alicloud_fcv3_function.this.function_name
}

output "fc_http_url" {
  description = "provider 的 FC HTTP 触发器公网地址（系统级 API 网关接入前的直连入口）"
  value       = try(alicloud_fcv3_trigger.http.http_trigger[0].url_internet, "尚未创建")
}

output "provider_bucket" {
  description = "provider 的 job 记录 OSS 桶"
  value       = alicloud_oss_bucket.provider.bucket
}

output "bucket_name" {
  description = "OSS 桶名"
  value       = alicloud_oss_bucket.studio.bucket
}

output "bucket_domain" {
  description = "OSS 桶访问域名（CDN 回源地址）"
  value       = format("%s.%s", alicloud_oss_bucket.studio.bucket, alicloud_oss_bucket.studio.extranet_endpoint)
}

output "cdn_domain" {
  description = "CDN 加速域名"
  value       = alicloud_cdn_domain_new.studio.domain_name
}

output "cdn_cname" {
  description = "CDN CNAME，需在 DNS 中配置指向（当前已配置为 kunlunaq.com）"
  value       = alicloud_cdn_domain_new.studio.cname
}

# API 网关（传统网关组 qtcloud，路由手动配置；此处仅留审计记录，与 qtcloud-crowd 对齐）
output "apigateway_domain" {
  description = "API 网关自定义域名 + 产品路由前缀"
  value       = "https://api.quanttide.com/qtdata"
}

output "apigateway_apis" {
  description = "已接入网关的 API 清单（API 名 → 请求路由 → 回源路径）"
  value = [
    "qtdata-version → GET /qtdata/version → /version",
    "qtdata-providers → GET /qtdata/providers → /providers",
    "qtdata-recipes → GET /qtdata/recipes → /recipes",
    "qtdata-recipe-bundles → GET /qtdata/recipe-bundles → /recipe-bundles",
    "qtdata-recipe-bundle → GET /qtdata/recipe-bundles/{name} → /recipe-bundles/{name}",
    "qtdata-blueprints → GET /qtdata/blueprints → /blueprints",
    "qtdata-blueprint → GET /qtdata/blueprints/{name} → /blueprints/{name}",
    "qtdata-blueprint-runs → POST /qtdata/blueprints/{name}/runs → /blueprints/{name}/runs",
    "qtdata-process-jobs → GET /qtdata/process/jobs → /process/jobs",
    "qtdata-process-job → GET /qtdata/process/jobs/{jobId} → /process/jobs/{jobId}",
    "qtdata-transfer-send → POST /qtdata/transfer/send → /transfer/send",
    "qtdata-transfer-receive → POST /qtdata/transfer/receive → /transfer/receive",
  ]
}
