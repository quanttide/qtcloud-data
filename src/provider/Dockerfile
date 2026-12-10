# qtcloud-data provider：多阶段构建。
#
# 服务只做资源存取与内容下发，配方与交付数据在运行时从持久层读
# （file 驱动是本地目录、oss 驱动是对象存储，见 internal/store/objects.go）。
# 配方数据用 qtcloud-import 灌进持久层，镜像里不再有档案快照。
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

FROM alpine:3.20

RUN apk add --no-cache ca-certificates && addgroup -S app && adduser -S -G app app

COPY --from=build /out/qtcloud-data-provider /usr/local/bin/qtcloud-data-provider

USER app
EXPOSE 8080

CMD ["/usr/local/bin/qtcloud-data-provider"]
