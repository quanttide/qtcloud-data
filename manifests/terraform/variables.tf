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

variable "image_digest" {
  description = "本次构建的镜像 digest。写进函数环境变量：同一 tag 重发时 tag 串不变，靠它让 terraform 看到差异并让 FC 重拉镜像"
  type        = string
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
