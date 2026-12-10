# 贡献指南

本文件说明参与 provider 开发的流程与约定。

## 数据与持久层

provider 的数据正本在自己的 OSS 桶 `qtcloud-data-provider`，不依赖任何外部资料仓。数据分两层持久化，驱动与连接配置相同（`internal/config`）：

- 数据对象（配方、交付包、catalog）走 `internal/store` 的 `Objects`。生产是 `oss` 驱动，key 即对象键：`recipe/<slug>/<文件>`、`delivery/<包名>.zip`、`delivery/<slug>/<文件>`、`catalog/registry.json`；本地开发是 `file` 驱动，同样的 key 落在 `data/` 目录下。
- job 记录走同一包的 `Store`，`file` / `oss` 两驱动。

「读不到」一律当错误上报，不伪装成空结果——对象存储会失联。本地 `data/` 已被 `.gitignore` 过滤，运行数据不入库；`.quanttide/` 只放元数据与契约，不写运行数据。

## 加配方

加一条配方不改本服务代码。把契约（`contract.json`）、蓝图（`blueprint.json`）、验证声明（`verify.json`）与取数脚本放进一个目录，放入持久层的 `recipe/<slug>/` 即可。`verify.json` 声明取数入口 `collect` 与判定参数 `window` / `source`，执行前该目录会被铺到临时目录运行脚本，跑完即清。

## 开发与提交

改动完成后在本目录依次跑 `gofmt -l .`、`go vet ./...`、`go test ./...`，三者干净再提交。提交信息按仓库 `.gitmessage` 格式：`type(scope): 描述`，祈使句、不加句号。

catalog 的 `registry.json` 字段与 CLI 的 `catalog add --recipe` 共用同一份口径，改字段两边一起改。

## 发布

发布走 `qtcloud-devops release` 流程，版本号是 `vX.Y.Z` 形式的 tag（预发布带 `-alpha.N` / `-beta.N` 后缀）：

1. 改 `internal/provider/version.go` 的 `Version`，在 `CHANGELOG.md` 写对应版本条目，提交推送。
2. `qtcloud-devops release audit --scope provider` 全绿。
3. `qtcloud-devops release publish -v provider/vX.Y.Z --dry-run` 预览，确认后去掉 `--dry-run` 加 `-y` 执行。
4. tag 推送触发 Deploy Provider，等 CI 绿即上线。

tag 一旦推送不可移动；`version.go`、`CHANGELOG.md` 条目、tag 三者必须一致，CI 与审计都会核对。

迁移、导入、导出一类的辅助命令不在本服务自建：确有需要先提议，命令归 CLI，通过 skill 使用。
