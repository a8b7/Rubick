package appui

import (
	"context"
	"fmt"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"rubick/internal/model"
	"rubick/internal/ui/icons"
)

// Compose 三页（迁移计划 N2-6）：项目列表 / 创建-编辑表单 / 详情（服务+日志）。
// 计划 R3：YAML 编辑为等宽纯文本（无高亮），校验交给 docker compose up 的报错。

const composeYAMLLines = 16 // YAML 编辑框最小行数

// composeListState 项目列表页状态
type composeListState struct {
	hostID  string
	items   []model.ComposeProject
	loading bool
	err     string
	list    ui.ListState
	rows    []model.ComposeProject // 当前帧渲染顺序

	// 操作确认
	deleteAsk  bool
	deleteID   string
	deleteName string
	upID       string // 待启动
	downID     string // 待停止
}

// composeFormState 创建/编辑表单页状态
type composeFormState struct {
	hostID   string
	id       string // 空 = 新建
	name     string
	source   string // content | directory
	yaml     string
	workDir  string
	compFile string
	envFile  string
	saving   bool
	err      string
	picking  bool
}

// composeDetailState 详情页状态
type composeDetailState struct {
	hostID    string
	id        string
	proj      *model.ComposeProject
	svcs      []composeSvcRow
	loading   bool
	psLoading bool
	err       string
	log       logViewState
	tab       int // 服务 / 日志
}

type composeSvcRow struct {
	name   string
	state  string
	status string
	ports  string
}

// composeView 路由分发（列表 / 表单 / 详情）
func (app *App) composeRoutes(c *ui.Context, r *ui.Route, hostID, rest string) {
	switch {
	case rest == "new":
		app.composeFormView(c, r, hostID, "")
	case strings.HasSuffix(rest, "/edit"):
		app.composeFormView(c, r, hostID, strings.TrimSuffix(rest, "/edit"))
	default:
		app.composeDetailView(c, r, hostID, rest)
	}
}

// composeListView 项目列表
func (app *App) composeListView(c *ui.Context, r *ui.Route, hostID string) {
	p := &app.composeList
	if p.hostID != hostID {
		p.hostID = hostID
		p.items = nil
		p.err = ""
		p.loading = false
		app.refreshComposeList()
	}

	host := app.hostByID(hostID)
	title := "Compose"
	if host != nil {
		title = host.Name + " · Compose"
	}
	pageHeader(c, title, "管理 Docker Compose 项目", func() {
		ui.Row(c).Gap(8).Children(func() {
			ui.PrimaryButton(c, "").OnClick(func() {
				app.router.Push("/h/" + hostID + "/compose/new")
			}).Children(func() {
				ui.Icon(c, icons.Plus)
				ui.Text(c, "新建项目")
			})
			ui.Button(c, "").Tooltip("刷新").OnClick(app.refreshComposeList).Children(func() {
				ui.Icon(c, icons.Refresh)
			})
		})
	})

	errorBanner(c, p.err, app.dockerHint(), app.refreshComposeList)

	if p.loading && len(p.items) == 0 {
		ui.Row(c).Grow(1).Center().Gap(8).Children(func() {
			ui.Spinner(c)
			ui.Text(c, "加载项目…").TextColor(c.Theme().TextMuted)
		})
	}

	t := c.Theme()
	p.rows = p.items
	cols := []ui.TableColumn{
		{Title: "名称"},
		{Title: "来源", Width: 80},
		{Title: "状态", Width: 90},
		{Title: "更新时间", Width: 150},
	}
	p.list.Key = func(i int) any { return p.rows[i].ID }
	ui.Table(c, &p.list, cols, len(p.rows), func(row, col int) {
		proj := p.rows[row]
		switch col {
		case 0:
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Text(c, proj.Name).SingleLine()
			}).ContextMenu(func(m *ui.Menu) {
				if m.Item("启动（up -d）").Chosen() {
					app.composeAction("up", proj.ID)
				}
				if m.Item("停止（down）").Chosen() {
					app.composeAction("down", proj.ID)
				}
				m.Separator()
				if m.Item("编辑").Chosen() {
					app.router.Push("/h/" + hostID + "/compose/" + proj.ID + "/edit")
				}
				if m.Item("删除项目").Chosen() {
					p.deleteID = proj.ID
					p.deleteName = proj.Name
					p.deleteAsk = true
				}
			})
		case 1:
			src := "内容"
			if proj.SourceType == "directory" {
				src = "目录"
			}
			ui.Text(c, src).TextColor(t.TextMuted)
		case 2:
			st := ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				statusDot(c, stateColor(t, composeStateKey(proj.Status)))
				ui.Text(c, composeStateText(proj.Status))
			})
			app.composeRowMenuHost(st, proj.ID)
		case 3:
			ui.Text(c, proj.UpdatedAt.Local().Format("2006-01-02 15:04")).TextColor(t.TextMuted)
		}
	}).Grow(1)

	if len(p.items) == 0 && !p.loading && p.err == "" {
		ui.Column(c).Grow(1).Center().Gap(8).Children(func() {
			ui.Icon(c, icons.Layers).FontSize(36).TextColor(t.TextMuted)
			ui.Text(c, "暂无 Compose 项目，点击「新建项目」开始").TextColor(t.TextMuted)
		})
	}

	app.composeDeleteDialog(c)
}

// composeStateKey 状态 → 徽标状态键
func composeStateKey(status string) string {
	switch status {
	case "running":
		return "running"
	case "error":
		return "dead"
	default:
		return "exited"
	}
}

// composeStateText 状态文案
func composeStateText(status string) string {
	switch status {
	case "running":
		return "运行中"
	case "error":
		return "异常"
	default:
		return "已停止"
	}
}

// composeRowMenuHost 状态徽标上的行菜单（启动/停止）
func (app *App) composeRowMenuHost(e ui.Element, id string) {
	e.ContextMenu(func(m *ui.Menu) {
		if m.Item("启动（up -d）").Chosen() {
			app.composeAction("up", id)
		}
		if m.Item("停止（down）").Chosen() {
			app.composeAction("down", id)
		}
	})
}

func (app *App) refreshComposeList() {
	p := &app.composeList
	if p.loading || app.win == nil || p.hostID == "" {
		return
	}
	p.loading = true
	hostID := p.hostID
	go func() {
		items, err := app.svc.ListComposeProjects(hostID)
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

// composeAction 后台执行 up/down。
func (app *App) composeAction(action, id string) {
	hostID := app.composeList.hostID
	go func() {
		proj, err := app.svc.GetComposeProject(id)
		if err != nil {
			app.update(func() { app.showToast("获取项目失败：" + err.Error()) })
			return
		}
		switch action {
		case "up":
			_, err = app.svc.ComposeUp(context.Background(), hostID, proj, false)
		case "down":
			_, err = app.svc.ComposeDown(context.Background(), hostID, proj)
		}
		app.update(func() {
			if err != nil {
				app.showToast(proj.Name + " " + action + " 失败：" + err.Error())
				return
			}
			app.showToast(proj.Name + " " + action + " 成功")
			app.refreshComposeList()
			// 详情页若正显示该项目，刷新其服务状态
			if d := &app.composeDetail; d.id == id {
				app.loadComposePs()
			}
		})
	}()
}

func (app *App) composeDeleteDialog(c *ui.Context) {
	p := &app.composeList
	if !p.deleteAsk {
		return
	}
	switch ui.AlertDialog(c, &p.deleteAsk,
		"删除项目「"+p.deleteName+"」？",
		"仅删除项目记录，不影响已启动的容器；如需连同容器移除请先停止。",
		"取消", "删除") {
	case 1:
		id := p.deleteID
		go func() {
			err := app.svc.DeleteComposeProject(id)
			app.update(func() {
				if err != nil {
					app.showToast("删除失败：" + err.Error())
					return
				}
				app.showToast("项目已删除")
				app.refreshComposeList()
			})
		}()
	}
}

// ---- 表单（新建 / 编辑） ----

// composeFormView 创建/编辑表单页。
func (app *App) composeFormView(c *ui.Context, r *ui.Route, hostID, id string) {
	f := &app.composeForm
	// 「新建」每次进入都重置（避免上次未保存的草稿残留）；编辑按 hostID+id 判断
	if id == "" || f.hostID != hostID || f.id != id {
		*f = composeFormState{hostID: hostID, id: id, source: "content", compFile: "docker-compose.yml"}
		if id != "" {
			if proj, err := app.svc.GetComposeProject(id); err == nil {
				f.name = proj.Name
				f.source = proj.SourceType
				f.yaml = proj.Content
				f.workDir = proj.WorkDir
				f.compFile = proj.ComposeFile
				f.envFile = proj.EnvFile
			}
		}
	}
	t := c.Theme()

	title := "新建 Compose 项目"
	if id != "" {
		title = "编辑项目 · " + f.name
	}
	pageHeader(c, title, "", nil)

	ui.Scroll(c).Grow(1).Padding(8, 20, 20).Children(func() {
		ui.Column(c).Gap(10).Children(func() {
			formField(c, "名称", func() {
				ui.TextInput(c, &f.name).AutoFocus().Placeholder("my-stack")
			})
			formField(c, "来源", func() {
				ui.Select(c, &f.source, []string{"content", "directory"})
			})

			if f.source == "content" {
				ui.Text(c, "docker-compose.yml 内容").TextColor(t.TextMuted)
				ui.TextArea(c, &f.yaml).Font(logFontFamily).FontSize(12).
					Height(360).Placeholder("services:\n  web:\n    image: nginx:latest")
			} else {
				ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
					ui.Text(c, "工作目录").Width(88).TextColor(t.TextMuted)
					ui.Text(c, dirDisplay(f.workDir)).Grow(1).SingleLine().TextColor(t.TextMuted)
					ui.Button(c, "选择…").OnClick(app.pickComposeDir)
				})
				ui.Row(c).Gap(8).Children(func() {
					formField(c, "Compose 文件", func() {
						ui.TextInput(c, &f.compFile).Placeholder("docker-compose.yml")
					})
				})
				formField(c, "Env 文件", func() {
					ui.TextInput(c, &f.envFile).Placeholder("可选，如 .env")
				})
			}

			if f.err != "" {
				ui.Text(c, f.err).TextColor(t.Danger)
			}

			ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
				ui.Button(c, "取消").OnClick(func() { app.router.Back() })
				ui.PrimaryButton(c, "").Disabled(f.saving).OnClick(func() { app.saveCompose(false) }).Children(func() {
					ui.Text(c, "保存")
				})
				if f.source == "content" {
					ui.PrimaryButton(c, "").Disabled(f.saving).OnClick(func() { app.saveCompose(true) }).Children(func() {
						ui.Text(c, "保存并启动")
					})
				}
			})
		})
	})
}

// pickComposeDir 原生目录选择。
func (app *App) pickComposeDir() {
	f := &app.composeForm
	if f.picking {
		return
	}
	f.picking = true
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title:     "选择 Compose 项目目录",
			Directory: true,
		})
		app.update(func() {
			f.picking = false
			if err == nil && len(paths) > 0 {
				f.workDir = paths[0]
			}
		})
	}()
}

// saveCompose 保存项目；start=true 时保存后立即启动。
func (app *App) saveCompose(start bool) {
	f := &app.composeForm
	if f.saving {
		return
	}
	if f.name == "" {
		f.err = "请填写名称"
		return
	}
	if f.source == "content" && strings.TrimSpace(f.yaml) == "" {
		f.err = "请填写 compose 文件内容"
		return
	}
	if f.source == "directory" && f.workDir == "" {
		f.err = "请选择工作目录"
		return
	}
	f.saving = true
	f.err = ""

	proj := &model.ComposeProject{
		ID:          f.id,
		Name:        f.name,
		HostID:      f.hostID,
		SourceType:  f.source,
		Content:     f.yaml,
		WorkDir:     f.workDir,
		ComposeFile: f.compFile,
		EnvFile:     f.envFile,
	}
	hostID := f.hostID
	needStart := start
	go func() {
		err := app.svc.SaveComposeProject(proj)
		var startErr error
		if err == nil && needStart {
			_, startErr = app.svc.ComposeUp(context.Background(), hostID, proj, false)
			if startErr != nil {
				err = fmt.Errorf("项目已保存，但启动失败：%w", startErr)
			}
		}
		app.update(func() {
			f.saving = false
			if err != nil {
				f.err = err.Error()
				return
			}
			app.showToast("项目已保存")
			app.refreshComposeList()
			app.router.Replace("/h/" + hostID + "/compose")
		})
	}()
}

// ---- 详情 ----

// composeDetailView 项目详情：服务状态 + 日志流。
func (app *App) composeDetailView(c *ui.Context, r *ui.Route, hostID, id string) {
	d := &app.composeDetail
	if d.hostID != hostID || d.id != id {
		app.stopComposeLogs()
		d.hostID, d.id = hostID, id
		d.proj = nil
		d.svcs = nil
		d.err = ""
		d.loading = false
		d.log = logViewState{}
		app.loadComposeDetail()
	}
	if d.proj == nil && !d.loading {
		app.loadComposeDetail()
	}

	t := c.Theme()
	ui.Column(c).Fill().Children(func() {
		ui.Row(c).Gap(10).AlignItems(ui.Center).Padding(14, 20).Children(func() {
			ui.Button(c, "").OnClick(func() { app.router.Back() }).Children(func() {
				ui.Icon(c, icons.ArrowLeft)
				ui.Text(c, "返回")
			})
			name := id
			if d.proj != nil {
				name = d.proj.Name
			}
			ui.Text(c, name).FontSize(16).Bold().Grow(1).SingleLine()
			if d.proj != nil {
				ui.Text(c, composeStateText(d.proj.Status)).FontSize(12).TextColor(t.TextMuted)
				ui.PrimaryButton(c, "").OnClick(func() { app.composeAction("up", d.id) }).Children(func() {
					ui.Icon(c, icons.Play)
					ui.Text(c, "启动")
				})
				ui.Button(c, "").Tooltip("停止（down）").OnClick(func() { app.composeAction("down", d.id) }).Children(func() {
					ui.Icon(c, icons.Square)
				})
				ui.Button(c, "").Tooltip("编辑").OnClick(func() {
					app.router.Push("/h/" + hostID + "/compose/" + d.id + "/edit")
				}).Children(func() {
					ui.Icon(c, icons.Pencil)
				})
			}
		})

		ui.Tabs(c, &d.tab, "服务", "日志")
		switch d.tab {
		case 0:
			app.composeServicesView(c)
		case 1:
			app.composeLogsView(c)
		}
	})
}

// composeServicesView 服务状态表（Ps 结果）。
func (app *App) composeServicesView(c *ui.Context) {
	d := &app.composeDetail
	t := c.Theme()
	if d.err != "" {
		errorBanner(c, d.err, app.dockerHint(), func() {
			d.err = ""
			app.loadComposePs()
		})
	}
	ui.Row(c).Gap(8).Padding(4, 20, 8, 20).Children(func() {
		ui.Button(c, "").OnClick(app.loadComposePs).Children(func() {
			ui.Icon(c, icons.Refresh)
			ui.Text(c, "刷新状态")
		})
		if d.psLoading {
			ui.Spinner(c)
		}
	})

	if len(d.svcs) == 0 {
		ui.Column(c).Grow(1).Center().Gap(8).Children(func() {
			ui.Text(c, "暂无服务状态，点击「刷新状态」或先启动项目").TextColor(t.TextMuted)
		})
		return
	}

	cols := []ui.TableColumn{
		{Title: "服务"},
		{Title: "状态", Width: 100},
		{Title: "详情", Width: 200},
		{Title: "端口"},
	}
	ui.Table(c, nil, cols, len(d.svcs), func(row, col int) {
		svc := d.svcs[row]
		switch col {
		case 0:
			ui.Text(c, svc.name).SingleLine()
		case 1:
			statusBadge(c, svc.state)
		case 2:
			ui.Text(c, svc.status).TextColor(t.TextMuted).SingleLine()
		case 3:
			ui.Text(c, svc.ports).TextColor(t.TextMuted).SingleLine()
		}
	}).Grow(1).Padding(0, 20, 16, 20)
}

// composeLogsView 日志 tab（复用通用日志面板）。
func (app *App) composeLogsView(c *ui.Context) {
	d := &app.composeDetail
	if !d.log.on {
		app.startComposeLogs()
	}
	app.logPaneView(c, &d.log)
}

// logPaneView 通用日志面板：工具条 + 错误条 + 虚拟列表。
// 开/停由调用方在 view 进入时控制（lg.on 守卫）。
func (app *App) logPaneView(c *ui.Context, lg *logViewState) {
	t := c.Theme()
	ui.Row(c).Gap(8).AlignItems(ui.Center).Padding(0, 20, 8, 20).Children(func() {
		ui.Icon(c, icons.Search).TextColor(t.TextMuted)
		if ui.TextInput(c, &lg.filter).Placeholder("过滤关键字").Grow(1).Changed() {
			rebuildLogFilter(lg)
		}
		if lg.streaming {
			ui.Button(c, "").Tooltip("停止").OnClick(func() {
				lg.cancel()
				lg.streaming = false
			}).Children(func() {
				ui.Icon(c, icons.Square)
			})
		} else {
			ui.PrimaryButton(c, "").Tooltip("继续").OnClick(func() {
				lg.on = false // 允许重开
			}).Children(func() {
				ui.Icon(c, icons.Play)
			})
		}
		ui.Button(c, "").Tooltip("清空").OnClick(func() {
			lg.lines = nil
			lg.filtered = nil
		}).Children(func() {
			ui.Icon(c, icons.Trash)
		})
		ui.Text(c, fmt.Sprintf("%d 行", len(lg.filtered))).FontSize(12).TextColor(t.TextMuted)
	})

	if lg.err != "" {
		errorBanner(c, lg.err, "", nil)
	}

	lg.list.FollowEnd = true
	lg.list.Key = func(i int) any { return lg.lines[lg.filtered[i]].seq }
	ui.List(c, &lg.list, len(lg.filtered), func(i int) {
		line := &lg.lines[lg.filtered[i]]
		ui.Text(c, line.text).Font(logFontFamily).FontSize(12).
			TextColor(logTextColor(t, line)).SingleLine()
	}).Grow(1).Padding(2, 20, 12, 20).Children(func() {
		if len(lg.filtered) == 0 {
			msg := "暂无日志"
			if lg.streaming {
				msg = "已连接，等待输出…"
			}
			ui.Text(c, msg).TextColor(t.TextMuted).Padding(12)
		}
	})
}

// loadComposeDetail 后台加载项目元数据。
func (app *App) loadComposeDetail() {
	d := &app.composeDetail
	if d.loading || app.win == nil || d.id == "" {
		return
	}
	d.loading = true
	hostID, id := d.hostID, d.id
	go func() {
		proj, err := app.svc.GetComposeProject(id)
		app.update(func() {
			d.loading = false
			if d.hostID != hostID || d.id != id {
				return
			}
			if err != nil {
				d.err = err.Error()
				return
			}
			d.proj = proj
			// 元数据到位后顺手刷新服务状态
			app.loadComposePs()
		})
	}()
}

// loadComposePs 后台刷新服务状态。
func (app *App) loadComposePs() {
	d := &app.composeDetail
	if d.psLoading || app.win == nil || d.proj == nil {
		return
	}
	d.psLoading = true
	hostID, proj := d.hostID, d.proj
	go func() {
		statuses, err := app.svc.ComposePs(context.Background(), hostID, proj)
		app.update(func() {
			d.psLoading = false
			if d.hostID != hostID || d.id != proj.ID {
				return
			}
			if err != nil {
				d.err = err.Error()
				return
			}
			d.err = ""
			d.svcs = d.svcs[:0]
			for _, st := range statuses {
				ports := make([]string, 0, len(st.Publishers))
				for _, pub := range st.Publishers {
					if pub.PublishedPort > 0 {
						ports = append(ports, fmt.Sprintf("%d:%d/%s", pub.PublishedPort, pub.TargetPort, pub.Protocol))
					}
				}
				d.svcs = append(d.svcs, composeSvcRow{
					name:   st.Name,
					state:  st.State,
					status: st.Status,
					ports:  strings.Join(ports, ", "),
				})
			}
		})
	}()
}

// startComposeLogs 开始 compose 日志流。
func (app *App) startComposeLogs() {
	d := &app.composeDetail
	if d.log.streaming || app.win == nil {
		return
	}
	if d.proj == nil {
		// 元数据未就绪，标记待开；loadComposeDetail 完成后 tab 重建会再试
		d.log.on = false
		return
	}
	hostID, proj := d.hostID, d.proj
	ctx, cancel := context.WithCancel(context.Background())
	d.log.cancel = cancel
	d.log.on = true
	d.log.streaming = true
	d.log.err = ""

	go func() {
		r, err := app.svc.ComposeLogs(ctx, hostID, proj, "500")
		if err != nil {
			app.update(func() {
				d.log.streaming = false
				if ctx.Err() == nil {
					d.log.err = err.Error()
				}
			})
			return
		}
		defer r.Close()
		app.pumpTextLogStream(ctx, r, &d.log)
	}()
}

// stopComposeLogs 停止 compose 日志流。
func (app *App) stopComposeLogs() {
	lg := &app.composeDetail.log
	if lg.cancel != nil {
		lg.cancel()
		lg.cancel = nil
	}
	lg.streaming = false
}
