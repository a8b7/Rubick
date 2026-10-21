# Rubick 🐳

<p align="center">
  <img src="resources/icon.png" alt="Rubick Logo" width="120">
</p>

<p align="center">
  <b>现代化的 Docker 容器管理平台（纯 Go）</b>
</p>

<p align="center">
  <a href="#功能特性">功能特性</a> •
  <a href="#快速开始">快速开始</a> •
  <a href="#文档">文档</a>
</p>

---

## 简介

**Rubick** 是一个纯 Go 的 Docker 容器管理平台，提供 **macOS 桌面 App**（MyGo native UI，界面由 `internal/ui` 以纯 Go 绘制，GPU 渲染、无 WebView、无任何 Web 前端），管理 Docker 主机、容器、镜像、卷、网络和 Docker Compose 项目。支持本地、TCP 和 SSH 多种连接方式，让你能够轻松管理单台或多台 Docker 主机。

另附一个可选的纯 API 服务（`cmd/server`），供远程/多用户场景调用同一套业务层；项目内不含 Web 前端。

## 功能特性

### 🖥️ 多主机管理
- **本地连接**: 通过 Unix Socket 连接本地 Docker
- **TCP 连接**: 直接连接远程 Docker TCP 端口
- **SSH 隧道**: 通过 SSH 隧道安全连接远程 Docker
- **自动重连**: 连接失效时自动重新建立
- **连接测试**: 支持测试主机连接状态

### 📦 容器管理
- 完整的容器生命周期管理（创建、启动、停止、重启、删除）
- 实时日志查看（流式传输、虚拟列表、关键字过滤）
- 容器内命令执行（libghostty 终端模拟 ↔ docker exec PTY）
- 容器资源统计（CPU、内存、网络、磁盘）
- 端口映射、环境变量、卷挂载配置

### 🖼️ 镜像管理
- 镜像列表查看和搜索
- 从 Docker Hub 拉取镜像
- 镜像构建 / 推送 / 标签管理
- Registry 凭据管理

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
- 侧栏资源树（主机 / 容器按 Compose 项目分组）
- 容器日志流（跟随尾部、关键字过滤、stderr/级别着色）
- 容器交互式终端
- 容器资源统计（CPU/内存采样折线）
- 镜像拉取/构建/推送（进度弹窗）、容器文件管理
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
| Gin | v1.9+ | HTTP 框架（API 服务） |
| GORM | v1.25+ | ORM 数据库操作 |
| SQLite | v1.14+ | 嵌入式数据库 |
| Docker SDK | v28.5+ | Docker 客户端库 |

## 快速开始

### 环境要求

- Go 1.24+
- Docker（用于运行时功能）

### macOS 桌面 App（推荐）

```bash
# 构建 universal 双架构 App + DMG（输出 build/darwin-universal/Rubick.app）
make app

# 仅构建本机架构（开发快速验证）
make app-arm64
```

- 数据目录：`~/Library/Application Support/Rubick/`
- 首次打开的 Gatekeeper 放行步骤、自动更新前提：见 [macOS 安装指南](docs/install-macos.md)
- 更新签名密钥准备与发版流程：见[更新发布指南](docs/publish-updates.md)

### API 服务（远程/多用户部署）

```bash
make build
./bin/rubick
```

默认监听 `0.0.0.0:8081`，健康检查 `http://localhost:8081/api/v1/health`。详细部署方式见[部署安装指南](docs/install.md)。

## 文档

- [部署安装指南](docs/install.md) - API 服务的安装和配置说明
- [macOS 安装指南](docs/install-macos.md) - 桌面应用安装、放行与数据说明
- [更新发布指南](docs/publish-updates.md) - 桌面应用发版与签名密钥管理
- [API 接口文档](docs/api.md) - API 服务详细文档

## 开发

### 项目结构

```
Rubick/
├── cmd/
│   ├── desktop/        # macOS 桌面 App 入口（MyGo native UI）
│   └── server/         # 纯 API 服务入口（远程部署）
├── internal/
│   ├── ui/             # native UI 视图层（纯 Go，直调 service 层）
│   ├── service/        # 业务服务层（桌面 App 与 API 共用）
│   ├── handler/        # HTTP 处理器（API 服务）
│   ├── docker/         # Docker 客户端和服务
│   ├── config/         # 配置管理
│   ├── crypto/         # 敏感字段 AES 加密
│   ├── database/       # SQLite 初始化
│   ├── model/          # 数据模型
│   └── repository/     # 数据库操作
├── resources/          # App 图标等打包资源
├── mygo.config.ts      # MyGo 桌面应用构建配置
└── docs/               # 文档
```

### 开发模式运行

```bash
# 桌面 App（开发构建，仅本机架构）
make app-arm64

# API 服务（开发模式）
make run
```

## 贡献

欢迎提交 Issue 和 Pull Request！

## 许可证

[MIT](LICENSE)

---

<p align="center">
  Made with ❤️ by Rubick Team
</p>
