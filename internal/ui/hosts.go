package appui

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"rubick/internal/model"
	"rubick/internal/service"
	"rubick/internal/ui/icons"
)

// 主机管理页（迁移计划 N2-1）：列表 + 新建/编辑表单 + 连接测试 + 删除确认。
// 列表数据与侧栏共享（app.hosts），操作后统一走 app.reloadHosts() 刷新。

// hostsPageState 主机页 UI 状态
type hostsPageState struct {
	list ui.ListState // 表格选择状态

	// 新建/编辑表单对话框
	formOpen bool
	form     hostForm

	// 删除确认
	deleteAsk  bool
	deleteID   string
	deleteName string

	testing map[string]bool // 正在测试连接的主机
}

// hostForm 主机表单字段（端口用字符串承载输入，保存时解析）
type hostForm struct {
	id string // 空 = 新建

	name, typ, addr, description string
	isDefault, skipTLS           bool
	dockerPort, sshPort          string
	sshUser, sshAuthType         string
	sshPassword, sshPrivateKey   string

	saving bool
	err    string
}

// 下拉选项（存储值即展示值）
var (
	hostTypeOptions     = []string{"local", "tcp", "ssh"}
	hostAuthTypeOptions = []string{"key", "password"}
)

// hostsView 主机管理页
func (app *App) hostsView(c *ui.Context, r *ui.Route) {
	t := c.Theme()
	pageHeader(c, "主机管理", "管理本地与远程 Docker 主机", func() {
		ui.Row(c).Gap(8).Children(func() {
			ui.Button(c, "").OnClick(app.reloadHosts).Children(func() {
				ui.Icon(c, icons.Refresh)
				ui.Text(c, "刷新")
			})
			ui.PrimaryButton(c, "").OnClick(func() { app.openHostForm(nil) }).Children(func() {
				ui.Icon(c, icons.Plus)
				ui.Text(c, "添加主机")
			})
		})
	})

	errorBanner(c, app.hostsErr, app.dockerHint(), app.reloadHosts)

	if len(app.hosts) == 0 && !app.hostsLoading && app.hostsErr == "" {
		ui.Column(c).Grow(1).Center().Gap(8).Children(func() {
			ui.Icon(c, icons.Server).FontSize(36).TextColor(t.TextMuted)
			ui.Text(c, "还没有主机，点击「添加主机」开始").TextColor(t.TextMuted)
		})
	}

	p := &app.hostsPage
	cols := []ui.TableColumn{
		{Title: "名称"},
		{Title: "类型", Width: 70},
		{Title: "地址", Width: 230},
		{Title: "状态", Width: 90},
		{Title: "描述"},
	}
	p.list.Key = func(i int) any { return app.hosts[i].ID }
	p.list.Label = func(i int) string { return app.hosts[i].Name }
	tb := ui.Table(c, &p.list, cols, len(app.hosts), func(row, col int) {
		h := app.hosts[row]
		switch col {
		case 0:
			name := ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Text(c, h.Name).SingleLine()
				if h.IsDefault {
					ui.Badge(c, "默认")
				}
			})
			app.hostRowMenu(name, &h)
		case 1:
			ui.Text(c, h.Type).TextColor(t.TextMuted)
		case 2:
			ui.Text(c, hostAddress(&h)).TextColor(t.TextMuted).SingleLine()
		case 3:
			// is_active 为最近一次连接测试结果；本地主机视为常连
			st := ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				if h.Type == "local" || h.IsActive {
					statusDot(c, t.Success)
					ui.Text(c, "可用")
				} else {
					statusDot(c, t.TextMuted)
					ui.Text(c, "未连接").TextColor(t.TextMuted)
				}
			})
			app.hostRowMenu(st, &h)
		case 4:
			ui.Text(c, h.Description).TextColor(t.TextMuted).SingleLine()
		}
	}).Grow(1)

	// 双击/回车编辑选中行
	if tb.Submitted() && p.list.Selected != nil &&
		*p.list.Selected >= 0 && *p.list.Selected < len(app.hosts) {
		app.openHostForm(&app.hosts[*p.list.Selected])
	}

	app.hostFormDialog(c)
	app.hostDeleteDialog(c)
}

// hostRowMenu 行右键菜单：测试连接 / 设为默认 / 编辑 / 删除。
func (app *App) hostRowMenu(e ui.Element, h *model.Host) {
	e.ContextMenu(func(m *ui.Menu) {
		if app.hostsPage.testing[h.ID] {
			m.Item("测试中…").Disabled(true)
		} else if m.Item("测试连接").Chosen() {
			app.testHost(h.ID)
		}
		if h.Type != "local" {
			if m.Item("设为默认").Disabled(h.IsDefault).Chosen() {
				app.setDefaultHost(h.ID)
			}
		}
		m.Separator()
		if m.Item("编辑").Chosen() {
			app.openHostForm(h)
		}
		if m.Item("删除").Disabled(h.Type == "local").Chosen() {
			app.askDeleteHost(h)
		}
	})
}

// hostAddress 主机地址展示：local 显示本地 socket，远程显示 host:port。
func hostAddress(h *model.Host) string {
	switch h.Type {
	case "local":
		return "本地 Docker Socket"
	case "tcp":
		return h.Host + ":" + strconv.Itoa(h.DockerPort)
	case "ssh":
		return h.SSHUser + "@" + h.Host + ":" + strconv.Itoa(h.SSHPort)
	default:
		return h.Host
	}
}

// openHostForm 打开表单：h 为 nil 时是新建。
func (app *App) openHostForm(h *model.Host) {
	f := &app.hostsPage.form
	*f = hostForm{typ: "local", sshAuthType: "key", dockerPort: "2375", sshPort: "22"}
	if h != nil {
		f.id = h.ID
		f.name = h.Name
		f.typ = h.Type
		f.addr = h.Host
		f.description = h.Description
		f.isDefault = h.IsDefault
		f.skipTLS = h.SkipTLSVerify
		if h.DockerPort > 0 {
			f.dockerPort = strconv.Itoa(h.DockerPort)
		}
		if h.SSHPort > 0 {
			f.sshPort = strconv.Itoa(h.SSHPort)
		}
		f.sshUser = h.SSHUser
		f.sshAuthType = h.SSHAuthType
		if f.sshAuthType == "" {
			f.sshAuthType = "key"
		}
		// 敏感字段不出回显（ClearSensitiveFields 已清空），留空表示不修改
	}
	app.hostsPage.formOpen = true
}

// hostFormDialog 新建/编辑主机对话框。
func (app *App) hostFormDialog(c *ui.Context) {
	p := &app.hostsPage
	if !p.formOpen {
		return
	}
	f := &p.form
	t := c.Theme()

	ui.Modal(c, &p.formOpen, func() {
		ui.Column(c).Width(460).Padding(20).Gap(10).Radius(12).
			Background(t.Background).Border(1, t.Border).Children(func() {
			title := "添加主机"
			if f.id != "" {
				title = "编辑主机"
			}
			ui.Text(c, title).FontSize(16).Bold()

			formField(c, "名称", func() {
				ui.TextInput(c, &f.name).AutoFocus().Placeholder("如 prod-server")
			})
			formField(c, "类型", func() {
				ui.Select(c, &f.typ, hostTypeOptions).OnChange(func() {
					// 切换类型时清掉校验错误
					f.err = ""
				})
			})

			// 远程主机字段
			if f.typ != "local" {
				formField(c, "地址", func() {
					ui.TextInput(c, &f.addr).Placeholder("主机名或 IP")
				})
			}
			if f.typ == "tcp" {
				formField(c, "Docker 端口", func() {
					ui.TextInput(c, &f.dockerPort).Placeholder("2375")
				})
				ui.Checkbox(c, &f.skipTLS, "跳过 TLS 证书验证")
			}
			if f.typ == "ssh" {
				formField(c, "SSH 端口", func() {
					ui.TextInput(c, &f.sshPort).Placeholder("22")
				})
				formField(c, "SSH 用户", func() {
					ui.TextInput(c, &f.sshUser).Placeholder("root")
				})
				formField(c, "认证方式", func() {
					ui.Select(c, &f.sshAuthType, hostAuthTypeOptions)
				})
				if f.sshAuthType == "password" {
					formField(c, "SSH 密码", func() {
						ui.TextInput(c, &f.sshPassword).Password()
					})
				} else {
					formField(c, "SSH 私钥", func() {
						ui.TextArea(c, &f.sshPrivateKey).Height(72).
							Placeholder("-----BEGIN OPENSSH PRIVATE KEY-----")
					})
				}
			}

			formField(c, "描述", func() {
				ui.TextInput(c, &f.description).Placeholder("可选")
			})
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Switch(c, &f.isDefault)
				ui.Text(c, "设为默认主机")
			})

			if f.err != "" {
				ui.Text(c, f.err).TextColor(t.Danger)
			}

			ui.Row(c).Gap(8).Justify(ui.End).Margin(8, 0, 0, 0).Children(func() {
				ui.Button(c, "取消").OnClick(func() { p.formOpen = false })
				ui.PrimaryButton(c, "").Disabled(f.saving).OnClick(app.saveHostForm).Children(func() {
					ui.Text(c, "保存")
				})
			})
		})
	})
}

// formField 表单行：左侧标签固定宽，右侧内容。
func formField(c *ui.Context, label string, field func()) {
	ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
		ui.Text(c, label).Width(88).TextColor(c.Theme().TextMuted)
		field()
	})
}

// saveHostForm 校验并保存表单（后台执行，成功后刷新列表）。
func (app *App) saveHostForm() {
	p := &app.hostsPage
	f := &p.form
	if f.saving {
		return
	}
	// 校验
	if f.name == "" {
		f.err = "请填写名称"
		return
	}
	if f.typ != "local" && f.addr == "" {
		f.err = "请填写地址"
		return
	}
	dockerPort, _ := strconv.Atoi(f.dockerPort)
	sshPort, _ := strconv.Atoi(f.sshPort)

	f.saving = true
	f.err = ""

	if f.id == "" {
		// 新建：构造完整 Host
		h := &model.Host{
			Name:          f.name,
			Type:          f.typ,
			Host:          f.addr,
			Description:   f.description,
			IsDefault:     f.isDefault,
			SkipTLSVerify: f.skipTLS,
			DockerPort:    dockerPort,
			SSHPort:       sshPort,
			SSHUser:       f.sshUser,
			SSHAuthType:   f.sshAuthType,
			SSHPassword:   f.sshPassword,
			SSHPrivateKey: f.sshPrivateKey,
		}
		if h.SSHPort == 0 {
			h.SSHPort = 22
		}
		if h.DockerPort == 0 {
			h.DockerPort = 2375
		}
		go func() {
			err := app.svc.CreateHost(h)
			app.update(func() { app.hostFormDone(err) })
		}()
		return
	}

	// 编辑：只提交出现/变化的字段；敏感字段留空表示不修改
	tcp := f.typ == "tcp"
	ssh := f.typ == "ssh"
	u := service.HostUpdate{
		Name:        &f.name,
		Type:        &f.typ,
		Description: &f.description,
		IsDefault:   &f.isDefault,
	}
	if f.typ != "local" {
		u.Host = &f.addr
	}
	if tcp {
		u.SkipTLSVerify = &f.skipTLS
		if dockerPort > 0 {
			u.DockerPort = &dockerPort
		}
	}
	if ssh {
		if sshPort > 0 {
			u.SSHPort = &sshPort
		}
		u.SSHUser = &f.sshUser
		u.SSHAuthType = &f.sshAuthType
		if f.sshPassword != "" {
			u.SSHPassword = &f.sshPassword
		}
		if f.sshPrivateKey != "" {
			u.SSHPrivateKey = &f.sshPrivateKey
		}
	}
	go func() {
		err := app.svc.UpdateHost(f.id, u)
		app.update(func() { app.hostFormDone(err) })
	}()
}

// hostFormDone 表单保存结果处理（主线程）。
func (app *App) hostFormDone(err error) {
	f := &app.hostsPage.form
	f.saving = false
	if err != nil {
		f.err = err.Error()
		return
	}
	app.hostsPage.formOpen = false
	app.showToast("主机已保存")
	app.reloadHosts()
}

// testHost 后台测试主机连接并刷新状态。
func (app *App) testHost(id string) {
	if app.hostsPage.testing == nil {
		app.hostsPage.testing = make(map[string]bool)
	}
	if app.hostsPage.testing[id] {
		return
	}
	app.hostsPage.testing[id] = true
	if app.win != nil {
		app.win.Invalidate()
	}
	go func() {
		res := app.svc.TestHost(context.Background(), id)
		app.update(func() {
			app.hostsPage.testing[id] = false
			if res.Success {
				app.showToast("连接成功")
			} else {
				app.showToast("连接失败：" + res.Message)
			}
			app.reloadHosts()
		})
	}()
}

// setDefaultHost 设为默认主机。
func (app *App) setDefaultHost(id string) {
	go func() {
		err := app.svc.SetDefaultHost(id)
		app.update(func() {
			if err != nil {
				app.showToast("设置默认主机失败：" + err.Error())
				return
			}
			app.showToast("已设为默认主机")
			app.reloadHosts()
		})
	}()
}

// askDeleteHost 弹出删除确认。
func (app *App) askDeleteHost(h *model.Host) {
	app.hostsPage.deleteID = h.ID
	app.hostsPage.deleteName = h.Name
	app.hostsPage.deleteAsk = true
}

// hostDeleteDialog 删除确认对话框（本地主机不可删，入口已禁用）。
func (app *App) hostDeleteDialog(c *ui.Context) {
	p := &app.hostsPage
	if !p.deleteAsk {
		return
	}
	switch ui.AlertDialog(c, &p.deleteAsk,
		"删除主机「"+p.deleteName+"」？",
		"删除后不可恢复，该主机上的容器/镜像数据不受影响。",
		"取消", "删除") {
	case 1:
		app.deleteHost(p.deleteID)
	}
}

// deleteHost 后台删除主机。
func (app *App) deleteHost(id string) {
	go func() {
		err := app.svc.DeleteHost(id)
		app.update(func() {
			if err != nil {
				app.showToast("删除失败：" + err.Error())
				return
			}
			app.showToast("主机已删除")
			// 当前路由若落在这台主机的页面，回主机管理页
			if strings.Contains(app.router.Path(), id) {
				app.router.Replace("/hosts")
			}
			app.reloadHosts()
		})
	}()
}

// formatTime 时间戳 → 绝对时间展示
func formatTime(unix int64) string {
	return time.Unix(unix, 0).Format("2006-01-02 15:04")
}
