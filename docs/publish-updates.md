# Rubick macOS App 更新发布指南

> 面向发布者的操作手册。机制：[MyGo updates](https://github.com/egoist/mygo/blob/main/docs/updates.md)——`mygo build` 用 ed25519 私钥为每个平台的更新归档签名，App 内置公钥（`mygo.config.ts` 的 `updates.publicKey`），通过 [updater 插件](https://github.com/egoist/mygo/blob/main/docs/plugins/updater.md)后台检查 GitHub Releases 上的签名清单（manifest），校验签名后下载安装。
>
> 本项目发布渠道：`a8b7/Rubick` 的 GitHub Releases，tag 前缀 `desktop-v`（如 `desktop-v0.1.0`），与其他 release 隔离。

## 目录

- [一次性准备：更新签名密钥](#一次性准备更新签名密钥)
- [首次发布流程（以 desktop-v0.1.0 为例）](#首次发布流程)
- [后续版本流程](#后续版本流程)
- [增量更新（delta）的生成条件](#增量更新delta的生成条件)
- [密钥保管（必读）](#密钥保管必读)
- [CI 集成](#ci-集成)
- [已验证项与已知限制（M2-4 实测）](#已验证项与已知限制m2-4-实测)

---

## 一次性准备：更新签名密钥

```sh
go tool mygo keygen
```

密钥对写入用户配置目录（**不在项目内，绝不入库**）：

```
~/Library/Application Support/mygo/update-keys/
├── mygo-update.key   # 私钥（权限 0600）——签名用，泄露 = 任何人可向用户推送代码
└── mygo-update.pub   # 公钥（权限 0644）——内容已填入 mygo.config.ts 的 updates.publicKey
```

- `-o <目录>` 可指定其他输出位置；已存在密钥时需 `-force` 才会覆盖。
- 公钥可以公开（它只用于校验签名）；私钥的保管要求见[密钥保管](#密钥保管必读)。
- **一旦用某密钥发布过版本，永不更换**：已安装的 App 只接受该私钥签名的更新，换钥 = 全体用户无法更新，只能重装。

## 首次发布流程

以 `0.1.0` 为例（后续版本见下一节，步骤相同）：

**1. 确认版本号**：`mygo.config.ts` 的 `version` 字段（当前 `0.1.0`）。

**2. 带私钥构建**（无私钥也能构建 App，但会跳过更新文件）：

```sh
MYGO_UPDATER_PRIVATE_KEY="$(cat "$HOME/Library/Application Support/mygo/update-keys/mygo-update.key")" \
  go tool mygo build -platform darwin/arm64
```

`build/darwin-arm64/` 下除 `.app` 与 DMG 外，会额外产出：

| 文件 | 说明 |
|------|------|
| `rubick-0.1.0-darwin-arm64.tar.gz` | 更新用的 App 归档（App 自更新时下载的就是它） |
| `update-darwin-arm64.json` | 签名清单：version、发布说明、日期、归档的 url/size/signature |
| `rubick-0.1.0-to-0.1.1-*.delta` | 增量包（首个版本没有，见 [delta 条件](#增量更新delta的生成条件)） |

**3. 上传到 draft release**：

```sh
GH_TOKEN="$(gh auth token)" go tool mygo build -platform darwin/arm64 -upload
```

`-upload` 会把安装包与更新文件传到 `desktop-v0.1.0` 的 **draft** release（不存在则自动创建）。

**4. 发布 release（注意 `--latest=false`）**：

```sh
gh release edit desktop-v0.1.0 --draft=false --latest=false
```

**`--latest=false` 是本项目的关键细节**：配置了 `tagPrefix` 后，App 不读仓库的 "latest" release，而是通过 GitHub API 按 `desktop-v` 前缀找最新的非 draft、非 prerelease。若勾选了 "Set as the latest release"，仓库的 latest 会被 App 版本占据，其他 release（如 CLI 工具）的语义就被破坏了。

**5. 验证**：已安装的 App 等待后台检查（每天一次，启动后约 10 秒发起首次检查），或菜单栏 Rubick → "Check for Updates…" 手动触发。

## 后续版本流程

```sh
# 1. 更新 CHANGELOG.md：新增 "## 0.2.0" 段落（更新窗口的 release notes 就来自它；
#    文件存在时构建会强制要求对应版本段落，缺失则构建失败）
# 2. 改 mygo.config.ts 的 version 为 "0.2.0"
# 3. 带私钥构建（同上，会自动生成 0.1.0-to-0.2.0 delta）
# 4. -upload 上传 draft
# 5. gh release edit desktop-v0.2.0 --draft=false --latest=false
# 6. 改 version、提交、打 tag desktop-v0.2.0（tag 供追溯，App 实际按 API 找前缀匹配的最新 release）
```

## 增量更新（delta）的生成条件

`mygo build` 签名时会读取**已发布 feed 的 manifest**（本项目即 GitHub 上 `desktop-v` 前缀最新 release 的 `update-darwin-arm64.json`），下载其列出的最近 3 个版本的归档（`updates.deltas` 可调数量，`0` 关闭），逐个校验签名后用 bsdiff 生成 delta。要点：

- **条件**：必须存在已发布的旧版本。首个版本、或构建机读不到 GitHub 时，**不会生成 delta**，构建日志会说明原因（实测输出 `No delta updates for darwin-arm64: no version is published yet`，属正常路径）。
- delta 若不比完整归档小，会被自动丢弃（省不了下载就没意义）。
- App 端优先下载自己版本的 delta，校验 SHA-256 与签名后从自身合成新版；任何一步失败自动回退下载完整归档，不会装坏。
- 构建机需要网络访问 GitHub（读旧版本归档）；`GH_TOKEN`/`GITHUB_TOKEN` 可提升 API 限额（每 IP 每小时 60 次匿名限额，App 端每次检查只发一个请求）。

## 密钥保管（必读）

> **丢失私钥 → 已安装的 App 永远无法更新，只能重新下载安装。**
> **私钥泄露 → 任何持有者都能向全体用户推送任意代码**（App 只验签名，不验来源身份）。

- 私钥只应存在于两处：你的密码管理器（备份）、CI 的 Secrets（`MYGO_UPDATER_PRIVATE_KEY`）。
- `~/Library/Application Support/mygo/update-keys/mygo-update.key` 已在用户目录（目录权限 0700、文件 0600），**不要拷贝进项目、不要提交、不要进聊天记录/工单**。
- 怀疑泄露时：立即生成新密钥对并发一个「强制重装」版本（旧 App 更新不了新钥签名，只能公告重装）。
- CI 写入：`gh secret set MYGO_UPDATER_PRIVATE_KEY < "$HOME/Library/Application Support/mygo/update-keys/mygo-update.key"`

## CI 集成

- **Secret**：`MYGO_UPDATER_PRIVATE_KEY` = `mygo-update.key` 的**文件内容**（不是路径）。
- **Tag 触发**：workflow 的 `on.push.tags` 用 `desktop-v*`；构建上传以 `mygo.config.ts` 的 version + tagPrefix 为准，发布步骤用 `--draft=false --latest=false`。
- **Runner**：macOS 构建（签名/DMG）必须在 `macos-latest`；构建为纯 Go（`go tool mygo`），无需 Node/pnpm。
- **权限**：`contents: write`（创建 draft、上传产物、API 查旧版本做 delta）。
- 参考官方模板：[mygo docs/github-actions.md](https://github.com/egoist/mygo/blob/main/docs/github-actions.md)（矩阵构建、版本一致性检查、`publish` job 的写法可直接套用，把 tag 前缀换成 `desktop-v` 即可）。Apple 公证将来启用时的配置也见该文档（本项目当前 ad-hoc，见迁移计划 §7 D3）。

## 已验证项与已知限制（M2-4 实测）

| 项 | 结果 |
|----|------|
| 密钥生成 | ✅ 默认写入 `~/Library/Application Support/mygo/update-keys/`，项目目录无密钥文件 |
| 0.1.0 带钥构建 | ✅ 产出归档 + manifest，manifest 含 version/signature/url（url 正确带 `desktop-v0.1.0` tag） |
| 0.1.1 构建 | ✅ 构建正常；无 delta（GitHub 上尚无已发布版本，`no version is published yet`，符合预期路径） |
| updater 插件运行 | ✅ App 正常启动/退出；插件后台检查已调度，对「无已发布版本」静默处理（不弹窗、不崩溃），生命周期（OnClose/OnBeforeQuit/OnWillQuit）不受影响 |
| 本地 HTTP 冒烟 | ⚠️ 构建侧强制 `updates.url` 为 HTTPS（config 校验直接拒绝 `http://127.0.0.1:*`，loopback 无豁免），本地端到端未走通；App 侧代码实际允许 loopback HTTP（仅供测试），HTTPS 自托管服务可作为替代验证路径 |
| 自动安装位置 | 更新要求 App 位于可写位置：`/Applications`（管理员）或 `~/Applications`；开发构建目录也可 |
