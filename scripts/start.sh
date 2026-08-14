#!/usr/bin/env bash
# =============================================================
# Rubick 固定化启动脚本
#
# 设计原则（portless）：
#   - 端口/主机/模式一律从环境变量读取（RUBICK_SERVER_*），
#     脚本内不硬编码端口，未设置时使用 configs/config.yaml 的默认值。
#   - 支持本地二进制、开发模式(go run)、Docker 三种启动方式。
#
# 常用用法：
#   ./scripts/start.sh                 # 构建(如需要)并启动本地二进制
#   ./scripts/start.sh --dev           # go run 开发模式
#   ./scripts/start.sh --docker        # docker compose 构建并启动
#   ./scripts/start.sh --build         # 强制重新构建后再启动
#   RUBICK_SERVER_PORT=9000 ./scripts/start.sh   # 指定端口
#   RUBICK_SERVER_HOST=127.0.0.1 ./scripts/start.sh
# =============================================================
set -euo pipefail

# 项目根目录（脚本所在目录的上一级）
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

# ---------- 参数解析 ----------
MODE="binary"   # binary | dev | docker
FORCE_BUILD=0

for arg in "$@"; do
  case "$arg" in
    --dev)    MODE="dev" ;;
    --docker) MODE="docker" ;;
    --build)  FORCE_BUILD=1 ;;
    -h|--help)
      grep '^#' "$0" | sed 's/^# \{0,1\}//' | head -n 30
      exit 0
      ;;
    *)
      echo "未知参数: $arg (可用: --dev / --docker / --build)" >&2
      exit 1
      ;;
  esac
done

# ---------- Docker 模式 ----------
if [ "$MODE" = "docker" ]; then
  echo "==> 通过 docker compose 启动 Rubick ..."
  if [ "$FORCE_BUILD" = "1" ]; then
    docker compose build
  fi
  docker compose up -d
  echo "==> 容器已启动。查看状态: docker compose ps"
  echo "==> 查看日志: docker compose logs -f rubick"
  exit 0
fi

# ---------- 本地模式：读取端口/主机（portless：来自环境变量） ----------
SERVER_HOST="${RUBICK_SERVER_HOST:-0.0.0.0}"
SERVER_PORT="${RUBICK_SERVER_PORT:-8081}"
SERVER_MODE="${RUBICK_SERVER_MODE:-debug}"

# 端口校验
if ! [[ "$SERVER_PORT" =~ ^[0-9]+$ ]] || [ "$SERVER_PORT" -lt 1 ] || [ "$SERVER_PORT" -gt 65535 ]; then
  echo "无效端口: RUBICK_SERVER_PORT=$SERVER_PORT" >&2
  exit 1
fi

# ---------- 端口占用检查 ----------
if lsof -iTCP:"$SERVER_PORT" -sTCP:LISTEN >/dev/null 2>&1; then
  echo "端口 $SERVER_PORT 已被占用，请先释放或通过 RUBICK_SERVER_PORT 指定其他端口。" >&2
  echo "占用进程:" >&2
  lsof -iTCP:"$SERVER_PORT" -sTCP:LISTEN >&2
  exit 1
fi

# ---------- 构建（如需要） ----------
build_binary() {
  echo "==> 构建后端二进制 (CGO_ENABLED=1) ..."
  CGO_ENABLED=1 go build -o bin/rubick ./cmd/server
}

if [ "$MODE" = "dev" ]; then
  echo "==> 开发模式: go run ./cmd/server (端口 $SERVER_PORT) ..."
  exec env \
    RUBICK_SERVER_HOST="$SERVER_HOST" \
    RUBICK_SERVER_PORT="$SERVER_PORT" \
    RUBICK_SERVER_MODE="$SERVER_MODE" \
    go run ./cmd/server
fi

if [ ! -x bin/rubick ] || [ "$FORCE_BUILD" = "1" ]; then
  build_binary
fi

# ---------- 启动 ----------
echo "=================================================="
echo "  Rubick 启动参数"
echo "    监听地址 : $SERVER_HOST:$SERVER_PORT"
echo "    运行模式 : $SERVER_MODE"
echo "    访问地址 : http://localhost:$SERVER_PORT"
echo "    健康检查 : http://localhost:$SERVER_PORT/api/v1/health"
echo "=================================================="

# 启动二进制，透传 SIGINT/SIGTERM 实现优雅退出
exec env \
  RUBICK_SERVER_HOST="$SERVER_HOST" \
  RUBICK_SERVER_PORT="$SERVER_PORT" \
  RUBICK_SERVER_MODE="$SERVER_MODE" \
  ./bin/rubick
