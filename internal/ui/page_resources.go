package appui

import (
	"context"
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"

	"rubick/internal/docker"
	"rubick/internal/model"
	"rubick/internal/service"
	"rubick/internal/ui/icons"
)

// 卷 / 网络 / 审计 页（迁移计划 N2-5）。结构简单：列表 + 过滤 +
// 少量操作对话框，与镜像页同一套骨架（refreshX / errorBanner / AlertDialog）。

// ---- 卷 ----

// volumesPageState 卷页状态
type volumesPageState struct {
	hostID  string
	items   []docker.VolumeInfo
	loading bool
	err     string
	filter  string
	list    ui.ListState

	volumesTable []docker.VolumeInfo // 当前帧过滤结果（cell 闭包引用）

	createOpen bool
	create     struct{ name, driver string }

	deleteAsk  bool
	deleteName string
}

// volumesView 卷页
func (app *App) volumesView(c *ui.Context, r *ui.Route, hostID string) {
	p := &app.volumesPage
	if p.hostID != hostID {
		p.hostID = hostID
		p.items = nil
		p.err = ""
		p.loading = false
		app.refreshVolumes()
	}

	host := app.hostByID(hostID)
	title := "卷"
	if host != nil {
		title = host.Name + " · 卷"
	}
	pageHeader(c, title, "", func() {
		ui.Row(c).Gap(8).Children(func() {
			ui.PrimaryButton(c, "").OnClick(func() {
				p.create = struct{ name, driver string }{driver: "local"}
				p.createOpen = true
			}).Children(func() {
				ui.Icon(c, icons.Plus)
				ui.Text(c, "创建卷")
			})
			ui.Button(c, "").Tooltip("刷新").OnClick(app.refreshVolumes).Children(func() {
				ui.Icon(c, icons.Refresh)
			})
		})
	})

	errorBanner(c, p.err, app.dockerHint(), app.refreshVolumes)

	ui.Row(c).Gap(8).AlignItems(ui.Center).Padding(0, 20, 8, 20).Children(func() {
		ui.Icon(c, icons.Search).TextColor(c.Theme().TextMuted)
		ui.TextInput(c, &p.filter).Placeholder("过滤名称").Grow(1)
	})

	if p.loading && len(p.items) == 0 {
		ui.Row(c).Grow(1).Center().Gap(8).Children(func() {
			ui.Spinner(c)
			ui.Text(c, "加载卷中…").TextColor(c.Theme().TextMuted)
		})
	}

	visible := filterByName(p.items, p.filter, func(v docker.VolumeInfo) string { return v.Name })
	cols := []ui.TableColumn{
		{Title: "名称"},
		{Title: "驱动", Width: 90},
		{Title: "大小", Width: 100, Align: ui.End},
		{Title: "被引用", Width: 80, Align: ui.Center},
		{Title: "创建时间", Width: 150},
	}
	p.list.Key = func(i int) any { return visible[i].Name }
	p.volumesTable = visible
	ui.Table(c, &p.list, cols, len(visible), func(row, col int) {
		v := p.volumesTable[row]
		switch col {
		case 0:
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Text(c, v.Name).SingleLine()
			}).ContextMenu(func(m *ui.Menu) {
				if m.Item("删除").Chosen() {
					p.deleteName = v.Name
					p.deleteAsk = true
				}
			})
		case 1:
			ui.Text(c, v.Driver).TextColor(c.Theme().TextMuted)
		case 2:
			if v.UsageData != nil {
				ui.Text(c, humanSize(v.UsageData.Size)).TextColor(c.Theme().TextMuted)
			} else {
				ui.Text(c, "—").TextColor(c.Theme().TextMuted)
			}
		case 3:
			if v.UsageData != nil {
				ui.Text(c, fmt.Sprint(v.UsageData.RefCount)).TextColor(c.Theme().TextMuted)
			} else {
				ui.Text(c, "—").TextColor(c.Theme().TextMuted)
			}
		case 4:
			ui.Text(c, v.CreatedAt).TextColor(c.Theme().TextMuted)
		}
	}).Grow(1)

	if len(visible) == 0 && !p.loading && p.err == "" {
		ui.Column(c).Grow(1).Center().Gap(8).Children(func() {
			ui.Icon(c, icons.Database).FontSize(36).TextColor(c.Theme().TextMuted)
			ui.Text(c, "暂无卷").TextColor(c.Theme().TextMuted)
		})
	}

	app.volumeCreateDialog(c)
	app.volumeDeleteDialog(c)
}

func (app *App) refreshVolumes() {
	p := &app.volumesPage
	if p.loading || app.win == nil || p.hostID == "" {
		return
	}
	p.loading = true
	hostID := p.hostID
	go func() {
		items, err := app.svc.ListVolumes(context.Background(), hostID)
		app.update(func() {
			p.loading = false
			if p.hostID != hostID {
				return
			}
			if err != nil {
				p.err = err.Error()
				return
			}
			p.err = ""
			p.items = items
		})
	}()
}

func (app *App) volumeCreateDialog(c *ui.Context) {
	p := &app.volumesPage
	if !p.createOpen {
		return
	}
	f := &p.create
	t := c.Theme()
	ui.Modal(c, &p.createOpen, func() {
		ui.Column(c).Width(420).Padding(20).Gap(10).Radius(12).
			Background(t.Background).Border(1, t.Border).Children(func() {
			ui.Text(c, "创建卷").FontSize(16).Bold()
			formField(c, "名称", func() {
				ui.TextInput(c, &f.name).AutoFocus().Placeholder("my-data")
			})
			formField(c, "驱动", func() {
				ui.TextInput(c, &f.driver).Placeholder("local")
			})
			ui.Row(c).Gap(8).Justify(ui.End).Margin(8, 0, 0, 0).Children(func() {
				ui.Button(c, "取消").OnClick(func() { p.createOpen = false })
				ui.PrimaryButton(c, "创建").OnClick(func() {
					if f.name == "" {
						app.showToast("请填写名称")
						return
					}
					name, driver := f.name, f.driver
					p.createOpen = false
					go func() {
						err := app.svc.CreateVolume(context.Background(), p.hostID,
							docker.CreateVolumeOptions{Name: name, Driver: driver})
						app.update(func() {
							if err != nil {
								app.showToast("创建失败：" + err.Error())
								return
							}
							app.showToast("卷已创建")
							app.refreshVolumes()
						})
					}()
				})
			})
		})
	})
}

func (app *App) volumeDeleteDialog(c *ui.Context) {
	p := &app.volumesPage
	if !p.deleteAsk {
		return
	}
	switch ui.AlertDialog(c, &p.deleteAsk,
		"删除卷「"+p.deleteName+"」？",
		"卷内数据将被删除，不可恢复。",
		"取消", "删除") {
	case 1:
		name := p.deleteName
		go func() {
			err := app.svc.RemoveVolume(context.Background(), p.hostID, name, false)
			app.update(func() {
				if err != nil {
					app.showToast("删除失败：" + err.Error())
					return
				}
				app.showToast("卷已删除")
				app.refreshVolumes()
			})
		}()
	}
}

// filterByName 通用子串过滤（空过滤返回原切片，大小写不敏感）
func filterByName[T any](items []T, filter string, name func(T) string) []T {
	if filter == "" {
		return items
	}
	q := strings.ToLower(filter)
	out := make([]T, 0, len(items))
	for _, it := range items {
		if strings.Contains(strings.ToLower(name(it)), q) {
			out = append(out, it)
		}
	}
	return out
}

// ---- 网络 ----

// networksPageState 网络页状态
type networksPageState struct {
	hostID  string
	items   []docker.DockerNetwork
	loading bool
	err     string
	filter  string
	list    ui.ListState

	networksTable []docker.DockerNetwork

	createOpen bool
	create     struct {
		name, driver string
		internal     bool
	}
	deleteAsk  bool
	deleteID   string
	deleteName string
}

// networksView 网络页
func (app *App) networksView(c *ui.Context, r *ui.Route, hostID string) {
	p := &app.networksPage
	if p.hostID != hostID {
		p.hostID = hostID
		p.items = nil
		p.err = ""
		p.loading = false
		app.refreshNetworks()
	}

	host := app.hostByID(hostID)
	title := "网络"
	if host != nil {
		title = host.Name + " · 网络"
	}
	pageHeader(c, title, "", func() {
		ui.Row(c).Gap(8).Children(func() {
			ui.PrimaryButton(c, "").OnClick(func() {
				p.create = struct {
					name, driver string
					internal     bool
				}{driver: "bridge"}
				p.createOpen = true
			}).Children(func() {
				ui.Icon(c, icons.Plus)
				ui.Text(c, "创建网络")
			})
			ui.Button(c, "").Tooltip("刷新").OnClick(app.refreshNetworks).Children(func() {
				ui.Icon(c, icons.Refresh)
			})
		})
	})

	errorBanner(c, p.err, app.dockerHint(), app.refreshNetworks)

	ui.Row(c).Gap(8).AlignItems(ui.Center).Padding(0, 20, 8, 20).Children(func() {
		ui.Icon(c, icons.Search).TextColor(c.Theme().TextMuted)
		ui.TextInput(c, &p.filter).Placeholder("过滤名称").Grow(1)
	})

	if p.loading && len(p.items) == 0 {
		ui.Row(c).Grow(1).Center().Gap(8).Children(func() {
			ui.Spinner(c)
			ui.Text(c, "加载网络中…").TextColor(c.Theme().TextMuted)
		})
	}

	visible := filterByName(p.items, p.filter, func(n docker.DockerNetwork) string { return n.Name })
	p.networksTable = visible
	cols := []ui.TableColumn{
		{Title: "名称"},
		{Title: "驱动", Width: 90},
		{Title: "网段", Width: 160},
		{Title: "内部", Width: 60, Align: ui.Center},
		{Title: "IPv6", Width: 60, Align: ui.Center},
	}
	p.list.Key = func(i int) any { return visible[i].ID }
	ui.Table(c, &p.list, cols, len(visible), func(row, col int) {
		n := p.networksTable[row]
		switch col {
		case 0:
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Text(c, n.Name).SingleLine()
			}).ContextMenu(func(m *ui.Menu) {
				del := m.Item("删除").Chosen()
				if del {
					p.deleteID = n.ID
					p.deleteName = n.Name
					p.deleteAsk = true
				}
			})
		case 1:
			ui.Text(c, n.Driver).TextColor(c.Theme().TextMuted)
		case 2:
			subnet := "—"
			if len(n.IPAM.Config) > 0 {
				subnet = n.IPAM.Config[0].Subnet
			}
			ui.Text(c, subnet).TextColor(c.Theme().TextMuted).SingleLine()
		case 3:
			if n.Internal {
				ui.Text(c, "是").TextColor(c.Theme().TextMuted)
			}
		case 4:
			if n.EnableIPv6 {
				ui.Text(c, "是").TextColor(c.Theme().TextMuted)
			}
		}
	}).Grow(1)

	if len(visible) == 0 && !p.loading && p.err == "" {
		ui.Column(c).Grow(1).Center().Gap(8).Children(func() {
			ui.Icon(c, icons.Network).FontSize(36).TextColor(c.Theme().TextMuted)
			ui.Text(c, "暂无网络").TextColor(c.Theme().TextMuted)
		})
	}

	app.networkCreateDialog(c)
	app.networkDeleteDialog(c)
}

func (app *App) refreshNetworks() {
	p := &app.networksPage
	if p.loading || app.win == nil || p.hostID == "" {
		return
	}
	p.loading = true
	hostID := p.hostID
	go func() {
		items, err := app.svc.ListNetworks(context.Background(), hostID)
		app.update(func() {
			p.loading = false
			if p.hostID != hostID {
				return
			}
			if err != nil {
				p.err = err.Error()
				return
			}
			p.err = ""
			p.items = items
		})
	}()
}

func (app *App) networkCreateDialog(c *ui.Context) {
	p := &app.networksPage
	if !p.createOpen {
		return
	}
	f := &p.create
	t := c.Theme()
	ui.Modal(c, &p.createOpen, func() {
		ui.Column(c).Width(440).Padding(20).Gap(10).Radius(12).
			Background(t.Background).Border(1, t.Border).Children(func() {
			ui.Text(c, "创建网络").FontSize(16).Bold()
			formField(c, "名称", func() {
				ui.TextInput(c, &f.name).AutoFocus().Placeholder("my-net")
			})
			formField(c, "驱动", func() {
				ui.Select(c, &f.driver, []string{"bridge", "host", "macvlan", "none"})
			})
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Checkbox(c, &f.internal, "内部网络（禁用对外出入）")
			})
			ui.Row(c).Gap(8).Justify(ui.End).Margin(8, 0, 0, 0).Children(func() {
				ui.Button(c, "取消").OnClick(func() { p.createOpen = false })
				ui.PrimaryButton(c, "创建").OnClick(func() {
					if f.name == "" {
						app.showToast("请填写名称")
						return
					}
					name, driver, internal := f.name, f.driver, f.internal
					p.createOpen = false
					go func() {
						err := app.svc.CreateNetwork(context.Background(), p.hostID,
							docker.CreateNetworkOptions{Name: name, Driver: driver, Internal: internal})
						app.update(func() {
							if err != nil {
								app.showToast("创建失败：" + err.Error())
								return
							}
							app.showToast("网络已创建")
							app.refreshNetworks()
						})
					}()
				})
			})
		})
	})
}

func (app *App) networkDeleteDialog(c *ui.Context) {
	p := &app.networksPage
	if !p.deleteAsk {
		return
	}
	switch ui.AlertDialog(c, &p.deleteAsk,
		"删除网络「"+p.deleteName+"」？",
		"内置网络（bridge/host/none）不可删除；已接入的容器需先断开。",
		"取消", "删除") {
	case 1:
		id := p.deleteID
		go func() {
			err := app.svc.RemoveNetwork(context.Background(), p.hostID, id)
			app.update(func() {
				if err != nil {
					app.showToast("删除失败：" + err.Error())
					return
				}
				app.showToast("网络已删除")
				app.refreshNetworks()
			})
		}()
	}
}

// ---- 审计 ----

// auditPageState 审计页状态
type auditPageState struct {
	hostID  string // 仅用于路由占位；审计数据为全局（不按主机隔离）
	logs    []model.AuditLog
	total   int64
	page    int
	method  string
	path    string
	loading bool
	err     string
	list    ui.ListState
}

// auditView 审计日志页：按方法/路径过滤 + 分页。
func (app *App) auditView(c *ui.Context, r *ui.Route, hostID string) {
	p := &app.auditPage
	if p.hostID != hostID {
		p.hostID = hostID
		p.page = 1
		app.loadAudit()
	}

	pageHeader(c, "审计日志", fmt.Sprintf("共 %d 条", p.total), func() {
		ui.Row(c).Gap(8).Children(func() {
			ui.Button(c, "").Tooltip("刷新").OnClick(func() { app.loadAudit() }).Children(func() {
				ui.Icon(c, icons.Refresh)
			})
		})
	})

	if p.err != "" {
		errorBanner(c, p.err, "", func() { app.loadAudit() })
	}

	// 过滤行
	ui.Row(c).Gap(8).AlignItems(ui.Center).Padding(0, 20, 8, 20).Children(func() {
		ui.Select(c, &p.method, []string{"", "GET", "POST", "PUT", "DELETE"}).OnChange(func() {
			p.page = 1
			app.loadAudit()
		})
		ui.TextInput(c, &p.path).Placeholder("路径包含…（回车应用）").Grow(1).OnSubmit(func() {
			p.page = 1
			app.loadAudit()
		})
	})

	if p.loading && len(p.logs) == 0 {
		ui.Row(c).Grow(1).Center().Gap(8).Children(func() {
			ui.Spinner(c)
			ui.Text(c, "加载审计日志…").TextColor(c.Theme().TextMuted)
		})
	}

	cols := []ui.TableColumn{
		{Title: "时间", Width: 150},
		{Title: "方法", Width: 80},
		{Title: "路径"},
		{Title: "状态", Width: 70, Align: ui.Center},
		{Title: "耗时", Width: 90, Align: ui.End},
		{Title: "结果"},
	}
	t := c.Theme()
	p.list.Key = func(i int) any { return p.logs[i].ID }
	ui.Table(c, &p.list, cols, len(p.logs), func(row, col int) {
		l := p.logs[row]
		switch col {
		case 0:
			ui.Text(c, l.CreatedAt.Local().Format("01-02 15:04:05")).TextColor(t.TextMuted)
		case 1:
			ui.Text(c, l.Method)
		case 2:
			ui.Text(c, l.Path).SingleLine()
		case 3:
			if l.Status < 400 {
				statusDot(c, t.Success)
				ui.Text(c, fmt.Sprint(l.Status)).TextColor(t.TextMuted)
			} else {
				statusDot(c, t.Danger)
				ui.Text(c, fmt.Sprint(l.Status)).TextColor(t.Danger)
			}
		case 4:
			ui.Text(c, fmt.Sprintf("%dms", l.Latency)).TextColor(t.TextMuted)
		case 5:
			ui.Text(c, l.Message).TextColor(t.TextMuted).SingleLine()
		}
	}).Grow(1)

	// 分页
	totalPages := (p.total + 49) / 50
	if totalPages < 1 {
		totalPages = 1
	}
	ui.Row(c).Gap(8).AlignItems(ui.Center).Padding(8, 20, 12, 20).Children(func() {
		ui.Button(c, "上一页").Disabled(p.page <= 1).OnClick(func() {
			p.page--
			app.loadAudit()
		})
		ui.Text(c, fmt.Sprintf("%d / %d", p.page, totalPages)).TextColor(t.TextMuted)
		ui.Button(c, "下一页").Disabled(int64(p.page) >= totalPages).OnClick(func() {
			p.page++
			app.loadAudit()
		})
	})
}

// loadAudit 后台加载审计页。
func (app *App) loadAudit() {
	p := &app.auditPage
	if app.win == nil {
		return
	}
	p.loading = true
	page, method, path := p.page, p.method, p.path
	go func() {
		res, err := app.svc.ListAuditLogs(service.AuditQuery{Page: page, PageSize: 50, Method: method, Path: path})
		app.update(func() {
			p.loading = false
			if page != p.page || method != p.method || path != p.path {
				return
			}
			if err != nil {
				p.err = err.Error()
				return
			}
			p.err = ""
			p.logs = res.Logs
			p.total = res.Total
		})
	}()
}
