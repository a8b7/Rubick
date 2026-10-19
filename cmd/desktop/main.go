// Rubick macOS 桌面 App 入口（MyGo 壳）。
//
// 与浏览器模式入口 cmd/server 的关系：壳化而非重构——本文件复用全部
// internal/*（config / database / docker / handler），cmd/server 保持不动。
//
// HTTP 通路（M0 spike 结论 §7 D5）：
//   1. 页面默认 origin 是 mygo://localhost，API 经自定义 scheme 访问：
//      mygo.Protocol.Handle("api", engine)，前端用绝对 URL api://localhost/api/v1；
//   2. 自定义 scheme 不支持 WebSocket 长连接，同一 engine 另起 goroutine
//      监听 127.0.0.1:随机端口（仅供 WS 插件由 Go 侧发起真实连接），
//      前端先 GET /api/v1/app-info 拿 {apiBase, wsBase}：axios 走 apiBase(loopback http)，
//      WS 插件走 wsBase；探测请求本身用原生 fetch（axios 不支持自定义 scheme）。
package main

import (
	"fmt"
	"log"
	"net"
	"net/http"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	"github.com/egoist/mygo/plugins/websocket"
	"github.com/gin-gonic/gin"

	"rubick/internal/config"
	"rubick/internal/database"
	"rubick/internal/docker"
	"rubick/internal/handler"
)

// quitting 标记正在走正常退出流程（Cmd+Q / SIGTERM）。
// OnBeforeQuit 置位后，OnClose 不再拦截关窗，让 MyGo 的退出序列
// （OnBeforeQuit → 关窗 → OnWillQuit → Run 返回）能走完。
var quitting bool

// desktopCORS 用 http.Handler 包装层补 CORS 头。
//
// 为什么不用 engine.Use(...)：Gin 的中间件在路由注册时点被固化进各路由的
// handler 链，Setup() 返回时全部路由已注册，之后再 Use 不会对已有路由生效；
// handler.Setup() 自带的 CORS 中间件已覆盖常规响应，这层包装是 desktop
// 侧的兜底（dev 模式页面 origin 是 Vite http://localhost:3000，访问 api://
// 自定义 scheme 属跨源，WebKit 严格校验 ACAO 与 OPTIONS 预检），且不改动
// internal/handler。两层都用 Header.Set 写同值，不会产生重复头。
type desktopCORS struct {
	h http.Handler
}

func (w desktopCORS) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	h := rw.Header()
	h.Set("Access-Control-Allow-Origin", "*")
	h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, PATCH, OPTIONS")
	h.Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With, Cache-Control")
	// 预检请求直接短路，不进 Gin 路由（未注册的 OPTIONS 路径会 404）
	if r.Method == http.MethodOptions {
		rw.WriteHeader(http.StatusNoContent)
		return
	}
	w.h.ServeHTTP(rw, r)
}

func main() {
	// 单实例：MyGo 内置（按应用名/identifier 的 unix socket 锁，退出时自动释放）。
	// 二次启动把命令行转交给首个实例后返回 false，此处直接退出；
	// 首个实例经 OnSecondInstance 激活主窗口。
	if !mygo.App.RequestSingleInstanceLock() {
		log.Println("Rubick 已在运行，本次启动退出")
		return
	}

	// WebSocket 插件：页面的 new WebSocket 由 Go 侧 http.Client 发起真实连接
	// （自定义 scheme 无法承载 WS 长连接），必须先于 App.Run 注册。
	mygo.Use(websocket.Plugin)

	// 自动更新插件（Sparkle 式更新窗口）：后台每天检查一次（首次启动 10s 后），
	// 发现新版本弹窗展示 release notes 并提供安装/跳过/稍后提醒。
	// 注意：插件不会自动注册菜单项，“Check for Updates…”需经 updater.MenuItem()
	// 放进应用菜单（见下方 SetMenu）；更新签名与发布配置见 mygo.config.ts
	// 的 updates 字段与 docs/publish-updates.md。
	mygo.Use(updater.Plugin)

	// 应用菜单：MyGo 默认菜单（App/File/Edit/View/Window）全集基础上，
	// 在 App 子菜单 About 之后插入 updater.MenuItem()（文档推荐位置）。
	// 不设 SetMenu 时插件不会自动加菜单项，故需显式展开默认菜单。
	mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
		{Label: "Rubick", Submenu: []*mygo.MenuItem{
			{Role: mygo.RoleAbout},
			updater.MenuItem(),
			mygo.Separator(),
			{Role: mygo.RoleServices},
			mygo.Separator(),
			{Role: mygo.RoleHide},
			{Role: mygo.RoleHideOthers},
			{Role: mygo.RoleUnhide},
			mygo.Separator(),
			{Role: mygo.RoleQuit},
		}},
		{Role: mygo.RoleFileMenu},
		{Role: mygo.RoleEditMenu},
		{Role: mygo.RoleViewMenu},
		{Role: mygo.RoleWindowMenu},
	}))

	// 用户数据目录：macOS 下为 ~/Library/Application Support/Rubick。
	// 时机说明：Path(PathUserData) 仅依赖 os.UserConfigDir + App.Name()
	// （链接期由 mygo CLI 注入），不依赖 App.Run，启动早期即可调用。
	userDataDir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		log.Fatalf("获取用户数据目录失败: %v", err)
	}

	// 加载配置：注入基础数据目录后，相对的 db 路径解析到 <userDataDir>/rubick.db
	cfg, err := config.Load("", config.WithBaseDataDir(userDataDir))
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}
	// App 内不需要 gin debug 噪音，固定 release
	gin.SetMode(gin.ReleaseMode)

	// 初始化数据库（自动建目录 + 迁移 + 默认数据）
	if _, err := database.Initialize(&cfg.Database); err != nil {
		log.Fatalf("初始化数据库失败: %v", err)
	}
	log.Printf("数据库: %s", cfg.Database.Path)

	// 初始化 Docker 客户端管理器（本地 socket / TCP / SSH 懒连接）
	dockerManager := docker.GetManager()

	// 构建路由（复用浏览器模式全部 API）
	engine := handler.NewRouter().Setup()

	// loopback HTTP：随机端口，供 WS 插件连接，也是前端的 HTTP API 主通路
	//（axios 只允许 http(s) 协议，不认自定义 scheme；见迁移文档 §7 修订）。
	// app-info 的地址运行时才确定，直接追加注册到 engine 上；
	// 前端启动时经原生 fetch 探测 api://localhost/api/v1/app-info 拿到两个 base。
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatalf("loopback 监听失败: %v", err)
	}
	wsBase := fmt.Sprintf("ws://%s", ln.Addr())
	apiBase := fmt.Sprintf("http://%s/api/v1", ln.Addr())
	engine.GET("/api/v1/app-info", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"code":    0,
			"message": "ok",
			"data":    gin.H{"apiBase": apiBase, "wsBase": wsBase},
		})
	})

	// 自定义 scheme 挂载：必须先于窗口创建注册。
	// wrapper 同时用于 scheme 与 loopback 两个入口。
	apiHandler := desktopCORS{h: engine}
	if err := mygo.Protocol.Handle("api", apiHandler); err != nil {
		log.Fatalf("注册 api scheme 失败: %v", err)
	}
	// 不用 http.Server 超时配置：WS 日志流是长连接，读写超时会掐断流
	go func() {
		if err := http.Serve(ln, apiHandler); err != nil && err != http.ErrServerClosed {
			log.Printf("loopback 服务退出: %v", err)
		}
	}()
	log.Printf("api scheme 已注册，loopback WS 地址: %s", wsBase)

	// 生命周期：关窗 → 隐藏（macOS 惯例，App 保持运行）
	var mainWindow *mygo.Window
	mygo.App.WhenReady(func() {
		mainWindow = mygo.NewWindow(mygo.WindowOptions{
			Title:           "Rubick",
			URL:             "/",
			Width:           1280,
			Height:          800,
			MinWidth:        960,
			MinHeight:       600,
			BackgroundColor: "light-dark(#f6f7f9, #0f1115)",
			// 记忆窗口位置/尺寸/最大化状态到 PathUserData/window-state.json
			StateKey: "main",
		})
		// 用户点关闭按钮：阻止默认关闭，改为隐藏窗口；
		// 退出流程中（quitting=true）放行，否则 App 永远退不出去
		mainWindow.OnClose(func(e *mygo.CloseEvent) {
			if !quitting {
				e.PreventDefault()
				mainWindow.Hide()
			}
		})
	})

	// 二次启动：把已有实例带到前台
	mygo.App.OnSecondInstance(func(args []string, workingDir string) {
		if mainWindow != nil {
			mainWindow.Show()
		}
	})

	// 进入退出流程：放行后续的窗口关闭
	mygo.App.OnBeforeQuit(func(e *mygo.QuitEvent) {
		quitting = true
	})

	// 退出收尾（与 cmd/server 的 defer 顺序一致：先 Docker 连接，后 DB）。
	// 放 OnWillQuit：此刻窗口已全部关闭、退出不可取消。
	mygo.App.OnWillQuit(func(e *mygo.QuitEvent) {
		if err := dockerManager.CloseAll(); err != nil {
			log.Printf("关闭 Docker 连接失败: %v", err)
		}
		if err := database.Close(); err != nil {
			log.Printf("关闭数据库失败: %v", err)
		}
		log.Println("Rubick 已退出")
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
	// Run 返回后关掉 loopback 监听（活动中的 WS 连接随进程退出终止）
	_ = ln.Close()
}
