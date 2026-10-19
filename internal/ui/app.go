// Package appui 是 Rubick 桌面 App 的 native UI 层（纯 Go，无 WebView）。
//
// 结构（对应迁移计划 docs/plans/2026-10-11-native-ui-migration.md §2）：
//   - app.go        应用状态根：窗口装配、侧栏导航、页面路由
//   - hosts.go      主机管理页（N2-1）
//   - containers.go 容器列表 + 详情页（N2-2 基础版）
//   - components.go 通用小组件（状态徽标/页头/占位页/错误条）
//
// 数据流：UI 事件 → internal/service（goroutine）→ Window.Update 更新状态
// → 框架重绘。所有 service 调用都在后台 goroutine，view 内不做 IO。
package appui

import (
	"context"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"rubick/internal/model"
	"rubick/internal/service"
	"rubick/internal/ui/icons"
)

// App 应用状态根。仅 主线程 读写其字段；
// 后台 goroutine 一律经 win.Update 回主线程改状态。
type App struct {
	svc    *service.Service
	win    *mygo.Window
	router *ui.Router

	// 主机列表状态（sidebar 与主机页共享）
	hosts        []model.Host
	hostsErr     string
	hostsLoading bool
	// 侧栏每个主机 section 的展开状态（按 hostID 记忆）
	sectionOpen map[string]*bool
	// 是否已按默认主机完成首次路由
	routed bool

	// 本地 Docker daemon 探测结果（页面顶部提示用）
	docker service.DockerStatus

	// toast 队列：Update 回调里没有 view Context，后台产生的提示先入队，
	// 下一次 view 构建时由 View 排空展示
	toastQueue []string

	hostsPage      hostsPageState
	containersPage containersPageState
	detailPage     containerDetailState
	imagesPage     imagesPageState
	imageDetail    imageDetailState
	volumesPage    volumesPageState
	networksPage   networksPageState
	auditPage      auditPageState
	composeList    composeListState
	composeForm    composeFormState
	composeDetail  composeDetailState
}

// New 创建应用状态。router 初始路径为 "/"，主机加载完成后路由到
// 默认主机的容器页（routeInitial），失败则落到主机管理页。
func New(svc *service.Service) *App {
	return &App{
		svc:         svc,
		router:      ui.NewRouter("/"),
		sectionOpen: make(map[string]*bool),
	}
}

// Attach 绑定窗口并启动初始加载（在 WhenReady 创建窗口后调用一次）。
func (app *App) Attach(win *mygo.Window) {
	app.win = win
	app.reloadHosts()
	app.probeDocker()
}

// View 窗口根视图：左侧栏 + 右侧路由页面。
func (app *App) View(c *ui.Context) {
	// 排空后台产生的 toast（Toast 只能在 view 构建期弹出）
	for _, msg := range app.toastQueue {
		c.Toast(msg)
	}
	app.toastQueue = nil

	ui.Row(c).Fill().AlignItems(ui.Stretch).Children(func() {
		app.sidebar(c)
		// 路由区：占满剩余宽度（MinWidth(0) 允许被表格等内容压缩）
		ui.Column(c).Grow(1).MinWidth(0).Children(func() {
			app.router.View(c, func(r *ui.Route) { app.route(c, r) })
		})
	})
}

// showToast 记一条提示，下一次 view 构建时展示（可在任意 goroutine 调用）。
func (app *App) showToast(msg string) {
	app.toastQueue = append(app.toastQueue, msg)
	if app.win != nil {
		app.win.Invalidate()
	}
}

// update 在主线程改状态并触发重绘；未绑定窗口（如 Tester 环境）时丢弃，
// 避免后台回调对 nil 窗口操作。
func (app *App) update(fn func()) {
	if app.win == nil {
		return
	}
	app.win.Update(fn)
}

// route 页面路由表（路径与侧栏 item ID 一一对应）
func (app *App) route(c *ui.Context, r *ui.Route) {
	switch {
	case r.Match("/hosts"):
		r.Title("主机管理")
		app.hostsView(c, r)
	case r.Match("/h/{host}/containers"):
		r.Title("容器")
		app.containersView(c, r, r.Param("host"))
	case r.Match("/h/{host}/containers/{id}"):
		r.Title("容器详情")
		app.containerDetailView(c, r, r.Param("host"), r.Param("id"))
	case r.Match("/h/{host}/images"):
		r.Title("镜像")
		app.imagesView(c, r, r.Param("host"))
	case r.Match("/h/{host}/images/{id}"):
		r.Title("镜像详情")
		app.imageDetailView(c, r, r.Param("host"), r.Param("id"))
	case r.Match("/h/{host}/volumes"):
		r.Title("卷")
		app.volumesView(c, r, r.Param("host"))
	case r.Match("/h/{host}/networks"):
		r.Title("网络")
		app.networksView(c, r, r.Param("host"))
	case r.Match("/h/{host}/audit"):
		r.Title("审计日志")
		app.auditView(c, r, r.Param("host"))
	case r.Match("/h/{host}/compose"):
		r.Title("Compose")
		app.composeListView(c, r, r.Param("host"))
	case r.Match("/h/{host}/compose/{rest...}"):
		app.composeRoutes(c, r, r.Param("host"), r.Param("rest"))
	default:
		app.launchView(c, r)
	}
}

// sidebar 左侧导航：主机管理 + 每个主机的资源分组。
func (app *App) sidebar(c *ui.Context) {
	page := app.router.Path()
	sb := ui.Sidebar(c, &page, func() {
		ui.SidebarSection(c, "主机", nil, func() {
			ui.SidebarItem(c, "/hosts", icons.Server, "主机管理")
		})
		for i := range app.hosts {
			h := &app.hosts[i]
			ui.SidebarSection(c, h.Name, app.hostSectionOpen(h.ID), func() {
				ui.SidebarItem(c, "/h/"+h.ID+"/containers", icons.Box, "容器")
				ui.SidebarItem(c, "/h/"+h.ID+"/images", icons.HardDrive, "镜像")
				ui.SidebarItem(c, "/h/"+h.ID+"/volumes", icons.Database, "卷")
				ui.SidebarItem(c, "/h/"+h.ID+"/networks", icons.Network, "网络")
				ui.SidebarItem(c, "/h/"+h.ID+"/compose", icons.Layers, "Compose")
			})
		}
	}).Width(216)
	if sb.Changed() {
		app.router.Push(page)
	}
}

// hostSectionOpen 返回主机 section 的展开状态指针（懒创建，默认展开）。
func (app *App) hostSectionOpen(hostID string) *bool {
	open, ok := app.sectionOpen[hostID]
	if !ok {
		v := true
		app.sectionOpen[hostID] = &v
		open = &v
	}
	return open
}

// launchView 初始页：主机加载中的骨架提示。
func (app *App) launchView(c *ui.Context, r *ui.Route) {
	t := c.Theme()
	ui.Column(c).Fill().Center().Gap(8).Children(func() {
		if app.hostsErr != "" {
			ui.Text(c, "加载主机失败: "+app.hostsErr).TextColor(t.Danger)
			ui.Button(c, "重试").OnClick(app.reloadHosts)
			return
		}
		ui.Spinner(c)
		ui.Text(c, "正在加载主机…").TextColor(t.TextMuted)
	})
}

// reloadHosts 拉取主机列表（后台），完成后做首次路由。
func (app *App) reloadHosts() {
	if app.win == nil {
		return
	}
	app.hostsLoading = true
	go func() {
		hosts, err := app.svc.ListHosts()
		app.update(func() {
			app.hostsLoading = false
			if err != nil {
				app.hostsErr = err.Error()
				return
			}
			app.hostsErr = ""
			app.hosts = hosts
			app.routeInitial()
		})
	}()
}

// routeInitial 主机加载完成后的首次路由：默认主机的容器页，否则主机管理页。
func (app *App) routeInitial() {
	if app.routed || app.router.Path() != "/" {
		app.routed = true
		return
	}
	app.routed = true
	for i := range app.hosts {
		if app.hosts[i].IsDefault {
			app.router.Replace("/h/" + app.hosts[i].ID + "/containers")
			return
		}
	}
	if len(app.hosts) > 0 {
		// 无默认主机时取第一个（ListHosts 按 is_default DESC, name ASC 排序）
		app.router.Replace("/h/" + app.hosts[0].ID + "/containers")
		return
	}
	app.router.Replace("/hosts")
}

// probeDocker 后台探测本地 daemon，用于连接失败时给出引导提示。
func (app *App) probeDocker() {
	if app.win == nil {
		return
	}
	go func() {
		st := app.svc.ProbeDocker(context.Background())
		app.update(func() { app.docker = st })
	}()
}

// dockerHint 连接类错误的统一提示（daemon 不可用时附带启动引导）。
func (app *App) dockerHint() string {
	if app.docker.Available || app.docker.Hint == "" {
		return ""
	}
	return app.docker.Hint
}

// hostByID 在已加载的主机列表里找主机（未找到返回 nil）。
func (app *App) hostByID(id string) *model.Host {
	for i := range app.hosts {
		if app.hosts[i].ID == id {
			return &app.hosts[i]
		}
	}
	return nil
}
