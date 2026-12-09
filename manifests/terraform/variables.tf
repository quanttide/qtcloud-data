variable "region" {
  description = "阿里云地域"
  type        = string
  default     = "cn-hangzhou"
}

variable "project" {
  description = "项目名（provider 资源命名前缀，FC 函数名 = <project>-<environment>）"
  type        = string
  default     = "qtcloud-data"
}

variable "environment" {
  description = "环境：dev / prod"
  type        = string
  default     = "prod"
}

variable "image" {
  description = "provider 的 FC 容器镜像（ACR 地址）。由 deploy-provider.yml 注入"
  type        = string
}

variable "oss_data_bucket" {
  description = "provider 运行时的 job 记录桶（私有，QTCLOUD_DATA_STORE_PATH）；命名规范 <应用>-provider"
  type        = string
  default     = "qtcloud-data-provider"
}

variable "oss_endpoint" {
  description = "阿里云 OSS Endpoint（provider 运行时 QTCLOUD_OSS_ENDPOINT）"
  type        = string
  default     = "oss-cn-hangzhou.aliyuncs.com"
}

variable "oss_access_key_id" {
  description = "provider 运行时访问 OSS 的 AccessKey ID（会明文落入 tfstate，后续可换 FC 角色注入）"
  type        = string
  sensitive   = true
  default     = ""
}

variable "oss_access_key_secret" {
  description = "provider 运行时访问 OSS 的 AccessKey Secret（会明文落入 tfstate，后续可换 FC 角色注入）"
  type        = string
  sensitive   = true
  default     = ""
}

variable "fc_memory" {
  description = "FC 函数内存（MB）"
  type        = number
  default     = 512
}

variable "fc_timeout" {
  description = "FC 函数超时（秒）"
  type        = number
  default     = 60
}

variable "bucket_name" {
  description = "studio Web 部署的 OSS 桶名（与 deploy-studio.yml 保持一致）"
  type        = string
  default     = "qtcloud-data-studio"
}

variable "cdn_domain" {
  description = "studio CDN 加速域名"
  type        = string
  default     = "data.cloud.quanttide.com"
}

variable "cdn_scope" {
  description = "CDN 加速区域：domestic / overseas / global"
  type        = string
  default     = "global"
}
