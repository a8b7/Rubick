# 部署安装指南

本文档详细介绍 Rubick API 服务（`cmd/server`）的安装部署方法。

> Rubick 的主力形态是 **macOS 桌面 App**（native UI），其安装说明见 [macOS 安装指南](install-macos.md)。
> API 服务面向远程/多用户部署场景，只提供纯 API，不含 Web 界面。

## 目录

- [环境要求](#环境要求)
- [源码编译安装](#源码编译安装)
- [Docker 部署](#docker-部署)
- [配置文件说明](#配置文件说明)
- [常见问题](#常见问题)

## 环境要求

### 必需依赖

| 依赖 | 版本 | 说明 |
|------|------|------|
| Go | 1.24+ | 编译运行 |
| Docker | 任意 | 被管理的 Docker 服务 |

### 可选依赖

- Make（用于使用 Makefile 命令）
- Git（用于克隆源码）

## 源码编译安装

### 1. 安装依赖

#### macOS

```bash
# 使用 Homebrew
brew install go

# 验证安装
go version
```

#### Ubuntu/Debian

```bash
# 安装 Go
wget https://go.dev/dl/go1.24.0.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.24.0.linux-amd64.tar.gz
export PATH=$PATH:/usr/local/go/bin
```

#### CentOS/RHEL

```bash
sudo yum install golang
```

### 2. 获取源码

```bash
git clone https://github.com/yourusername/rubick.git
cd rubick
```

### 3. 编译

#### 使用 Makefile（推荐）

```bash
make build
```

#### 手动编译

```bash
# 设置版本信息
VERSION=$(git describe --tags --always --dirty)
BUILD_TIME=$(date -u '+%Y-%m-%d_%H:%M:%S')

# 编译
go build -ldflags "-X main.Version=$VERSION -X main.BuildTime=$BUILD_TIME" \
  -o bin/rubick ./cmd/server
```

编译后的二进制文件位于 `bin/rubick`。

### 4. 运行

#### 直接运行

```bash
./bin/rubick
```

默认监听 `0.0.0.0:8081`，健康检查 `http://localhost:8081/api/v1/health`。

#### 指定配置文件

```bash
./bin/rubick -config /path/to/config.yaml
```

#### 后台运行

```bash
# 使用 nohup
nohup ./bin/rubick > rubick.log 2>&1 &

# 或使用 systemd（推荐生产环境），见下文「系统服务配置」
```

## Docker 部署

### 使用 Docker Compose（推荐）

项目根目录已提供 `docker-compose.yml`：

```bash
docker compose up -d
```

### 自行构建镜像

```bash
# 构建镜像
docker build -t rubick:latest .

# 运行
docker run -d \
  --name rubick \
  --restart unless-stopped \
  -p 8081:8081 \
  -v /var/run/docker.sock:/var/run/docker.sock \
  -v $(pwd)/data:/app/data \
  rubick:latest
```

## 配置文件说明

### 默认配置

Rubick 使用 YAML 格式的配置文件，默认路径为 `configs/config.yaml`。

```yaml
server:
  port: 8081                    # HTTP 服务端口
  host: "0.0.0.0"              # 监听地址
  mode: "release"              # 运行模式: debug/release

database:
  path: "data/rubick.db"       # SQLite 数据库路径
  max_open_conns: 10           # 最大连接数
  max_idle_conns: 5            # 最大空闲连接数

log:
  level: "info"                # 日志级别: debug/info/warn/error
  format: "json"               # 日志格式: json/text
  output: "stdout"             # 日志输出: stdout/file
  file_path: "logs/rubick.log" # 日志文件路径（当 output=file 时）

security:
  encryption_key: ""           # AES 加密密钥（留空则自动生成）
  session_timeout: 3600        # 会话超时时间（秒）

docker:
  default_timeout: 30          # Docker 操作默认超时（秒）
  max_log_lines: 1000          # 最大日志行数
```

### 环境变量覆盖

所有配置项都支持通过环境变量覆盖，格式为 `RUBICK_大写路径`：

```bash
# 覆盖服务器端口
export RUBICK_SERVER_PORT=3000

# 覆盖数据库路径
export RUBICK_DATABASE_PATH=/custom/path/rubick.db

# 覆盖日志级别
export RUBICK_LOG_LEVEL=debug
```

### 配置优先级

配置加载优先级（从高到低）：

1. 环境变量
2. 命令行参数（`-config` 指定的配置文件）
3. 默认配置文件（`configs/config.yaml`）
4. 内置默认值

## 数据库初始化

Rubick 使用 SQLite 数据库，首次启动时会自动创建数据库文件并执行迁移。

### 数据目录结构

```
data/
├── rubick.db           # 主数据库文件
├── rubick.db-shm       # SQLite 共享内存文件
└── rubick.db-wal       # SQLite 预写日志文件
```

### 备份数据库

```bash
# 停止服务后复制
cp data/rubick.db data/rubick.db.backup.$(date +%Y%m%d)

# 或使用 SQLite 备份
sqlite3 data/rubick.db ".backup 'data/rubick.db.backup'"
```

## 常见问题

### 编译失败

**问题**: `go build` 报错

**解决**:
```bash
# 更新依赖
go mod tidy
go mod download

# 重新编译
make build
```

### 无法连接 Docker

**问题**: 添加主机时提示连接失败

**解决**:
1. 检查 Docker 是否运行：
   ```bash
   docker ps
   ```

2. 检查权限（Linux）：
   ```bash
   # 将当前用户加入 docker 组
   sudo usermod -aG docker $USER
   # 重新登录生效
   ```

3. 检查远程 Docker TCP 端口是否开放

4. 检查 SSH 连接配置是否正确

### 端口被占用

**问题**: 启动时提示 `bind: address already in use`

**解决**:
```bash
# 查找占用端口的进程
lsof -i :8081

# 或更换端口
export RUBICK_SERVER_PORT=3000
./bin/rubick
```

### WebSocket 连接失败

**问题**: 日志和终端无法实时更新

**解决**:
1. 检查防火墙是否放行 WebSocket
2. 检查反向代理配置（如使用 Nginx）：
   ```nginx
   location /api/v1/ws {
       proxy_pass http://localhost:8081;
       proxy_http_version 1.1;
       proxy_set_header Upgrade $http_upgrade;
       proxy_set_header Connection "upgrade";
   }
   ```

## 系统服务配置

### systemd 服务（Linux）

创建 `/etc/systemd/system/rubick.service`:

```ini
[Unit]
Description=Rubick Docker Manager
After=network.target

[Service]
Type=simple
User=rubick
Group=rubick
WorkingDirectory=/opt/rubick
ExecStart=/opt/rubick/bin/rubick
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
```

启用服务：

```bash
sudo systemctl daemon-reload
sudo systemctl enable rubick
sudo systemctl start rubick
sudo systemctl status rubick
```

## 升级

### 源码升级

```bash
# 拉取最新代码
git pull origin main

# 重新编译
make build

# 重启服务
sudo systemctl restart rubick
```

### Docker 升级

```bash
# 拉取最新镜像
docker pull rubick:latest

# 重启容器
docker compose down
docker compose up -d
```
