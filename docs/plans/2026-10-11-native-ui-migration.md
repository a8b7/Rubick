# Rubick 纯 Go UI 移植方案（MyGo native UI，去除 Web 前端）

> 状态：**执行中** ｜ 创建：2026-10-11 ｜ 分支：`bb/macos-app-thr_a2hdvw47d9`
> 决策：D7「App 全面改用 MyGo 原生 UI（`package ui`），去除 Vue/Web 前端依赖，全 Go 实现」（2026-10-11 用户确认）
> 前置文档：[macOS App 迁移计划（MyGo 壳版）](./2026-10-11-macos-app-mygo-migration.md)——其中 M0~M2 成果（Go 1.27、纯 Go SQLite、app 打包、自动更新、生命周期）**全部继续有效并复用**；本方案替换的是其「UI 层」。

---

## 1. 目标与范围

**目标**：Rubick macOS App 的界面用 MyGo native UI（纯 Go、GPU 绘制、无 HTML/JS/WebView）实现，业务逻辑全 Go，彻底移除 Web 技术栈对象。

**范围内**：
- UI 层：`package ui` 重写全部界面（现有 7 大页面 + 35 个业务组件，业务代码约 7k 行 Vue/TS → Go）
- 数据通路：`mygo.Bind` / 直接函数调用替代 axios + `api://` scheme + loopback HTTP + WS 插件
- 移除 Web 对象（见 §5 处置，删除范围待决策 D8）

**范围外（不变）**：
- `internal/docker`、`internal/repository`、`internal/model`、`internal/crypto`、`internal/config`、`internal/database` 全部复用，零改动或近零改动
- 打包/签名/自动更新链路（M2 成果），updater 换 native 版插件
- 服务端浏览器部署模式（`cmd/server`）的处置见 §5-D8

## 2. 目标架构

```
Rubick.app（纯 Go 二进制 + libghostty-vt 原生库[terminal 插件]，无 WebView）
└── cmd/desktop/main.go            ← 装配：config → database → docker → service → ui
    ├── internal/ui/               ← 新增：全部界面（纯 Go）
    │   ├── app.go                 ← 主窗口 + Sidebar 导航 + 页面路由(state)
    │   ├── theme/                 ← 主题（亮暗色、间距、字体）
    │   ├── components/            ← 通用组件（Toast/Confirm/状态徽标/SparkLine/虚拟日志视图…）
    │   └── pages/                 ← 页面（对应现有 views + details）
    │       ├── hosts.go  containers.go  container_detail.go
    │       ├── images.go  volumes.go  networks.go
    │       ├── compose.go  compose_detail.go  compose_edit.go
    │       └── audit.go
    └── internal/service/          ← 新增：薄服务层（UI 唯一数据入口）
        ├── host.go container.go image.go volume.go network.go compose.go audit.go
        └── 聚合 internal/docker + internal/repository，内嵌审计埋点
└── 复用（不动）：internal/docker / repository / model / crypto / config / database
```

**数据流**：UI 事件 → service（goroutine 调 docker/repository）→ 更新 page state → 触发重绘。
**流式数据**（日志/终端/stats）：goroutine 读 docker 流 → `ui` 状态/回调增量提交 → 虚拟列表渲染。
**审计**：现有审计在 HTTP 中间件；App 走 service 层后改为 service 埋点（`repository.CreateAuditLog`），保留审计能力。

## 3. 移植映射表（Vue → Go UI）

| 现有（web/src） | Go UI 对应 | 难度 | 说明 |
|---|---|---|---|
| AppLayout/SidebarLeft/HostTree/HostTreeNode | `ui/app.go` Sidebar + 主机树组件 | 中 | 树形导航 + 右键菜单（ui 有 context-menu） |
| containers/Index + detail(概览/logs/stats/terminal/files) | `pages/containers.go` + `container_detail.go`（Tabs） | **高** | tabs/表格/操作菜单 |
| LogViewer/StreamLog | 虚拟列表 + 流式增量 + 级别着色 + 搜索过滤 | **高** | 性能关键，N0-3 前置验证 |
| ContainerTerminal（exec） | **terminal 插件**（libghostty-vt）+ docker exec PTY 对接 | **最高** | N0-2 前置验证，失败则降级（见 §6-R1） |
| ContainerStats + SparkLine | stats 流 + 简易折线自绘（ui drawing） | 中 | |
| hosts/Index + HostFormDialog + HostDetail | `pages/hosts.go` + 表单组件 | 中 | 表单校验逻辑照搬 |
| images/Index + pull/push/build/layers/registry 弹窗 | `pages/images.go` + Dialog | 中 | |
| volumes/networks（details/Volume/NetworkDetail） | `pages/volumes.go` `networks.go` | 低 | |
| compose 三页 + ComposeFormDialog + 目录上传 | `pages/compose*.go`；上传改为 **原生目录选择对话框**（反而更简单） | 中 | YAML 编辑降级为等宽纯文本编辑（无高亮，见 §6-R3） |
| audit（审计查询） | `pages/audit.go`（表格 + 过滤） | 低 | |
| DirBrowser/DirectoryUpload | 原生 dialog 目录选择 + Go 侧 IO | 低 | |
| Confirm/Toast/Tooltip | ui dialog/toast | 低 | |
| DockerStatusOverlay | 启动检测 + 引导层（ui view） | 低 | docker-status 探测逻辑保留（去掉 HTTP，直接调 service） |

## 4. 阶段计划

> 并行标记：**[P]** 可并行 / **[S]** 串行。spike 在独立目录进行，不动主项目。

### N0 · Spike 风险前置（~1 天，全部并行）

| ID | 任务 | 并行 | 通过标准 |
|----|------|------|---------|
| N0-1 | ui 基础范式：窗口/view 函数/state 变更触发重绘/Sidebar+Split 布局/Table/Dialog/Toast/主题 | **[P]** | ✅ **达成（2026-10-19，随 N1 落地验证）**：范式落在 `internal/ui` 骨架（Sidebar+Router+Table+Modal+AlertDialog+Toast+亮暗主题），实机运行通过；另配 `ui.NewTester` 无头视图测试 |
| N0-2 | **terminal 插件 + docker exec PTY 对接**（最高风险）：`docker exec -it` 流接入 libghostty 终端组件，双向交互（vim/top） | **[P]** | ✅ **通过（2026-10-19）**：真实容器端到端验证，结论见 §7 D9；测试在 `docs/plans/2026-10-19-native-ui-spike/`（`-count=5` 稳定） |
| N0-3 | 虚拟列表流式日志：docker logs 流（10k 行压测）增量渲染 + 过滤 | **[P]** | ⏳ 未做，作为 N2-3 的前置验证随该阶段执行 |
| N0-4 | Bind/直调服务层范式 + `internal/docker` 复用验证（列容器/启停） | **[P]** | ✅ **达成（2026-10-19）**：结论改走 `internal/service` 直调（不需要 Bind/IPC），主机/容器方法 + 审计埋点带单测 |
| N0-5 | 结论评审：N0-2 若失败 → 降级方案决策（§6-R1） | [S] | ✅ 结论写入 §7（D9） |

### N1 · 应用骨架（~1 天，串行为主）——✅ 已完成（2026-10-19）

| ID | 任务 | 并行 | 说明 |
|----|------|------|------|
| N1-1 | `cmd/desktop` 改造：去 webview/loopback/api-scheme/ws 插件，装配 native UI 窗口 | [S] | ✅ 完成；`mygo.config.ts` 已同步去除前端字段（native UI 无需 devUrl/buildCommand/frontendDist） |
| N1-2 | `internal/service` 层：host/container 部分先行 + 审计埋点 | **[P]**（与 N1-3） | ✅ 完成；审计语义沿用 Method/Path（如 `POST /containers/:id/start`），同步写入 |
| N1-3 | app shell：Sidebar 导航 + 页面路由 + Toast/Confirm 基建 + 主题（亮暗） | **[P]**（与 N1-2） | ✅ 完成；Toast 经队列在 view 构建期弹出（Update 回调无 Context） |

### N2 · 页面移植（N1 后，四线并行）

| ID | 任务 | 并行 | 对应映射 |
|----|------|------|---------|
| N2-1 | 主机管理页 + 表单 + 连接测试 + 主机树接入 shell | **[P]** | ✅ 完成（2026-10-19）：列表/新建/编辑/删除确认/测试连接/设默认/右键菜单 |
| N2-2 | 容器列表 + 详情（概览/日志/inspect） | **[P]** | ◐ 基础版完成（2026-10-19）：列表 + 操作菜单 + 详情概览 tab；日志/终端/统计 tab 占位，归入 N2-3 |
| N2-3 | exec 终端 + stats 流（依赖 N0-2/3 结论） | **[P]** | 待做；N0-3 虚拟日志验证随本阶段先行 |
| N2-4 | 镜像页（pull/push/build/layers/registry） | **[P]** | 待做（占位页已挂路由） |
| N2-5 | 卷 + 网络 + 审计页 | **[P]** | 待做（占位页已挂路由） |
| N2-6 | Compose 三页 + 原生目录选择 + YAML 编辑 | **[P]** | 待做（占位页已挂路由） |
| N2-7 | service 层补齐（image/volume/network/compose/audit）随各页面走 | 随上 | 待做 |

### N3 · 去 Web 对象清理（N2 后，[S]）——✅ 已完成（2026-10-19，按 D8 方案 A 冻结）

- 壳层遗留（api:// scheme、loopback HTTP、ws 插件、app-info）已随 N1-1 移除
- 复核：`cmd/desktop` / `internal/service` / `internal/ui` 对 `internal/handler`、
  `internal/static`、`web/` 零引用（rg 复核通过）
- D8 按 §5 默认执行 **方案 A（冻结）**：`web/`、`internal/handler`、`cmd/server`、
  `internal/static` 保留不维护，作为浏览器部署形态继续可用

### N4 · 打包发布（N3 后，[S]）——✅ 验证通过（2026-10-19，darwin/arm64）

- `go tool mygo build -platform darwin/arm64`：16s 出 Rubick.app（22.7MB）+ DMG（6.9MB），
  ad-hoc 签名，libghostty-vt.dylib 正确落在 Contents/Resources/，实机启动通过
- updater 私钥未注入时 mygo 提示「Not signing an update」——**发版前**需设
  `MYGO_UPDATER_PRIVATE_KEY`（见 docs/publish-updates.md）
- universal 合并验证见 §7 D10

### N5 · 回归 + 文档（N4 后）——✅ 已完成（2026-10-19）

**功能对照回归（§3 映射表逐项）：**

| 映射项 | 结论 |
|---|---|
| Sidebar/HostTree | ✅ 侧栏主机分组树 + 折叠记忆 + 路由联动 |
| containers 列表+detail 概览/logs/stats/terminal/files | ✅ 列表（过滤/操作菜单/创建对话框）+ 详情 5 tab |
| LogViewer/StreamLog | ✅ 虚拟列表 + FollowEnd + 关键字过滤 + stderr/级别着色 + 环形缓冲（N0-3 验收并入） |
| ContainerTerminal | ✅ terminal 插件 ↔ docker exec PTY（D9 适配器转正 internal/docker/exec_conn.go，^U 清行） |
| ContainerStats + SparkLine | ✅ stats 流 + CPU/内存自绘折线 + 瞬时卡片 |
| hosts Index/Form/Detail | ✅ 表格/新建/编辑/删除/测试连接/设默认 |
| images（pull/push/build/layers/registry） | ✅ 全量 + 详情（inspect/history）；进度弹窗；仓库凭据管理 |
| volumes/networks | ✅ 列表/创建/删除（详情以表格列呈现，未做独立详情弹层） |
| compose 三页 | ✅ 列表/表单（内容+目录两种来源，原生目录选择）/详情（服务状态+日志流） |
| audit | ✅ 方法/路径过滤 + 分页 |
| DirBrowser/DirectoryUpload | ✅ 以原生目录/文件对话框替代（计划内简化） |
| Confirm/Toast | ✅ AlertDialog + Context.Toast 队列 |
| DockerStatusOverlay | ✅ 简化为页内错误条 + daemon 引导提示（errorBanner + dockerHint） |

**有意的简化/差异（不阻塞）：**
- 主机详情独立页未做（表单+表格已覆盖字段）；网络/卷无独立详情弹层
- 创建容器为最小可用集（不含 healthcheck/sysctls 等高级项，可经 inspect 后续增量）
- YAML 编辑无高亮（R3 结论），校验靠 compose up 报错回显

**回归验证：** `go build ./...`、`go vet ./...`、`go test ./internal/...` 全绿
（service 单测 + ui.NewTester 无头视图测试覆盖 shell/主机/容器/日志/镜像/卷/网络/Compose）；
打包产物（arm64 + universal）实机启动通过。

**文档收尾：** README 已更新为桌面 App 主形态；CLAUDE.md 已增补 App 架构；
发版注意事项：updater 签名需 `MYGO_UPDATER_PRIVATE_KEY`（docs/publish-updates.md）。

### 并行度总览

```
N0: [N0-1 | N0-2 | N0-3 | N0-4] ─ N0-5
N1: N1-1 ─ [N1-2 | N1-3]
N2: [N2-1 | N2-2 | N2-3 | N2-4 | N2-5 | N2-6]（文件域分页面隔离）
N3 ─ N4 ─ N5
```

## 5. Web 对象处置（决策 D8，待确认）

| 对象 | 选项 A（推荐）：冻结 | 选项 B：彻底删除 |
|---|---|---|
| `web/`（Vue 工程） | 保留目录，不再维护 | `git rm` |
| `internal/handler`（Gin API） | 保留（cmd/server 依赖） | 删除（含审计中间件，审计已移 service） |
| `cmd/server`（浏览器模式入口） | 保留，继续可用 | 删除 |
| `internal/static`（前端 embed） | 保留 | 删除 |
| App 依赖关系 | App 不 import 以上任何包 | 无 |

> A 的理由：浏览器部署是多主机/远程场景的现成方案，删除不可逆；保留零成本（App 不引用）。B 的理由：架构最纯。**默认按 A 执行，你说删就删。**

## 6. 风险与缓解

| # | 风险 | 应对 |
|---|------|------|
| R1 | **terminal 插件与 docker exec 对接失败**（PTY 流/resize/多路复用） | N0-2 前置；降级梯度：①libghostty 对接 ②ui 内自绘简化终端（ANSI→styled text，非交互→行式交互）③一期砍终端，详情页提供「复制 exec 命令」 |
| R2 | 虚拟列表流式日志性能不达标 | N0-3 前置；降级：分页加载 + 「跟随尾部」模式 |
| R3 | YAML/代码编辑无高亮 | 一期等宽纯文本 + 校验反馈（compose config 校验报错定位）；不阻塞 |
| R4 | state→重绘范式在大表单/复杂页面的心智负担 | N0-1 验证；页面内部 state 封装（每页一个 state struct + view），必要时引入轻量 store |
| R5 | terminal 原生库影响 universal 构建/签名 | N4 验证 `darwin/universal`（mygo 官方支持原生库合并 + 自动签名），失败则 darwin/arm64 先行 |
| R6 | MyGo v0.3.x API 变动 | 沿用上期结论：锁版本、壳薄。UI 层风险高于壳层，spike 即是探路 |

## 7. 决策记录

| # | 决策 | 状态 |
|---|------|------|
| D7 | App 改用纯 Go UI，去除 Web 前端依赖 | ✅ 已确认（2026-10-11） |
| D8 | Web 对象删除范围（§5 A 冻结 / B 删除） | ⏳ 待确认，默认 A |
| D9 | N0-2 终端方案结论（R1 降级梯度选择） | ✅ **无需降级，直接用方案①（2026-10-19）**，见下方「D9 结论」 |
| D10 | universal 打包（R5） | ✅ **通过（2026-10-19）**：`go tool mygo build -platform darwin/universal` 产出 arm64+x86_64 双架构 Rubick.app（47.1MB）与 DMG；libghostty-vt.dylib 同为 universal（mygo 自动下载合并插件原生库），R5 风险消除 |

### D9 结论：terminal 插件 ↔ docker exec PTY 对接（N0-2，2026-10-19）

**结论：方案①（libghostty 对接）直接可用，无需降级。** 适配器 `ExecConn`
（`docs/plans/2026-10-19-native-ui-spike/exec_pty.go`）包 `types.HijackedResponse`
并实现 `Resize(cols, rows int) error`，即满足 `terminal.Options.Conn`；
ExecAttach 需 `Tty: true`（原始 PTY 流，无 stdcopy 帧头）。

真实容器（postgres:16-alpine / busybox sh）端到端验证：提示符渲染、
echo 双向交互、view 放大后容器内 `stty size` 与 `term.Size()` 一致、
Close 后终端 Done 无 panic。测试 `-count=5` 稳定。

**关键发现（N1 实现时必须遵守）**：

1. **Docker 的 `ResizeOptions.Width/Height` 是字符列/行数，不是像素**——
   直接透传 terminal 给的 cols/rows 即可，实测传像素会导致 pty 行列错误。
2. **terminal 启动时会向 Conn 写入终端查询序列**（kitty keyboard/DA 等），
   容器内 shell（如 busybox sh）不响应它们，残留会污染行缓冲——实测
   ESC 序列解析吞掉了后续输入的前缀。**exec 连接建立后必须先发 `^U`（0x15）
   清行**，terminal 页封装此逻辑后再接受用户输入。
3. resize 传播（view→terminal→Conn→docker→pty）是异步链，测试与 UI
   交互都不应假设它同步完成。
