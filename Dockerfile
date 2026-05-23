# ============ 阶段1: 构建前端 ============
FROM node:22-alpine AS frontend-builder

WORKDIR /app/web

# 利用缓存：先复制依赖文件
COPY web/package.json web/pnpm-lock.yaml* web/package-lock.json* ./

# 安装依赖（优先 pnpm，其次 npm）
RUN if [ -f pnpm-lock.yaml ]; then \
      corepack enable \
      && printf 'allowBuilds:\n  esbuild: true\n' > pnpm-workspace.yaml \
      && pnpm install --frozen-lockfile; \
    elif [ -f package-lock.json ]; then \
      npm ci; \
    else \
      npm install; \
    fi

# 复制前端源码并构建
COPY web/ ./
RUN npm run build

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

# 安装运行时依赖：docker-cli（用于 compose 命令执行）、ca-certificates、tzdata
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

# 环境变量
ENV TZ=Asia/Shanghai

EXPOSE 8080

ENTRYPOINT ["./rubick"]
