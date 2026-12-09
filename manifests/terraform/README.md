# qtcloud-data 基础设施

Terraform 管理「量潮数据云」的云上基础设施：

- **OSS 桶** `qtcloud-data-studio`：studio Web 构建产物的部署目标（`deploy-studio.yml` 上传路径）
- **CDN 域名** `data.cloud.quanttide.com`：web 加速，回源到上述 OSS 桶
- **FC 函数** `qtcloud-data-prod`（`fc.tf`）：provider 的 custom-container 部署，镜像推 `provider/*` tag 时由 `deploy-provider.yml` 构建推送并 apply

状态存在 OSS 桶 `quanttide-terraform-state`，key `qtcloud-data/provider.tfstate`。

## 使用

前置要求：`terraform` ≥ 1.5，阿里云 AccessKey（具备 OSS / CDN / FC / RAM 管理权限）。

```bash
cd manifests/terraform
export ALICLOUD_ACCESS_KEY_ID=xxx
export ALICLOUD_ACCESS_KEY_SECRET=xxx

terraform init \
  -backend-config="bucket=quanttide-terraform-state" \
  -backend-config="key=qtcloud-data/provider.tfstate" \
  -backend-config="region=cn-hangzhou"
terraform plan \
  -target=alicloud_ram_role.fc \
  -target=alicloud_ram_role_policy_attachment.fc_vpc \
  -target=alicloud_fcv3_function.this \
  -target=alicloud_fcv3_trigger.http
terraform apply <同上 -target>
```

站点资源（studio 桶 / CDN）建在本状态启用之前，未进 state：`plan` 不带 `-target` 会试图重建它们。只改 provider 时始终带 `-target`，与 `deploy-provider.yml` 保持一致。

## 前置条件

| 项 | 说明 |
|----|------|
| DNS | `data.cloud.quanttide.com` 需 CNAME 到 CDN 分配的地址（当前指向 `*.kunlunaq.com`，无需变更） |
| ICP 备案 | 大陆 CDN 节点要求备案；如未备案，将 `cdn_scope` 设为 `overseas` |
| Secrets | GitHub Actions 部署需要 org 级 secrets `ALIYUN_ACCESS_KEY_ID` / `ALIYUN_ACCESS_KEY_SECRET` / `ALIYUN_ACR_USERNAME` / `ALIYUN_ACR_PASSWORD` / `ALIYUN_ACR_REGISTRY` |
| ACR 仓库 | `quanttide/qtcloud-data-provider` 需由主账号预先创建（PUBLIC）；workflow 不建仓库 |

## 说明

- 桶 ACL 为 `public-read`（CDN 回源需要）；如需收紧为私有桶，请同步配置 CDN「OSS 私有回源」并保持 workflow 上传方式不变
- CDN 与桶的命名/区域与 `.github/workflows/deploy-studio.yml` 保持一致，避免部署失败
