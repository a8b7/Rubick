// Rubick macOS 桌面 App 入口（MyGo native UI，纯 Go 无 WebView）。
//
// 与 API 服务入口 cmd/server 的关系：复用 internal/config、database、docker
// 与 service 数据层（internal/service）；UI 为 internal/ui 的 native 视图。
// 原「壳版」的 webview 通路（api:// scheme、loopback HTTP、WS 插件、
// gin 路由）已随 native UI 迁移移除（迁移计划 N1-1）。
package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	"github.com/egoist/mygo/ui"

	"rubick/internal/config"
	"rubick/internal/database"
	"rubick/internal/docker"
	"rubick/internal/service"
	appui "rubick/internal/ui"
)

// quitting 标记正在走正常退出流程（Cmd+Q / SIGTERM）。
// OnBeforeQuit 置位后，OnClose 不再拦截关窗，让 MyGo 的退出序列
// （OnBeforeQuit → 关窗 → OnWillQuit → Run 返回）能走完。
var quitting bool

func main() {
	// 单实例：MyGo 内置（按应用名/identifier 的 unix socket 锁，退出时自动释放）。
	// 二次启动把命令行转交给首个实例后返回 false，此处直接退出；
	// 首个实例经 OnSecondInstance 激活主窗口。
	if !mygo.App.RequestSingleInstanceLock() {
		log.Println("Rubick 已在运行，本次启动退出")
		return
	}

	// 自动更新插件（native 更新窗口）：后台每天检查一次（首次启动 10s 后）。
	// 注意：插件不会自动注册菜单项，“Check for Updates…”需经 updater.MenuItem()
	// 放进应用菜单（见下方 SetMenu）；更新签名与发布配置见 mygo.config.ts
	// 的 updates 字段与 docs/publish-updates.md。
	mygo.Use(updater.Plugin)

	// 应用菜单：MyGo 默认菜单（App/File/Edit/View/Window）全集基础上，
	// 在 App 子菜单 About 之后插入 updater.MenuItem()（文档推荐位置）。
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

	// 初始化数据库（自动建目录 + 迁移 + 默认数据）
	if _, err := database.Initialize(&cfg.Database); err != nil {
		log.Fatalf("初始化数据库失败: %v", err)
	}
	log.Printf("数据库: %s", cfg.Database.Path)

	// 初始化 Docker 客户端管理器（本地 socket / TCP / SSH 懒连接）
	dockerManager := docker.GetManager()

	// 业务服务层（UI 唯一数据入口）+ 应用状态
	app := appui.New(service.New())

	// 生命周期：关窗 → 隐藏（macOS 惯例，App 保持运行）
	var mainWindow *mygo.Window
	mygo.App.WhenReady(func() {
		mainWindow = mygo.NewWindow(mygo.WindowOptions{
			Title:     "Rubick",
			Width:     1280,
			Height:    800,
			MinWidth:  960,
			MinHeight: 600,
			// 纯 Go 视图（GPU 绘制，不启 webview）
			Content: ui.View(app.View),
			// 记忆窗口位置/尺寸/最大化状态到 PathUserData/window-state.json
			StateKey: "main",
		})
		// 绑定窗口并启动初始数据加载（主机列表、daemon 探测）
		app.Attach(mainWindow)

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
}
