// Rubick macOS App 的 MyGo 配置。
//
// 说明：项目根没有 package.json / node_modules，无法 import `mygo-cli` 的
// defineConfig（那会要求安装 npm 依赖）。MyGo 的 Go 版 CLI 用 bun/node
// 直接求值本文件并读取 default export，因此导出普通对象即可；
// 字段含义见 mygo CLI 文档 docs/configuration.md。
//
// identifier 暂用 com.rubick.desktop（项目暂无域名，后续有正式域名时可改为
// 反向域名形式，如 com.rubick.app）。
const config = {
  // 应用名称：App 名、.app 包名、菜单、PathUserData 目录名（~/Library/Application Support/Rubick）
  name: "Rubick",
  identifier: "com.rubick.desktop",
  // 无 git tag（git describe 不可用），先用 0.1.0，发版时随 tag 更新
  version: "0.1.0",

  // Go 入口：App 壳在 cmd/desktop（浏览器模式入口 cmd/server 不受影响）。
  // 注意必须带 "./" 前缀：mygo CLI 直接把它传给 `go build <main>`，
  // 不带 ./ 时 `cmd/...` 会命中 GOROOT/src/cmd 的 std 包而报 not in std。
  main: "./cmd/desktop",

  // 开发：Rubick 的 Vite dev 端口是 3000（见 web/vite.config.ts）
  devUrl: "http://localhost:3000",
  devCommand: "pnpm --dir web run dev",
  // 打包：先构建前端（产物在 web/dist，见 vite build.outDir），mygo build 会将其内嵌进 App
  buildCommand: "pnpm --dir web run build",
  frontendDist: "web/dist",

  // mygo generate 产出的 TS client 位置：一期不使用 mygo.Bind，
  // 该文件仅是占位产物，放在项目根（不要指进 web/，避免干扰前端工程）
  bindings: "mygo.ts",

  // mygo build 产物输出目录（.app / DMG）
  out: "build",

  // 自动更新（ed25519 清单签名）：见 docs/updates.md 与 docs/publish-updates.md。
  // publicKey 是 mygo-update.pub 的内容（go tool mygo keygen 生成，私钥在用户
  // 配置目录 ~/Library/Application Support/mygo/update-keys/，绝不入库）。
  // 发布渠道为 GitHub Releases：tagPrefix 用 desktop-v 与仓库其他 release 隔离，
  // app 经 GitHub API 按 tag 前缀查找最新 release（不占仓库 latest）。
  updates: {
    publicKey: "eITwFSjzg9azalchDaXKTXyHM/LWo9OQvdtpVzvj+78=",
    github: "a8b7/Rubick",
    tagPrefix: "desktop-v",
  },
};

export default config;
