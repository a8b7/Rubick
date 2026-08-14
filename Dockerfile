# ============ 阶段1: 构建前端 ============
FROM node:22-alpine AS frontend-builder

WORKDIR /app/web

# 利用缓存：先复制依赖清单 + pnpm 配置（allowBuilds/supply-chain 策略）
COPY web/package.json web/pnpm-lock.yaml* web/package-lock.json* web/pnpm-workspace.yaml web/.npmrc ./

# 安装依赖（优先 pnpm frozen-lockfile，其次 npm ci）
# pnpm 版本由 web/package.json 的 packageManager 字段固定（corepack 自动匹配）；
# 供应链策略(minimum-release-age)与构建白名单(allowBuilds)分别来自 web/.npmrc 与 web/pnpm-workspace.yaml
RUN if [ -f pnpm-lock.yaml ]; then \
      corepack enable \
      && pnpm install --frozen-lockfile; \
    elif [ -f package-lock.json ]; then \
      npm ci; \
    else \
      npm install; \
    fi

# 复制前端源码并构建
COPY web/ ./
RUN pnpm run build

# ============ 阶段2: 构建后端 ============
FROM golang:1.24-alpine AS backend-builder

RUN apk add --no-cache gcc musl-dev

WORKDIR /app

# 利用缓存：先复制依赖文件
COPY go.mod go.sum ./
RUN go mod download

# 复制后端源码
COPY cmd/ ./cmd/
COPY internal/ ./internal/

# 将前端构建产物复制到 static 目录
COPY --from=frontend-builder /app/web/dist ./internal/static/dist

# 构建后端二进制（CGO 启用，因为 SQLite 依赖）
ARG VERSION=dev
ARG BUILD_TIME=unknown
RUN CGO_ENABLED=1 CGO_CFLAGS="-D_LARGEFILE64_SOURCE" go build \
    -ldflags "-X main.Version=${VERSION} -X main.BuildTime=${BUILD_TIME}" \
    -o /app/bin/rubick ./cmd/server

# ============ 阶段3: 运行镜像 ============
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
