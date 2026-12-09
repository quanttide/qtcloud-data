# qtcloud-data provider：多阶段构建。
#
# 服务只做资源存取与内容下发，配方清单在运行时从档案目录读（QTCLOUD_DATA_PROFILE_DIR，
# 见 internal/recipeverify/spec.go）。档案正本在 quanttide-profile-of-data-engineering 仓，
# 构建期拉一份打进镜像：改配方 = 重发一版，不在容器里拉。
#
# 持久化靠 store 驱动：生产 FC 用 oss（桶 = <应用>-provider），容器内只有 /tmp 可写，
# 其余临时数据落 /tmp（见 manifests/terraform/fc.tf 的环境变量）。

FROM golang:1.26-alpine AS build

WORKDIR /src

ARG GOPROXY=https://goproxy.cn,direct
ENV GOPROXY=${GOPROXY}

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/qtcloud-data-provider ./cmd/qtcloud-provider

# 档案快照：只读拉正本，随镜像走
FROM alpine:3.20 AS profile

RUN apk add --no-cache git

ARG PROFILE_REPO=https://github.com/quanttide/quanttide-profile-of-data-engineering.git
RUN git clone --depth 1 "${PROFILE_REPO}" /profile

FROM alpine:3.20

RUN apk add --no-cache ca-certificates && addgroup -S app && adduser -S -G app app

COPY --from=build /out/qtcloud-data-provider /usr/local/bin/qtcloud-data-provider
COPY --from=profile /profile /app/profile

USER app
EXPOSE 8080

CMD ["/usr/local/bin/qtcloud-data-provider"]
