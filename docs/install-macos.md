# Rubick macOS 安装指南

## 系统要求

| 项目 | 要求 |
|------|------|
| 操作系统 | macOS 12 (Monterey) 及以上 |
| 架构 | Apple Silicon (M 系列) 与 Intel 双架构 universal 包，一份安装包通吃 |
| 依赖 | 无需安装 Docker Desktop 也可启动；管理**本机**容器时需已安装并运行 Docker Desktop 或 OrbStack |

## 安装

1. 下载 `Rubick <版本>.dmg` 并打开。
2. 将 **Rubick** 拖入 **Applications** 文件夹。
3. 从「启动台」或「应用程序」文件夹启动 Rubick。

## 首次打开放行（重要）

Rubick 目前使用 **ad-hoc 签名且未经过 Apple 公证**（Apple Developer 账号未续费，公证在后续计划中），因此 macOS Gatekeeper 会拦截首次启动，提示「无法打开，因为无法验证开发者」或「已损坏」。这是无公证应用的正常现象，按以下任一方式放行即可：

**方式一：右键打开（推荐，图形界面）**

在「应用程序」文件夹中**按住 Control 键点击（或鼠标右键）Rubick → 点「打开」**，在弹出的确认框中再点「打开」。此操作只需一次，之后可正常双击启动。

> 若提示「已损坏，移到废纸篓」，请改用方式二。

**方式二：终端清除隔离标记**

```bash
xattr -cr /Applications/Rubick.app
```

该命令移除 macOS 为网络下载文件打的隔离属性（quarantine），执行后即可直接打开。

## 数据位置

Rubick 的所有数据（数据库、配置、日志）均存放于：

```
~/Library/Application Support/Rubick/
```

**完全卸载**：将 Rubick.app 移入废纸篓后，删除上述目录即可清除全部数据：

```bash
rm -rf ~/Library/Application\ Support/Rubick/
```

## 自动更新

App 内置自动更新（ed25519 清单签名，不依赖 Apple 账号）。更新前提：

- Rubick.app 需位于 **`/Applications` 或 `~/Applications`** 等当前用户可写的位置——若放在下载文件夹或 DMG 内直接运行，将无法应用更新。

## 构建指南（开发者）

**前置要求**

- Go 1.27+（低版本可设 `GOTOOLCHAIN=auto` 自动下载）
- pnpm（前端构建用）
- MyGo CLI：项目已通过 `go.mod` 的 `tool` 指令固定版本，用 `go tool mygo` 调用，无需单独安装

**构建**

```bash
make app          # darwin/universal 双架构（发布用）
make app-arm64    # 仅本机 arm64（开发快速构建）
make app-clean    # 清理 build/ 与 .mygo/
```

前端构建（`pnpm --dir web run build`）由 MyGo 的 `buildCommand` 自动执行，无需手动先跑。

**产物位置**

```
build/darwin-universal/
├── Rubick.app          # 应用包（ad-hoc 签名）
└── Rubick <版本>.dmg   # 分发用磁盘映像
```

版本号来自 `mygo.config.ts` 的 `version` 字段（MyGo 构建时不支持命令行注入），发版时更新该字段即可。

**签名说明**：产物为 ad-hoc 签名（`codesign -dv` 可见 `Signature=adhoc`）。Apple Silicon 对未签名二进制强制要求签名，ad-hoc 满足本机运行；对外分发需用户按上文「首次打开放行」操作。待 Apple Developer 账号续费后，在 `mygo.config.ts` 配置 `signingIdentity` 与 `notarize` 即可升级为公证分发，无需改代码。
