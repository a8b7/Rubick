.PHONY: all build run start clean test deps frontend-build build-full docker-build docker-up docker-down docker-logs app app-arm64 app-clean

APP_NAME := rubick
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME := $(shell date -u '+%Y-%m-%d_%H:%M:%S')
LDFLAGS := -ldflags "-X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME)"

# macOS App 版本：mygo build 不支持 -version 注入，版本号由 mygo.config.ts 的
# version 字段在构建时链接进 App（Info.plist / DMG 文件名）。
# TODO(发版): 发版时手动更新 mygo.config.ts 的 version 字段，此处仅读取用于展示。
APP_VERSION := $(shell sed -n 's/.*version: *"\([^"]*\)".*/\1/p' mygo.config.ts | head -1)

all: build

build:
	CGO_ENABLED=1 go build $(LDFLAGS) -o bin/$(APP_NAME) ./cmd/server

run:
	CGO_ENABLED=1 go run ./cmd/server

# 固定化启动（端口等参数通过 RUBICK_SERVER_* 环境变量注入，见 scripts/start.sh）
# 用法: make start | make start ARGS="--dev" | make start ARGS="--docker"
start:
	./scripts/start.sh $(ARGS)

clean:
	rm -rf bin/
	go clean

test:
	go test -v ./...

deps:
	go mod download
	go mod tidy

# 前端构建
frontend-build:
	cd web && npm install && npm run build
	rm -rf internal/static/dist
	cp -r web/dist internal/static/

# 完整构建（包含前端）
build-full: frontend-build build

# Docker 构建
docker-build:
	docker compose build --build-arg VERSION=$(VERSION) --build-arg BUILD_TIME=$(BUILD_TIME)

# Docker 启动（后台运行）
docker-up: docker-build
	docker compose up -d

# Docker 停止
docker-down:
	docker compose down

# Docker 查看日志
docker-logs:
	docker compose logs -f

# macOS App 打包（universal 双架构）：前端构建由 mygo buildCommand 自动执行，
# CGO_ENABLED=0 为 MyGo 默认；产物在 build/（.app + DMG），ad-hoc 签名
# 用法: make app | make app-arm64（仅本机架构，开发快速构建）
app:
	@echo "==> Building Rubick.app $(APP_VERSION) (darwin/universal)"
	go tool mygo build -platform darwin/universal
	@echo "==> 产物: build/darwin-universal/Rubick.app"

app-arm64:
	@echo "==> Building Rubick.app $(APP_VERSION) (darwin/arm64)"
	go tool mygo build -platform darwin/arm64
	@echo "==> 产物: build/darwin-arm64/Rubick.app"

# 清理 macOS App 构建产物（build/ 为 mygo 输出目录，.mygo/ 为其工作目录）
app-clean:
	rm -rf build/ .mygo/
