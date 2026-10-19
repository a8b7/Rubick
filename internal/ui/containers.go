package appui

import (
	"context"
	"strings"

	"github.com/egoist/mygo/ui"

	"rubick/internal/docker"
	"rubick/internal/ui/icons"
)

// 容器列表 + 详情页（迁移计划 N2-2 基础版）。
// 日志流/终端/统计为 N2-3，本版在详情页以占位 tab 呈现。

// containersPageState 容器列表页状态
type containersPageState struct {
	hostID  string // 当前主机（切换时重置并重新加载）
	all     bool   // 是否包含已停止容器
	items   []docker.ContainerInfo
	loading bool
	err     string
	list    ui.ListState
	busy    map[string]bool // 操作进行中的容器，防重复触发
	create  createContainerState
}

// containerDetailState 容器详情页状态
type containerDetailState struct {
	hostID, id string
	info       *docker.ContainerInfo
	loading    bool
	err        string
	tab        int // 概览/日志/终端/统计
	log        logViewState
	term       termViewState
	stats      statsViewState
	files      filesViewState
}

// containersView 容器列表页
func (app *App) containersView(c *ui.Context, r *ui.Route, hostID string) {
	p := &app.containersPage

	// 主机切换：重置状态并触发一次加载（守卫保证不随帧重复）
	if p.hostID != hostID {
		p.hostID = hostID
		p.items = nil
		p.err = ""
		p.loading = false
		app.loadContainers()
	}

	host := app.hostByID(hostID)
	title := "容器"
	if host != nil {
		title = host.Name + " · 容器"
	}
	pageHeader(c, title, "", func() {
		ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
			ui.Checkbox(c, &p.all, "全部").OnChange(func() {
				app.loadContainers()
			})
			ui.Button(c, "").OnClick(app.loadContainers).Children(func() {
				ui.Icon(c, icons.Refresh)
				ui.Text(c, "刷新")
			})
		})
	})

	if p.err != "" {
		errorBanner(c, p.err, app.dockerHint(), app.loadContainers)
	}

	if p.loading && len(p.items) == 0 {
		ui.Row(c).Grow(1).Center().Gap(8).Padding(24).Children(func() {
			ui.Spinner(c)
			ui.Text(c, "加载容器中…").TextColor(c.Theme().TextMuted)
		})
	}

	cols := []ui.TableColumn{
		{Title: "名称"},
		{Title: "镜像", Width: 220},
		{Title: "状态", Width: 100},
		{Title: "端口", Width: 160},
		{Title: "创建时间", Width: 130},
	}
	p.list.Key = func(i int) any { return p.items[i].ID }
	p.list.Label = func(i int) string { return p.items[i].Name }
	tb := ui.Table(c, &p.list, cols, len(p.items), func(row, col int) {
		ct := p.items[row]
		switch col {
		case 0:
			name := ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Text(c, ct.Name).SingleLine()
			})
			app.containerRowMenu(name, ct)
		case 1:
			ui.Text(c, ct.Image).TextColor(c.Theme().TextMuted).SingleLine()
		case 2:
			st := statusBadge(c, ct.State)
			app.containerRowMenu(st, ct)
		case 3:
			ui.Text(c, formatPorts(ct.Ports)).TextColor(c.Theme().TextMuted).SingleLine()
		case 4:
			ui.Text(c, formatTime(ct.Created)).TextColor(c.Theme().TextMuted)
		}
	}).Grow(1)

	// 双击/回车打开详情
	if tb.Submitted() && p.list.Selected != nil &&
		*p.list.Selected >= 0 && *p.list.Selected < len(p.items) {
		app.openContainerDetail(p.items[*p.list.Selected].ID)
	}

	app.createContainerDialog(c)
}

// containerRowMenu 容器行右键菜单：启动/停止/重启/暂停/恢复/删除。
func (app *App) containerRowMenu(e ui.Element, ct docker.ContainerInfo) {
	e.ContextMenu(func(m *ui.Menu) {
		busy := app.containersPage.busy[ct.ID]
		running := ct.State == "running"
		paused := ct.State == "paused"

		if m.Item("启动").Disabled(running || busy).Chosen() {
			app.containerAction("start", ct.ID)
		}
		if m.Item("停止").Disabled(!running || busy).Chosen() {
			app.containerAction("stop", ct.ID)
		}
		if m.Item("重启").Disabled(!running || busy).Chosen() {
			app.containerAction("restart", ct.ID)
		}
		if m.Item("暂停").Disabled(!running || busy).Chosen() {
			app.containerAction("pause", ct.ID)
		}
		if m.Item("恢复").Disabled(!paused || busy).Chosen() {
			app.containerAction("unpause", ct.ID)
		}
		m.Separator()
		if m.Item("删除").Disabled(busy).Chosen() {
			app.containerAction("remove", ct.ID)
		}
	})
}

// openContainerDetail 跳转容器详情页。
func (app *App) openContainerDetail(id string) {
	app.router.Push("/h/" + app.containersPage.hostID + "/containers/" + id)
}

// containerAction 后台执行容器操作并刷新列表。
func (app *App) containerAction(action, id string) {
	p := &app.containersPage
	if p.busy == nil {
		p.busy = make(map[string]bool)
	}
	if p.busy[id] {
		return
	}
	p.busy[id] = true
	if app.win != nil {
		app.win.Invalidate()
	}

	hostID := p.hostID
	go func() {
		var err error
		ctx := context.Background()
		switch action {
		case "start":
			err = app.svc.StartContainer(ctx, hostID, id)
		case "stop":
			err = app.svc.StopContainer(ctx, hostID, id, nil)
		case "restart":
			err = app.svc.RestartContainer(ctx, hostID, id, nil)
		case "pause":
			err = app.svc.PauseContainer(ctx, hostID, id)
		case "unpause":
			err = app.svc.UnpauseContainer(ctx, hostID, id)
		case "remove":
			// 列表删除统一带 force，避免已停止容器因依赖失败；卷不删
			err = app.svc.RemoveContainer(ctx, hostID, id, true, false)
		}
		app.update(func() {
			p.busy[id] = false
			if err != nil {
				app.showToast("操作失败：" + err.Error())
			} else {
				app.showToast("操作成功")
			}
			// 列表与详情都可能受影响，各刷一次（守卫在各自 load 里）
			app.loadContainers()
			if app.detailPage.id == id {
				app.loadContainerDetail()
			}
			// 侧栏树的容器状态同步
			app.invalidateTreeHost(hostID)
		})
	}()
}

// loadContainers 后台加载容器列表。
func (app *App) loadContainers() {
	p := &app.containersPage
	if p.loading || app.win == nil || p.hostID == "" {
		return
	}
	p.loading = true
	hostID, all := p.hostID, p.all
	go func() {
		items, err := app.svc.ListContainers(context.Background(), hostID, all)
		app.update(func() {
			p.loading = false
			// 期间主机被切换则丢弃过期结果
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

// containerDetailView 容器详情页：头部操作 + 概览（日志/终端/统计为 N2-3）。
func (app *App) containerDetailView(c *ui.Context, r *ui.Route, hostID, id string) {
	d := &app.detailPage
	if d.hostID != hostID || d.id != id {
		// 切换容器：停掉旧会话（日志流/终端/统计）并复位
		app.stopLogStream()
		app.closeTerminal()
		app.stopStats()
		d.hostID, d.id = hostID, id
		d.info = nil
		d.err = ""
		d.loading = false
		d.log = logViewState{}
		d.term = termViewState{}
		d.stats = statsViewState{}
		d.files = filesViewState{}
		app.loadContainerDetail()
	}

	ui.Column(c).Fill().Children(func() {
		// 头部：返回 + 名称 + 状态 + 操作
		ui.Row(c).Gap(10).AlignItems(ui.Center).Padding(14, 20).Children(func() {
			ui.Button(c, "").OnClick(func() { app.router.Back() }).Children(func() {
				ui.Icon(c, icons.ArrowLeft)
				ui.Text(c, "返回")
			})
			name := id
			if d.info != nil {
				name = d.info.Name
			}
			ui.Text(c, name).FontSize(16).Bold().Grow(1).SingleLine()
			if d.info != nil {
				statusBadge(c, d.info.State)
				if d.info.State == "running" {
					ui.Button(c, "").Tooltip("停止").OnClick(func() { app.containerAction("stop", id) }).Children(func() {
						ui.Icon(c, icons.Square)
					})
					ui.Button(c, "").Tooltip("重启").OnClick(func() { app.containerAction("restart", id) }).Children(func() {
						ui.Icon(c, icons.Rotate)
					})
				} else {
					ui.PrimaryButton(c, "").OnClick(func() { app.containerAction("start", id) }).Children(func() {
						ui.Icon(c, icons.Play)
						ui.Text(c, "启动")
					})
				}
			}
		})

		ui.Tabs(c, &d.tab, "基础信息", "日志", "终端", "统计", "文件")
		switch d.tab {
		case 0:
			app.containerOverview(c)
		case 1:
			app.containerLogsView(c)
		case 2:
			app.containerTerminalView(c)
		case 3:
			app.containerStatsView(c)
		case 4:
			app.containerFilesView(c)
		}
	})
}

// containerOverview 概览 tab：基本信息键值列表（可滚动）。
func (app *App) containerOverview(c *ui.Context) {
	d := &app.detailPage
	if d.err != "" {
		errorBanner(c, d.err, app.dockerHint(), app.loadContainerDetail)
		return
	}
	if d.loading && d.info == nil {
		ui.Row(c).Grow(1).Center().Gap(8).Children(func() {
			ui.Spinner(c)
			ui.Text(c, "加载详情中…").TextColor(c.Theme().TextMuted)
		})
		return
	}
	if d.info == nil {
		return
	}
	info := d.info
	ui.Scroll(c).Grow(1).Padding(8, 20, 20).Children(func() {
		kvRow(c, "容器 ID", info.ID)
		kvRow(c, "镜像", info.Image)
		kvRow(c, "镜像 ID", info.ImageID)
		kvRow(c, "状态", stateText(info.State)+"（"+info.Status+"）")
		kvRow(c, "创建时间", formatTime(info.Created))
		if info.Command != "" {
			kvRow(c, "命令", info.Command)
		}
		if len(info.Env) > 0 {
			kvRow(c, "环境变量", formatList(info.Env, 8))
		}
		if info.HostConfig.NetworkMode != "" {
			kvRow(c, "网络模式", info.HostConfig.NetworkMode)
		}
		for _, n := range info.Networks {
			kvRow(c, "网络 "+n.Name, n.IPAddress)
		}
		if ports := formatPorts(info.Ports); ports != "" {
			kvRow(c, "端口", ports)
		}
		for _, m := range info.Mounts {
			kvRow(c, "挂载 "+m.Destination, m.Source)
		}
		if info.RestartPolicy.Name != "" {
			kvRow(c, "重启策略", info.RestartPolicy.Name)
		}
	})
}

// containerTabPlaceholder N2-3 阶段才实现的 tab 的占位。
func (app *App) containerTabPlaceholder(c *ui.Context, icon *ui.SVG, name, phase string) {
	t := c.Theme()
	ui.Column(c).Grow(1).Center().Gap(10).Children(func() {
		ui.Icon(c, icon).FontSize(36).TextColor(t.TextMuted)
		ui.Text(c, name+"功能将在迁移阶段 "+phase+" 实现").TextColor(t.TextMuted)
		ui.Text(c, "日志流 / 终端（libghostty）/ 资源统计").FontSize(12).TextColor(t.TextMuted)
	})
}

// loadContainerDetail 后台加载容器详情。
func (app *App) loadContainerDetail() {
	d := &app.detailPage
	if d.loading || app.win == nil || d.id == "" {
		return
	}
	d.loading = true
	hostID, id := d.hostID, d.id
	go func() {
		info, err := app.svc.GetContainer(context.Background(), hostID, id)
		app.update(func() {
			d.loading = false
			if d.hostID != hostID || d.id != id {
				return
			}
			if err != nil {
				d.err = err.Error()
				return
			}
			d.err = ""
			d.info = info
		})
	}()
}

// formatList 列表前 n 项逗号拼接（超出省略）
func formatList(items []string, n int) string {
	if len(items) > n {
		items = append(append([]string{}, items[:n]...), "…")
	}
	out := ""
	for i, s := range items {
		if i > 0 {
			out += ", "
		}
		out += s
	}
	return out
}

// ---- 创建容器 ----

// createContainerState 创建容器对话框状态
type createContainerState struct {
	open    bool
	name    string
	image   string
	ports   string // "8080:80" 每行一个 / 逗号分隔
	volumes string // "host:container"
	env     string // "KEY=VALUE"
	network string
	restart string
	err     string
	saving  bool
}

// createContainerDialog 创建容器对话框（最小可用集：名称/镜像/端口/卷/环境变量/网络/重启策略）。
func (app *App) createContainerDialog(c *ui.Context) {
	p := &app.containersPage
	if !p.create.open {
		return
	}
	f := &p.create
	t := c.Theme()
	ui.Modal(c, &f.open, func() {
		ui.Column(c).Width(500).Padding(20).Gap(10).Radius(12).
			Background(t.Background).Border(1, t.Border).Children(func() {
			ui.Text(c, "创建容器").FontSize(16).Bold()
			ui.Row(c).Gap(8).Children(func() {
				formField(c, "名称", func() {
					ui.TextInput(c, &f.name).AutoFocus().Placeholder("可选")
				})
			})
			formField(c, "镜像", func() {
				ui.TextInput(c, &f.image).Placeholder("nginx:latest")
			})
			ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "端口映射").Width(88).TextColor(t.TextMuted)
				ui.Text(c, "格式 8080:80，多个用逗号分隔").FontSize(11).TextColor(t.TextMuted)
			})
			ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "").Width(88)
				ui.TextInput(c, &f.ports).Placeholder("8080:80, 443:443").Grow(1)
			})
			ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "卷挂载").Width(88).TextColor(t.TextMuted)
				ui.TextInput(c, &f.volumes).Placeholder("/host/path:/container/path（逗号分隔）").Grow(1)
			})
			ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "环境变量").Width(88).TextColor(t.TextMuted)
				ui.TextInput(c, &f.env).Placeholder("KEY=VALUE（逗号分隔）").Grow(1)
			})
			ui.Row(c).Gap(8).Children(func() {
				formField(c, "网络", func() {
					ui.TextInput(c, &f.network).Placeholder("可选，默认 bridge")
				})
			})
			formField(c, "重启策略", func() {
				ui.Select(c, &f.restart, []string{"", "no", "always", "unless-stopped", "on-failure"})
			})
			if f.err != "" {
				ui.Text(c, f.err).TextColor(t.Danger)
			}
			ui.Row(c).Gap(8).Justify(ui.End).Margin(8, 0, 0, 0).Children(func() {
				ui.Button(c, "取消").OnClick(func() { f.open = false })
				ui.PrimaryButton(c, "创建").Disabled(f.saving).OnClick(app.submitCreateContainer)
			})
		})
	})
}

// splitCSV 去空白逗号分隔
func splitCSV(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// submitCreateContainer 校验并创建容器。
func (app *App) submitCreateContainer() {
	p := &app.containersPage
	f := &p.create
	if f.image == "" {
		f.err = "请填写镜像"
		return
	}
	if f.saving {
		return
	}
	f.saving = true
	f.err = ""

	opts := docker.CreateContainerOptions{
		Name:  f.name,
		Image: f.image,
		Ports: map[string]string{},
	}
	for _, m := range splitCSV(f.ports) {
		kv := strings.SplitN(m, ":", 2)
		if len(kv) == 2 {
			// 容器端口协议默认 tcp；opts.Ports 的键为 "80/tcp" 形态，值为宿主端口
			ports := kv[1]
			if !strings.Contains(ports, "/") {
				ports += "/tcp"
			}
			opts.Ports[ports] = kv[0]
		}
	}
	opts.Volumes = splitCSV(f.volumes)
	opts.Env = splitCSV(f.env)
	if f.network != "" {
		opts.Network = f.network
	}
	if f.restart != "" {
		opts.Restart = f.restart
	}

	hostID := p.hostID
	go func() {
		resp, err := app.svc.CreateContainer(context.Background(), hostID, opts)
		app.update(func() {
			f.saving = false
			if err != nil {
				f.err = err.Error()
				return
			}
			f.open = false
			*f = createContainerState{}
			app.showToast("容器已创建：" + shortID(resp.ID))
			app.loadContainers()
		})
	}()
}
