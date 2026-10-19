# Rubick 🐳

<p align="center">
  <img src="https://raw.githubusercontent.com/rubick/rubick/main/assets/logo.png" alt="Rubick Logo" width="120">
</p>

<p align="center">
  <b>现代化的 Docker 容器管理平台</b>
</p>

<p align="center">
  <a href="#功能特性">功能特性</a> •
  <a href="#快速开始">快速开始</a> •
  <a href="#文档">文档</a> •
  <a href="#截图">截图</a>
</p>

---

## 简介

**Rubick** 是一个开源的 Docker 容器管理平台，提供 **macOS 桌面 App**（MyGo native UI，纯 Go 界面、无 WebView）与浏览器 Web UI 两种形态，管理 Docker 主机、容器、镜像、卷、网络和 Docker Compose 项目。支持本地、TCP 和 SSH 多种连接方式，让你能够轻松管理单台或多台 Docker 主机。

> 桌面 App 是当前的主力形态：界面由 `internal/ui`（package appui）以纯 Go 绘制（GPU 渲染），数据经 `internal/service` 直调业务层，不经过 HTTP；浏览器模式（`cmd/server`）保留为远程/多用户部署方案，代码冻结维护。迁移背景与决策见 `docs/plans/2026-10-11-native-ui-migration.md`。

## 功能特性

### 🖥️ 多主机管理
- **本地连接**: 通过 Unix Socket 连接本地 Docker
- **TCP 连接**: 直接连接远程 Docker TCP 端口
- **SSH 隧道**: 通过 SSH 隧道安全连接远程 Docker
- **自动重连**: 连接失效时自动重新建立
- **连接测试**: 支持测试主机连接状态

### 📦 容器管理
- 完整的容器生命周期管理（创建、启动、停止、重启、删除）
- 实时日志查看（WebSocket 流式传输）
- 容器内命令执行（WebSocket 交互式终端）
- 容器资源统计（CPU、内存、网络、磁盘）
- 端口映射、环境变量、卷挂载配置

### 🖼️ 镜像管理
- 镜像列表查看和搜索
- 从 Docker Hub 拉取镜像
- 镜像标签管理
- 镜像删除和清理

### 💾 卷管理
- 卷的创建和删除
- 卷列表查看
- 卷挂载信息展示

### 🌐 网络管理
- 网络列表查看
- 网络创建和删除
- 网络配置详情

### 📝 Docker Compose
- 支持 Content 模式（直接编辑 YAML）
- 支持 Directory 模式（指定服务器目录）
- Compose 项目的创建、部署、启动、停止、重启
- 实时日志查看
- 服务状态查看
- 目录浏览和上传功能

### 🖥️ macOS 桌面 App（native UI）
- 纯 Go 界面（MyGo `package ui`，GPU 绘制），启动即开、内存占用低
- 容器日志流（虚拟列表、跟随尾部、关键字过滤、stderr/级别着色）
- 容器交互式终端（libghostty 终端模拟 ↔ docker exec PTY）
- 容器资源统计（CPU/内存采样折线）
- 镜像拉取/构建/推送（进度弹窗）、镜像仓库凭据管理
- 卷 / 网络 / Compose / 审计全量管理
- 应用菜单集成更新检查（Sparkle 式更新窗口）

### 🔒 安全特性
- AES-256-GCM 加密存储敏感信息
- SSH 密钥和密码认证支持
- 审计日志记录所有操作

## 技术栈

### 桌面 App（UI 层）
| 技术 | 用途 |
|------|------|
| MyGo | 桌面框架（窗口 / native UI / 打包 / 自动更新） |
| package ui | 纯 Go 界面绘制（GPU，无 WebView） |
| libghostty-vt | 终端模拟（terminal 插件，purego 加载，无 cgo） |
| Lucide | 内嵌 SVG 图标 |

### 后端
| 技术 | 版本 | 用途 |
|------|------|------|
| Go | 1.24+ | 核心运行时 |
| Gin | v1.9+ | HTTP Web 框架 |
| GORM | v1.25+ | ORM 数据库操作 |
| SQLite | v1.14+ | 嵌入式数据库 |
| Docker SDK | v28.5+ | Docker 客户端库 |

### 前端
| 技术 | 版本 | 用途 |
|------|------|------|
| Vue | 3.5+ | 渐进式 JS 框架 |
| TypeScript | 5.9+ | 类型安全 |
| Vite | 7.3+ | 构建工具 |
| Tailwind CSS | 4.1+ | 原子化 CSS |
| DaisyUI | 5.5+ | UI 组件库 |
| Pinia | 3.0+ | 状态管理 |

## 快速开始

### 环境要求

- Go 1.24+
- Node.js 20+
- pnpm 9+
- Docker（用于运行时功能）

### 安装步骤

#### 1. 克隆仓库

```bash
git clone https://github.com/yourusername/rubick.git
cd rubick
```

#### 2. 编译前端

```bash
cd web
pnpm install
pnpm build
cd ..
```

#### 3. 编译后端

```bash
make build
```

#### 4. 运行

```bash
./bin/rubick
```

访问 http://localhost:8080 即可使用。

> **注意**：前端页面已预编译并嵌入到 Go 二进制中（位于 `internal/static/dist/`），直接启动后端服务即可访问 Web 界面，无需单独运行前端开发服务器。如需修改前端代码，请参考下方的「开发模式运行」部分。

### Docker 部署

```bash
docker run -d \
  --name rubick \
  -p 8080:8080 \
  -v /var/run/docker.sock:/var/run/docker.sock \
  -v ./data:/app/data \
  rubick:latest
```

### macOS 桌面应用

Rubick 也提供原生 macOS 应用（MyGo 壳 + WKWebView，universal 双架构）：

```bash
# 构建（前端自动构建，输出 build/darwin-universal/Rubick.app 与 DMG）
make app

# 仅构建本机架构（开发快速验证）
make app-arm64
```

- 额外要求：Go 1.27+（App 构建链路）
- 数据目录：`~/Library/Application Support/Rubick/`（与服务端部署的 `./data` 互不影响）
- 首次打开的 Gatekeeper 放行步骤、自动更新前提：见 [macOS 安装指南](docs/install-macos.md)
- 更新签名密钥准备与发版流程：见[更新发布指南](docs/publish-updates.md)

## 文档

- [部署安装指南](docs/install.md) - 详细的安装和配置说明
- [macOS 安装指南](docs/install-macos.md) - 桌面应用安装、放行与数据说明
- [更新发布指南](docs/publish-updates.md) - 桌面应用发版与签名密钥管理
- [用户使用手册](docs/guide.md) - 完整的功能使用指南
- [API 接口文档](docs/api.md) - 后端 API 详细文档

## 截图

<p align="center">
  <img src="docs/screenshots/dashboard.png" alt="Dashboard" width="80%">
</p>

<p align="center">
  <i>主机管理面板</i>
</p>

<p align="center">
  <img src="docs/screenshots/containers.png" alt="Containers" width="80%">
</p>

<p align="center">
  <i>容器列表</i>
</p>

<p align="center">
  <img src="docs/screenshots/terminal.png" alt="Terminal" width="80%">
</p>

<p align="center">
  <i>Web 终端</i>
</p>

## 开发

### 项目结构

```
Rubick/
├── cmd/server/         # 应用程序入口
├── internal/           # 后端代码
│   ├── config/         # 配置管理
│   ├── docker/         # Docker 客户端和服务
│   ├── handler/        # HTTP 处理器
│   ├── model/          # 数据模型
│   └── repository/     # 数据库操作
├── web/                # Vue 3 前端
│   └── src/
│       ├── api/        # API 客户端
│       ├── components/ # 组件
│       ├── views/      # 页面
│       └── stores/     # 状态管理
└── docs/               # 文档
```

### 开发模式运行

```bash
# 后端
go run cmd/server/main.go

# 前端（新终端）
cd web
pnpm dev
```

## 贡献

欢迎提交 Issue 和 Pull Request！

## 许可证

[MIT](LICENSE)

---

<p align="center">
  Made with ❤️ by Rubick Team
</p>
