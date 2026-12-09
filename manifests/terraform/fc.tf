# ============================================================
# provider（qtcloud-data 数据云 API）—— 阿里云 FC 3.0 容器部署
#
# 镜像由 .github/workflows/deploy-provider.yml 构建推送，函数本身由该 workflow
# 的 terraform apply 创建（-target 只带本文件里的资源）。
#
# 运行时数据分两处：
#   - 档案快照打在镜像里（Dockerfile 拉 profile 仓 → /app/profile），只读；
#   - job 记录走对象存储（store 驱动 oss，桶 = <应用>-provider），实例回收不丢。
# 其余可写数据（pipeline 工作目录等）落 /tmp——FC 容器只有 /tmp 可写，属临时盘。
#
# 环境变量前缀 <应用>_ = QTCLOUD_DATA_；OSS 凭证用组织统一的 QTCLOUD_OSS_ 前缀。
# ============================================================

# FC 默认角色：允许 FC 服务挂载弹性网卡访问 VPC（应用级）
resource "alicloud_ram_role" "fc" {
  role_name = "${local.app_name_prefix}-fc"
  assume_role_policy_document = jsonencode({
    Statement = [{
      Action    = "sts:AssumeRole"
      Effect    = "Allow"
      Principal = { Service = ["fc.aliyuncs.com"] }
    }]
    Version = "1"
  })
  description = "Function Compute 默认角色（qtcloud-data）"
}

resource "alicloud_ram_role_policy_attachment" "fc_vpc" {
  policy_name = "AliyunECSNetworkInterfaceManagementAccess"
  policy_type = "System"
  role_name   = alicloud_ram_role.fc.role_name
}

# job 记录的持久化桶（私有）：容器重建后 job 仍在，store 驱动 oss 的桶名来自这里
resource "alicloud_oss_bucket" "provider" {
  bucket = var.oss_data_bucket
  acl    = "private"

  tags = {
    project     = var.project
    environment = var.environment
  }
}

# 函数计算（FC 3.0）：custom-container 容器镜像，端口与 provider 默认监听一致
resource "alicloud_fcv3_function" "this" {
  function_name   = local.app_name_prefix
  description     = "qtcloud-data 数据云 provider（配方与蓝图 API，档案快照内置镜像）"
  runtime         = "custom-container"
  handler         = "index.handler"
  cpu             = 0.5
  memory_size     = var.fc_memory
  disk_size       = 512
  timeout         = var.fc_timeout
  internet_access = true
  role            = alicloud_ram_role.fc.arn

  custom_container_config {
    image = var.image
    port  = 8080
  }

  environment_variables = {
    QTCLOUD_DATA_ADDR         = ":8080"
    QTCLOUD_DATA_STORE_DRIVER = "oss"
    QTCLOUD_DATA_STORE_PATH   = alicloud_oss_bucket.provider.bucket
    QTCLOUD_DATA_STORE_KEY    = "provider-jobs.json"
    QTCLOUD_DATA_PROFILE_DIR  = "/app/profile"
    QTCLOUD_DATA_CATALOG_DIR  = "/tmp/qtcloud-data/catalog"
    # 交付包读镜像里的档案定稿（与 deploy-studio.yml 导出时同一口径）；
    # /tmp 是临时盘，指过去等于读不到
    QTCLOUD_DATA_DELIVERY_DIR       = "/app/profile"
    QTCLOUD_DATA_PIPELINE_WORK_ROOT = "/tmp/qtcloud-data/work"
    QTCLOUD_OSS_ENDPOINT            = var.oss_endpoint
    QTCLOUD_OSS_ACCESS_KEY_ID       = var.oss_access_key_id
    QTCLOUD_OSS_ACCESS_KEY_SECRET   = var.oss_access_key_secret
  }

  tags = {
    project     = var.project
    environment = var.environment
  }
}

# HTTP 触发器：直连入口（后续经系统级 API 网关统一接入）
resource "alicloud_fcv3_trigger" "http" {
  function_name = alicloud_fcv3_function.this.function_name
  trigger_name  = "http"
  trigger_type  = "http"
  qualifier     = "LATEST"
  trigger_config = jsonencode({
    authType = "anonymous"
    methods  = ["GET", "POST", "PUT", "DELETE", "HEAD", "OPTIONS"]
  })
}
