# ============ 阶段1: 构建后端 ============
FROM golang:1.24-alpine AS backend-builder

RUN apk add --no-cache gcc musl-dev

WORKDIR /app

# 利用缓存：先复制依赖文件
COPY go.mod go.sum ./
RUN go mod download

# 复制后端源码
COPY cmd/ ./cmd/
COPY internal/ ./internal/

# 构建后端二进制（CGO 启用，因为 SQLite 依赖）
ARG VERSION=dev
ARG BUILD_TIME=unknown
RUN CGO_ENABLED=1 CGO_CFLAGS="-D_LARGEFILE64_SOURCE" go build \
    -ldflags "-X main.Version=${VERSION} -X main.BuildTime=${BUILD_TIME}" \
    -o /app/bin/rubick ./cmd/server

# ============ 阶段2: 运行镜像 ============
FROM alpine:3.21

# 运行时依赖：docker-cli（compose 命令执行）、ca-certificates、tzdata
RUN apk add --no-cache \
    ca-certificates \
    docker-cli \
    docker-cli-compose \
    tzdata \
    && cp /usr/share/zoneinfo/Asia/Shanghai /etc/localtime \
    && echo "Asia/Shanghai" > /etc/timezone

WORKDIR /app

# 从构建阶段复制二进制和配置
COPY --from=backend-builder /app/bin/rubick ./rubick
COPY configs/config.yaml ./configs/config.yaml

# 创建数据目录
RUN mkdir -p /app/data

# 环境变量（端口等运行参数可在 compose 中通过 RUBICK_SERVER_* 覆盖）
ENV TZ=Asia/Shanghai \
    RUBICK_SERVER_HOST=0.0.0.0 \
    RUBICK_SERVER_PORT=8081 \
    RUBICK_SERVER_MODE=release

EXPOSE 8081

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
  CMD wget --spider -q http://localhost:8081/api/v1/health || exit 1

ENTRYPOINT ["./rubick"]
