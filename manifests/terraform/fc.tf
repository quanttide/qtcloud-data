# ============================================================
# provider（qtcloud-data 数据云 API）—— 阿里云 FC 3.0 容器部署
#
# 镜像由 .github/workflows/deploy-provider.yml 构建推送，函数本身由该 workflow
# 的 terraform apply 创建（-target 只带本文件里的资源）。
#
# 运行时数据：档案快照打在镜像里（Dockerfile 里拉 profile 仓 → /app/profile），
# 其余可写数据落 /tmp——FC 容器只有 /tmp 可写，实例回收即失（见 gallery
# 「FC 无持久化」条）。job store 与 catalog 都属临时盘，不做持久化承诺。
#
# 环境变量沿用 provider 现状（PORT / JOB_STORE_PATH / CATALOG_DIR / DELIVERY_DIR /
# PROFILE_DIR），与「环境变量前缀 <应用>_」的命名规范不一致，属既有实现，此处不改名。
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
    PORT           = "8080"
    PROFILE_DIR    = "/app/profile"
    JOB_STORE_PATH = "/tmp/qtcloud-data/provider-jobs.json"
    CATALOG_DIR    = "/tmp/qtcloud-data/catalog"
    DELIVERY_DIR   = "/tmp/qtcloud-data/delivery"
    IMAGE_DIGEST   = var.image_digest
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
