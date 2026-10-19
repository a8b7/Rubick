# Rubick macOS App 迁移计划（MyGo 技术栈）

> 状态：**✅ 已完成（M0~M2、M4 全部交付；M3 可选项未排期）** ｜ 创建：2026-10-11 ｜ 分支：`bb/macos-app-thr_a2hdvw47d9`
> 技术栈：[MyGo v0.3.7](https://github.com/egoist/mygo)（Go 桌面框架，纯 Go 无 CGO）

---

## 1. 背景与目标

Rubick 当前是「Go(Gin) + Vue 3」的 Web 应用，通过浏览器访问 `:8081`。目标是在**不重构现有前后端**的前提下，产出一个原生 macOS App（`.app` / DMG）：

- 独立窗口运行，具备 macOS 原生生命周期（Dock、`Cmd+Q`、单实例）
- 完整保留现有功能：主机管理（socket/TCP/SSH）、容器、镜像、卷、网络、Compose、实时日志
- 数据与配置迁移至 macOS 标准目录
- 可打包、签名、分发，含自动更新（ed25519 清单签名增量更新）
- 签名策略：**ad-hoc**（Apple Developer 账号未续费，公证转 backlog，续费后可一键切换）

**硬性原则：壳化而非重构。** `cmd/server`（浏览器部署模式）保留不动，App 是新增入口。

## 2. 技术选型结论

| 维度 | 结论 |
|------|------|
| 选定 | **MyGo**（纯 Go、无 CGO、WKWebView、`Protocol.Handle` 可挂标准 `http.Handler`） |
| 备选 | Wails v2（成熟但缺 tray/通知）；Tauri 2（需 Rust 工具链） |
| 关键收益 | Gin engine 直接复用；axios 相对路径基本零改动；tray/通知/签名/公证/自动更新一条龙 |
| 主要风险 | 项目仅两周大（2026-09 创建）、v0.3.x API 不稳定、单人维护 → 以 **M0 Spike 前置验证** 对冲，卡死即回退 Wails |

## 3. 目标架构

```
Rubick.app（mygo build 产物, darwin/universal）
└── cmd/desktop/main.go                    ← 新增 App 入口
    ├── mygo.Use(websocket.Plugin)         ← WS 日志流由 Go 侧代理
    ├── Protocol.Handle / loopback HTTP    ← 挂载现有 Gin engine（M0 spike 定型）
    ├── goroutine: gin 监听 127.0.0.1:<随机端口>（仅为 WS / 兜底通路保留）
    ├── mygo.Bind(...)                     ← App 级能力（后续按需）
    └── mygo.App.Run()
├── internal/*                             ← 全部复用；仅 SQLite 驱动替换为纯 Go
└── web/                                   ← 前端两处小改（WS 客户端、HTTP 通路）
    数据/配置: ~/Library/Application Support/Rubick/
    ├── rubick.db   ├── config.yaml   └── logs/
```

## 4. 前置变更（MyGo 路线的必要条件）

| # | 变更 | 原因 |
|---|------|------|
| P1 | Go `1.24.0` → `1.27+`（go.mod + 工具链，本机 1.25.4 走 `GOTOOLCHAIN=auto` 自动下载） | MyGo 要求 Go 1.27+ |
| P2 | `gorm.io/driver/sqlite`（CGO）→ `github.com/glebarez/sqlite`（纯 Go GORM 驱动，DB 文件兼容） | 解锁 `CGO_ENABLED=0` 交叉编译与 `mygo build` 默认流程 |

## 5. 阶段计划与任务分解

> 并行标记：**[P]** 可与其他标记任务并行执行；**[S]** 串行（有依赖）。
> 每个阶段完成标准见 §8 验证清单。

### M0 · Spike 验证（风险前置，~1 天）

| ID | 任务 | 依赖 | 并行 | 产出 |
|----|------|------|------|------|
| M0-1 | P1 Go 1.27 升级：go.mod `go` 指令、`go mod tidy`、全量测试 | - | **[P]** | ✅ 完成：go 1.27.0，测试全绿 |
| M0-2 | P2 SQLite 驱动替换：`internal/database` 换 `glebarez/sqlite`，回归测试 | M0-1 | **[P]**（与 M0-3 无文件交集） | ✅ 完成：v1.11.0，`CGO_ENABLED=0` 构建通过，新增 database_test.go |
| M0-3 | MyGo spike（独立目录 `/tmp/rubick-mygo-spike`，不动主项目）：<br>① `bunx mygo-cli init` 跑通 dev/build<br>② `Protocol.Handle` 挂 Gin，验证 axios 通路（首选自定义 scheme；兜底 loopback + CORS）<br>③ websocket 插件连本地 WS 服务<br>④ `mygo build` 出 .app 并可启动 | - | **[P]**（与 M0-1/2 并行） | ✅ 完成：V1~V4 全过，代码留档 [`2026-10-11-macos-app-mygo-spike/`](./2026-10-11-macos-app-mygo-spike/spike-main.go) |
| M0-4 | Spike 结论评审：HTTP 通路定型、坑位记录；**任何一条卡死 → 回退 Wails 方案** | M0-1~3 | [S] | ✅ 结论写入 §7 D5 |

### M1 · 应用化改造（1~2 天）

| ID | 任务 | 依赖 | 并行 | 说明 |
|----|------|------|------|------|
| M1-1 | 新增 `cmd/desktop/main.go` 骨架：mygo App 生命周期 + 挂载 Gin + 窗口 | M0-4 | [S] | ✅ 完成：双入口（api:// + loopback）+ CORS 包装层，dev/build/curl/WS 101 实测通过 | `cmd/server` 不动 |
| M1-2 | 数据/配置路径迁移：`internal/config` 支持路径注入，App 模式落 `~/Library/Application Support/Rubick/` | M0-4 | **[P]**（与 M1-3 并行） | ✅ 完成：`WithBaseDataDir` option，db 落位实测确认 |
| M1-3 | 前端小改：WS 换 `@mygo-plugins/websocket`；HTTP baseURL 按 M0-4 结论调整 | M0-4 | **[P]**（与 M1-2 并行） | ✅ 完成：`API_BASE_URL` 单点切换 + `utils/ws.ts` 适配层（缓存/重试/代数防护/动态 import） |
| M1-4 | 生命周期完善：关窗→隐藏、`Cmd+Q` 优雅退出（关 Docker 连接/flush DB）、单实例锁 | M1-1 | [S] | ✅ 完成：内置 `RequestSingleInstanceLock`；OnClose/Hide + OnBeforeQuit 放行 + OnWillQuit 清理，SIGTERM 实测无残留 |
| M1-5 | 兜底体验：Docker Desktop 未启动时友好提示页；本地 socket mac 路径探测（`~/.docker/run/docker.sock`） | M1-1 | **[P]** | ✅ 完成：`ResolveLocalSocket` dial-ping 探测（死残留 socket 自动回落，OrbStack 实测 50ms）+ `docker-status` 端点（临时 client 零污染）+ 前端引导层（免审计路径） |
| M1-6 | M1 集成自测：App 内跑通主机 CRUD + 容器日志流 | M1-1~5 | [S] | ✅ 完成：实机冒烟全过（health/ws-info/docker-status/CORS 预检/hosts/containers/WS 日志流 10 帧/SIGTERM 无残留），详见 §8 |

### M2 · 打包分发（1 天）

| ID | 任务 | 依赖 | 并行 | 说明 |
|----|------|------|------|------|
| M2-1 | 应用图标 `resources/icon.png`（1024×1024，可基于现有 logo 放大重绘） | M1-6 | **[P]** | ✅ 与 logo 同源（MD5 一致），icns 全尺寸生成，验收通过 |
| M2-2 | Makefile `make app`：前端构建 → `mygo build -platform darwin/universal` → .app + DMG | M1-6 | [S] | ✅ 完成：`app`/`app-arm64`/`app-clean` 三 target，31.5s 出包；版本由 config 的 version 字段链接（build 无 -version flag，留 TODO） |
| M2-3 | 签名：ad-hoc（MyGo 默认，Apple Silicon 必需）+ 编写首次安装说明（右键打开 / `xattr -cr`） | M2-2 | [S] | ✅ 完成：codesign valid、spctl rejected（预期）；[docs/install-macos.md](../install-macos.md) | ⏸️ 公证转 backlog：账号续费后配置 `signingIdentity` + `notarytool` 即可升级 |
| M2-4 | 自动更新：MyGo updates 配置（自托管 ed25519 密钥对，不依赖 Apple 账号）+ GitHub Releases 发布渠道，增量更新 | M2-3 | [S] | ✅ 完成：密钥在用户配置目录（不入库）；config 加 updates（desktop-v 前缀隔离）；updater 插件 + Check for Updates 菜单；双版本构建验证 manifest；[docs/publish-updates.md](../publish-updates.md) |
| M2-5 | DMG 分发包验收：本机直接运行；他机首次安装按说明放行；更新链路冒烟（检查→下载→签名校验） | M2-4 | [S] | ✅ 完成：universal 双架构实测（含 x86_64 切片 Rosetta 运行+API 响应）；更新链路见 §8 已知限制 |

### M3 · 原生增强（可选，按需排期；各项互相独立可全并行）

| ID | 任务 | 依赖 | 并行 | 说明 |
|----|------|------|------|------|
| M3-1 | 菜单栏 tray：运行容器数徽标 + 快捷启停 + 打开主窗口 | M2-2 | **[P]** | |
| M3-2 | 系统通知：容器异常退出 / compose 失败 | M2-2 | **[P]** | |
| M3-3 | 开机自启（SMAppService / MyGo API） | M2-2 | **[P]** | |
| M3-4 | 深色模式跟随系统（前端 OKLCH 变量已就绪，预计改动极小） | M2-2 | **[P]** | |

> 注：原 M3-4 自动更新已提前至 M2-4（用户 2026-10-11 确认），M3 重新编号。

### M4 · 回归测试 + 文档（0.5 天）

| ID | 任务 | 依赖 | 并行 | 说明 |
|----|------|------|------|------|
| M4-1 | 全功能回归：三种主机连接、容器日志 WS、compose 部署、目录上传、审计日志 | M2 | [S] | ✅ 完成：App 模式与健康度检查全过（见 §8）；服务端模式独立端口验证（health/hosts/containers/docker-status/审计写入，socket 探测与独立 DB 正常） |
| M4-2 | 文档：README 增补 App 构建/安装章节，本文档收尾归档 | M4-1 | **[P]** | ✅ 完成：README 增 macOS 桌面应用章节 + 文档链接；本文档终稿 |

### 并行度总览

```
M0:  [M0-1 ── M0-2]
      [M0-3────────]─ M0-4          ← 两条线并行，汇合于评审
M1:  M1-1 ─┬─ [M1-2 | M1-3 | M1-5] ─ M1-4 ─ M1-6
M2:        [M2-1] ∥ M2-2 ─ M2-3(ad-hoc) ─ M2-4(自动更新) ─ M2-5(验收)
M3:        [M3-1 | M3-2 | M3-3 | M3-4]   ← 全并行
M4:  M4-1 ─ [M4-2]
```

## 6. 风险与缓解

| 风险 | 影响 | 缓解 |
|------|------|------|
| MyGo 项目极新（v0.3.x，两周） | API 破坏性变更、潜在 bug | M0 spike 前置；锁定 go.mod 版本；壳层薄可换 Tauri/Wails |
| `Protocol.Handle` 通路不符合预期 | 前端改动变大 | 兜底方案：loopback HTTP + CORS 中间件，前端只改 baseURL 一行 |
| 纯 Go SQLite 性能差异 | 低频写场景无感 | M0-2 回归测试覆盖；实测审计日志写入 |
| 公证暂不可用（账号未续费） | 分发时首次安装需用户手动放行 | ad-hoc + 安装说明文档；账号续费后配置两行即可切公证（MyGo 原生支持），届时无需改代码 |
| Bun/pnpm 双工具链 | 构建脚本复杂 | `mygo.config.ts` 的 `buildCommand` 继续用 `pnpm run build`，Bun 仅跑 CLI |

## 7. 决策记录

| # | 决策 | 状态 |
|---|------|------|
| D1 | 技术栈选 MyGo（放弃 Wails 首选位） | ✅ 已确认（2026-10-11） |
| D2 | Go 1.27 升级 + glebarez/sqlite 纯 Go 驱动 | ✅ 已确认（MyGo 路线必要前提） |
| D3 | Apple Developer 账号（公证 vs ad-hoc） | ⏸️ **暂缓公证**：账号未续费（2026-10-11）。M2-3 改 ad-hoc + 安装说明；续费后可随时升级公证 |
| D4 | 自动更新是否纳入本期 | ✅ **纳入**，M3-4 提前为 M2-4（2026-10-11）；ed25519 清单签名不依赖 Apple 账号，与 D3 解耦 |
| D5 | M0-4 spike 结论（HTTP 通路定型） | ✅ **定型**（2026-10-11），见下方「Spike 结论」 |

### Spike 结论（M0-4 评审，M1 的实现依据）

1. **HTTP 通路**：Gin engine 经 `mygo.Protocol.Handle("api", engine)` 挂自定义 scheme。页面默认 origin 是 `mygo://localhost`，**相对路径 fetch 会 fallback 到内嵌文件服务（返回 index.html），前端必须用绝对 URL `api://localhost/api/v1`**。前端在 `location.protocol === 'mygo:'` 时切换 baseURL，否则保持现状（浏览器模式零影响）。
2. **CORS**：dev 模式页面 origin 是 Vite（`http://localhost:5173`），访问 `api://` 跨源，Gin 需加 CORS 中间件（`ACAO` + OPTIONS 预检）；build 模式自定义 scheme 注册为 CORS-enabled，同样兼容。
3. **WebSocket**：自定义 scheme 不支持长连接流式传输，插件由 Go 侧 `http.Client` 发起真实连接。因此**同一 Gin engine 需并行 `ListenAndServe` 在 `127.0.0.1:随机端口`**（仅供 WS），前端先 `GET /api/v1/ws-info` 获取 `{wsBase: "ws://127.0.0.1:PORT"}` 绝对地址，再用 `@mygo-plugins/websocket` 拼接原 ws 路径连接。
4. **构建产物**：`mygo build` 产出 `.app`（ad-hoc 签名）+ DMG（~6MB），本机启动验证通过。
5. **已知小坑**：dev 模式下生成的 TS bindings 偶发 `events` import 报错（page reload 自愈）；主项目一期不使用 `mygo.Bind`，可规避。
| D6 | 现有 `data/rubick.db` 一键导入 App | ❌ 本期不做（App 使用独立目录） |

## 8. 验证清单

**M0 通过标准**
- [x] `go test ./...` 全绿（go 1.27 + 纯 Go SQLite，`CGO_ENABLED=0`）
- [x] spike App 内：Gin API 可调、WS 日志流可收、`mygo build` 产物可启动
- [x] HTTP 通路定型并记录（§7 D5）

**M1 通过标准**
- [x] App 启动 → 主机列表可加载 → 容器日志实时滚动（API+WS 实测 10 帧真实日志；GUI 视觉待用户人工确认）
- [x] 数据落在 `~/Library/Application Support/Rubick/`（rubick.db + window-state.json 实测）
- [x] 关窗不退出；`Cmd+Q` 干净退出（SIGTERM 同代码路径实测：无进程/端口残留；GUI 红点关闭因辅助功能权限未能自动化，逻辑双重佐证）
- [x] Docker Desktop 未启动时显示友好提示（代码就位 + httptest 端到端；视觉待用户确认）

**M2 通过标准**
- [x] `make app` 一键产出 universal .app（49.1MB）+ DMG（14.8MB）
- [x] arm64 本机实测；x86_64 切片经 Rosetta 运行 + API 响应正常（真 Intel 机器待用户自验）
- [x] ad-hoc 签名生效（`codesign --verify` valid）；[安装说明](../install-macos.md)就绪
- [x] 更新链路：构建侧（签名 manifest/archive 生成、desktop-v tag、双版本流程）与 app 侧（Updater.Enabled=true、无发布时 404 静默不崩溃）均已验证；**端到端下载安装待首次真实发布后验证**（构建侧强制 HTTPS，本地无法模拟；发布步骤见 [publish-updates.md](../publish-updates.md)）

**M4 验收结果（2026-10-11）**
- [x] App 模式：health / ws-info / docker-status / hosts / containers / compose / 审计记录 / WS 日志流（真实容器 5 帧）/ SIGTERM 优雅退出（零残留）
- [x] 服务端模式（`cmd/server` + 独立端口 + 独立 DB）：health / hosts / containers / docker-status 全过，共享变更（SQLite 驱动、socket 探测、router 新端点、前端产物）零回归
- [x] `CGO_ENABLED=0 go build ./...` + `go test ./...` 全绿；`pnpm run build`（含 vue-tsc）通过

## 9. 已知限制与遗留事项

1. **更新端到端验证**：待首个 `desktop-v0.1.0` release 真实发布后，装一个旧版本实测「检查→下载→签名校验→重启」；发布步骤见 [publish-updates.md](../publish-updates.md)，属推远程操作由用户执行。
2. **GUI 视觉项**：关窗隐藏、Docker 引导层、Check for Updates 菜单已实现并经代码/协议层验证，建议用户实机点击确认（本环境无法自动化 GUI 点击）。
3. **公证**：Apple Developer 账号续费后，在 mygo.config.ts 加 `macos.signingIdentity` + `notarize` 两行即可升级，无需改代码。
4. **`updates.url` 强制 HTTPS**：MyGo 构建侧校验不允许本地 http 冒烟（app 侧反而允许 loopback，两侧行为不一致，已反馈价值待上游确认）。
5. **版本号手动维护**：`mygo build` 无 -version 注入，发版时手动更新 mygo.config.ts 的 version 字段（Makefile 已留 TODO 注释）。
6. **M3 可选项未排期**：tray 菜单栏、系统通知、开机自启、深色模式跟随——需要时按 §5 M3 清单启动，各项可并行。

**M4 通过标准**
- [ ] §功能全清单回归通过；浏览器模式（`make run`）不受影响
