package appui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/docker/docker/pkg/jsonmessage"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"rubick/internal/docker"
	"rubick/internal/model"
	"rubick/internal/ui/icons"
)

// 镜像页（迁移计划 N2-4）：列表/过滤/拉取/构建/推送/打标签/删除/清理/
// 详情（inspect+历史）/镜像仓库凭据管理。长操作（pull/push/build）经
// 进度弹窗展示 JSONMessage 流。

// imagesPageState 镜像页 UI 状态
type imagesPageState struct {
	hostID  string
	items   []docker.ImageInfo
	loading bool
	err     string
	filter  string
	list    ui.ListState

	// 拉取/构建对话框
	pullOpen  bool
	pull      pullForm
	buildOpen bool
	build     buildForm

	// 打标签/推送/删除/清理
	tagOpen    bool
	tagID      string
	tagName    string
	tagForm    struct{ repo, tag string }
	pushOpen   bool
	pushID     string
	pushName   string
	pushReg    string // 选中的 registry ID（"" = 不带凭据）
	deleteAsk  bool
	deleteID   string
	deleteName string
	pruneAsk   bool

	// 镜像仓库凭据管理对话框
	regOpen    bool
	registries []model.Registry
	regForm    registryForm
	regEditID  string // 空 = 新建
	regTesting string // 正在测试的 registry ID
	regErr     string

	// 长操作进度弹窗（nil = 无进行中/待关闭的操作）
	progress *opProgress
}

// pullForm 拉取表单
type pullForm struct {
	image    string
	platform string
	regID    string // 选中仓库（"" = 匿名）
}

// buildForm 构建表单
type buildForm struct {
	tag        string
	dir        string // 构建上下文目录（原生对话框选择）
	dockerfile string
	platform   string
	noCache    bool
	picking    bool
}

// registryForm 仓库凭据表单
type registryForm struct {
	name, server, username, password, description string
}

// opProgress 长操作进度（pull/push/build 共用）
type opProgress struct {
	title   string
	lines   []string
	running bool
	err     string
	ok      bool
	open    bool
	cancel  context.CancelFunc
}

// imagesView 镜像页
func (app *App) imagesView(c *ui.Context, r *ui.Route, hostID string) {
	p := &app.imagesPage
	if p.hostID != hostID {
		p.hostID = hostID
		p.items = nil
		p.err = ""
		p.loading = false
		app.refreshImages()
	}

	host := app.hostByID(hostID)
	title := "镜像"
	if host != nil {
		title = host.Name + " · 镜像"
	}
	pageHeader(c, title, "", func() {
		ui.Row(c).Gap(8).Children(func() {
			ui.Button(c, "").OnClick(func() { app.openRegDialog() }).Children(func() {
				ui.Icon(c, icons.Database)
				ui.Text(c, "镜像仓库")
			})
			ui.Button(c, "").OnClick(app.openBuildDialog).Children(func() {
				ui.Icon(c, icons.Pencil)
				ui.Text(c, "构建")
			})
			ui.PrimaryButton(c, "").OnClick(func() { p.pullOpen = true }).Children(func() {
				ui.Icon(c, icons.Plus)
				ui.Text(c, "拉取镜像")
			})
			ui.Button(c, "").Tooltip("刷新").OnClick(app.refreshImages).Children(func() {
				ui.Icon(c, icons.Refresh)
			})
		})
	})

	errorBanner(c, p.err, app.dockerHint(), app.refreshImages)

	// 过滤 + 清理
	ui.Row(c).Gap(8).AlignItems(ui.Center).Padding(0, 20, 8, 20).Children(func() {
		ui.Icon(c, icons.Search).TextColor(c.Theme().TextMuted)
		ui.TextInput(c, &p.filter).Placeholder("过滤名称 / ID").Grow(1)
		ui.Button(c, "").Tooltip("清理未使用镜像").OnClick(func() { p.pruneAsk = true }).Children(func() {
			ui.Icon(c, icons.Trash)
		})
	})

	if p.loading && len(p.items) == 0 {
		ui.Row(c).Grow(1).Center().Gap(8).Children(func() {
			ui.Spinner(c)
			ui.Text(c, "加载镜像中…").TextColor(c.Theme().TextMuted)
		})
	}

	visible := app.filteredImages()
	cols := []ui.TableColumn{
		{Title: "名称"},
		{Title: "标签", Width: 56, Align: ui.Center},
		{Title: "大小", Width: 90, Align: ui.End},
		{Title: "创建时间", Width: 130},
		{Title: "ID", Width: 100},
	}
	p.list.Key = func(i int) any { return visible[i].ID }
	tb := ui.Table(c, &p.list, cols, len(visible), func(row, col int) {
		im := visible[row]
		switch col {
		case 0:
			name := ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Text(c, imageDisplayName(im)).SingleLine()
			})
			app.imageRowMenu(name, im)
		case 1:
			ui.Text(c, fmt.Sprint(len(im.RepoTags))).TextColor(c.Theme().TextMuted)
		case 2:
			ui.Text(c, humanSize(im.Size)).TextColor(c.Theme().TextMuted)
		case 3:
			ui.Text(c, formatTime(im.Created)).TextColor(c.Theme().TextMuted)
		case 4:
			ui.Text(c, dockerShortID(im.ID)).TextColor(c.Theme().TextMuted)
		}
	})
	if tb.Submitted() && p.list.Selected != nil &&
		*p.list.Selected >= 0 && *p.list.Selected < len(visible) {
		app.router.Push("/h/" + hostID + "/images/" + visible[*p.list.Selected].ID)
	}

	if len(visible) == 0 && !p.loading && p.err == "" {
		ui.Column(c).Grow(1).Center().Gap(8).Children(func() {
			ui.Icon(c, icons.HardDrive).FontSize(36).TextColor(c.Theme().TextMuted)
			ui.Text(c, "暂无镜像").TextColor(c.Theme().TextMuted)
		})
	}

	// 各对话框
	app.pullDialog(c)
	app.buildDialog(c)
	app.tagDialog(c)
	app.pushDialog(c)
	app.imageDeleteDialog(c)
	app.pruneDialog(c)
	app.registryDialog(c)
	app.progressModal(c)
}

// filteredImages 本地过滤（名称/ID 子串）
func (app *App) filteredImages() []docker.ImageInfo {
	p := &app.imagesPage
	if p.filter == "" {
		return p.items
	}
	q := strings.ToLower(p.filter)
	out := make([]docker.ImageInfo, 0, len(p.items))
	for _, im := range p.items {
		if strings.Contains(strings.ToLower(imageDisplayName(im)), q) ||
			strings.Contains(strings.ToLower(im.ID), q) {
			out = append(out, im)
		}
	}
	return out
}

// imageDisplayName 展示名：第一个 RepoTag，否则 <none>:<short id>
func imageDisplayName(im docker.ImageInfo) string {
	if len(im.RepoTags) > 0 && im.RepoTags[0] != "<none>:<none>" {
		return im.RepoTags[0]
	}
	return "<none>:" + dockerShortID(im.ID)
}

// dockerShortID 镜像 ID 短展示：剥 sha256: 前缀后取 12 位
func dockerShortID(id string) string {
	return shortID(strings.TrimPrefix(id, "sha256:"))
}

// imageRowMenu 行右键菜单
func (app *App) imageRowMenu(e ui.Element, im docker.ImageInfo) {
	e.ContextMenu(func(m *ui.Menu) {
		if m.Item("详情").Chosen() {
			app.router.Push("/h/" + app.imagesPage.hostID + "/images/" + im.ID)
		}
		if m.Item("打标签").Chosen() {
			p := &app.imagesPage
			p.tagID = im.ID
			p.tagName = imageDisplayName(im)
			p.tagForm.repo, p.tagForm.tag = splitImageRef(imageDisplayName(im))
			p.tagOpen = true
		}
		if m.Item("推送").Chosen() {
			p := &app.imagesPage
			p.pushID = im.ID
			p.pushName = imageDisplayName(im)
			p.pushReg = ""
			p.pushOpen = true
		}
		m.Separator()
		if m.Item("删除").Chosen() {
			p := &app.imagesPage
			p.deleteID = im.ID
			p.deleteName = imageDisplayName(im)
			p.deleteAsk = true
		}
	})
}

// splitImageRef 拆 repo:tag（无冒号视为 latest）
func splitImageRef(ref string) (repo, tag string) {
	// 注意镜像名可能带 registry 端口（host:port/repo:tag），取最后一个冒号
	i := strings.LastIndex(ref, ":")
	if i < 0 || strings.Contains(ref[i+1:], "/") {
		return ref, "latest"
	}
	return ref[:i], ref[i+1:]
}

// refreshImages 后台刷新镜像列表。
func (app *App) refreshImages() {
	p := &app.imagesPage
	if p.loading || app.win == nil || p.hostID == "" {
		return
	}
	p.loading = true
	hostID := p.hostID
	go func() {
		items, err := app.svc.ListImages(context.Background(), hostID)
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

// ---- 拉取 ----

func (app *App) pullDialog(c *ui.Context) {
	p := &app.imagesPage
	if !p.pullOpen {
		return
	}
	f := &p.pull
	t := c.Theme()
	ui.Modal(c, &p.pullOpen, func() {
		ui.Column(c).Width(440).Padding(20).Gap(10).Radius(12).
			Background(t.Background).Border(1, t.Border).Children(func() {
			ui.Text(c, "拉取镜像").FontSize(16).Bold()
			formField(c, "镜像名", func() {
				ui.TextInput(c, &f.image).AutoFocus().Placeholder("nginx:latest")
			})
			formField(c, "平台", func() {
				ui.TextInput(c, &f.platform).Placeholder("可选，如 linux/arm64")
			})
			app.registrySelectField(c, &f.regID)
			ui.Row(c).Gap(8).Justify(ui.End).Margin(8, 0, 0, 0).Children(func() {
				ui.Button(c, "取消").OnClick(func() { p.pullOpen = false })
				ui.PrimaryButton(c, "拉取").OnClick(app.submitPull)
			})
		})
	})
}

func (app *App) submitPull() {
	p := &app.imagesPage
	if p.pull.image == "" {
		app.showToast("请填写镜像名")
		return
	}
	p.pullOpen = false
	opts := docker.PullOptions{Image: p.pull.image, Platform: p.pull.platform}
	regID := app.resolveRegID(p.pull.regID)
	app.runImageOp("拉取 "+p.pull.image, func(emit func(string)) error {
		r, err := app.svc.PullImage(context.Background(), p.hostID, opts, regID)
		if err != nil {
			return err
		}
		return drainJSONMessages(r, emit)
	})
}

// ---- 构建 ----

func (app *App) buildDialog(c *ui.Context) {
	p := &app.imagesPage
	if !p.buildOpen {
		return
	}
	f := &p.build
	t := c.Theme()
	ui.Modal(c, &p.buildOpen, func() {
		ui.Column(c).Width(480).Padding(20).Gap(10).Radius(12).
			Background(t.Background).Border(1, t.Border).Children(func() {
			ui.Text(c, "构建镜像").FontSize(16).Bold()
			formField(c, "标签", func() {
				ui.TextInput(c, &f.tag).AutoFocus().Placeholder("myapp:v1")
			})
			ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "上下文目录").Width(88).TextColor(t.TextMuted)
				ui.Text(c, dirDisplay(f.dir)).Grow(1).SingleLine().TextColor(t.TextMuted)
				ui.Button(c, "选择…").OnClick(app.pickBuildDir)
			})
			formField(c, "Dockerfile", func() {
				ui.TextInput(c, &f.dockerfile).Placeholder("Dockerfile")
			})
			formField(c, "平台", func() {
				ui.TextInput(c, &f.platform).Placeholder("可选")
			})
			ui.Checkbox(c, &f.noCache, "不使用缓存")
			ui.Row(c).Gap(8).Justify(ui.End).Margin(8, 0, 0, 0).Children(func() {
				ui.Button(c, "取消").OnClick(func() { p.buildOpen = false })
				ui.PrimaryButton(c, "构建").Disabled(f.picking).OnClick(app.submitBuild)
			})
		})
	})
}

func dirDisplay(dir string) string {
	if dir == "" {
		return "未选择"
	}
	return dir
}

// pickBuildDir 原生目录选择（对话框必须在 goroutine 打开，不阻塞 view）。
func (app *App) pickBuildDir() {
	p := &app.imagesPage
	if p.build.picking {
		return
	}
	p.build.picking = true
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title:     "选择构建上下文目录",
			Directory: true,
		})
		app.update(func() {
			p.build.picking = false
			if err == nil && len(paths) > 0 {
				p.build.dir = paths[0]
			}
		})
	}()
}

func (app *App) submitBuild() {
	p := &app.imagesPage
	f := &p.build
	if f.tag == "" {
		app.showToast("请填写镜像标签")
		return
	}
	if f.dir == "" {
		app.showToast("请选择构建上下文目录")
		return
	}
	dockerfileName := f.dockerfile
	if dockerfileName == "" {
		dockerfileName = "Dockerfile"
	}
	p.buildOpen = false
	tag := f.tag
	dir := f.dir
	title := "构建 " + tag
	noCache := f.noCache
	platform := f.platform
	app.runImageOp(title, func(emit func(string)) error {
		ctxReader, err := docker.TarDirectory(dir)
		if err != nil {
			return err
		}
		r, err := app.svc.BuildImage(context.Background(), p.hostID, ctxReader, docker.BuildOptions{
			Tags:       []string{tag},
			Dockerfile: dockerfileName,
			NoCache:    noCache,
			Platform:   platform,
		})
		if err != nil {
			return err
		}
		return drainJSONMessages(r, emit)
	})
}

// ---- 打标签 / 推送 / 删除 / 清理 ----

func (app *App) tagDialog(c *ui.Context) {
	p := &app.imagesPage
	if !p.tagOpen {
		return
	}
	f := &p.tagForm
	t := c.Theme()
	ui.Modal(c, &p.tagOpen, func() {
		ui.Column(c).Width(440).Padding(20).Gap(10).Radius(12).
			Background(t.Background).Border(1, t.Border).Children(func() {
			ui.Text(c, "打标签 · "+p.tagName).FontSize(16).Bold()
			formField(c, "仓库", func() {
				ui.TextInput(c, &f.repo).AutoFocus().Placeholder("myrepo/myapp")
			})
			formField(c, "标签", func() {
				ui.TextInput(c, &f.tag).Placeholder("latest")
			})
			ui.Row(c).Gap(8).Justify(ui.End).Margin(8, 0, 0, 0).Children(func() {
				ui.Button(c, "取消").OnClick(func() { p.tagOpen = false })
				ui.PrimaryButton(c, "确定").OnClick(func() {
					if f.repo == "" {
						app.showToast("请填写仓库名")
						return
					}
					id, repo, tag := p.tagID, f.repo, f.tag
					p.tagOpen = false
					go func() {
						err := app.svc.TagImage(context.Background(), p.hostID, id, repo, tag)
						app.update(func() {
							if err != nil {
								app.showToast("打标签失败：" + err.Error())
								return
							}
							app.showToast("标签已创建")
							app.refreshImages()
						})
					}()
				})
			})
		})
	})
}

func (app *App) pushDialog(c *ui.Context) {
	p := &app.imagesPage
	if !p.pushOpen {
		return
	}
	t := c.Theme()
	ui.Modal(c, &p.pushOpen, func() {
		ui.Column(c).Width(440).Padding(20).Gap(10).Radius(12).
			Background(t.Background).Border(1, t.Border).Children(func() {
			ui.Text(c, "推送 · "+p.pushName).FontSize(16).Bold()
			app.registrySelectField(c, &p.pushReg)
			ui.Text(c, "推送使用所选仓库的已保存凭据；镜像名需已包含目标仓库地址。").
				FontSize(12).TextColor(t.TextMuted)
			ui.Row(c).Gap(8).Justify(ui.End).Margin(8, 0, 0, 0).Children(func() {
				ui.Button(c, "取消").OnClick(func() { p.pushOpen = false })
				ui.PrimaryButton(c, "推送").OnClick(func() {
					ref := p.pushName
					reg := app.resolveRegID(p.pushReg)
					p.pushOpen = false
					app.runImageOp("推送 "+ref, func(emit func(string)) error {
						r, err := app.svc.PushImage(context.Background(), p.hostID, ref, reg, false)
						if err != nil {
							return err
						}
						return drainJSONMessages(r, emit)
					})
				})
			})
		})
	})
}

func (app *App) imageDeleteDialog(c *ui.Context) {
	p := &app.imagesPage
	if !p.deleteAsk {
		return
	}
	switch ui.AlertDialog(c, &p.deleteAsk,
		"删除镜像「"+p.deleteName+"」？",
		"该镜像的标签将被移除，正在被容器使用的镜像无法删除。",
		"取消", "删除") {
	case 1:
		id := p.deleteID
		go func() {
			err := app.svc.RemoveImage(context.Background(), p.hostID, id, false)
			app.update(func() {
				if err != nil {
					app.showToast("删除失败：" + err.Error())
					return
				}
				app.showToast("镜像已删除")
				app.refreshImages()
			})
		}()
	}
}

func (app *App) pruneDialog(c *ui.Context) {
	p := &app.imagesPage
	if !p.pruneAsk {
		return
	}
	switch ui.AlertDialog(c, &p.pruneAsk,
		"清理未使用镜像？",
		"将删除所有没有被任何容器引用的镜像（dangling + unused），不可恢复。",
		"取消", "清理") {
	case 1:
		go func() {
			report, err := app.svc.PruneImages(context.Background(), p.hostID, false)
			app.update(func() {
				if err != nil {
					app.showToast("清理失败：" + err.Error())
					return
				}
				app.showToast(fmt.Sprintf("已清理 %d 个镜像，释放 %s",
					len(report.ImagesDeleted), humanSize(int64(report.SpaceReclaimed))))
				app.refreshImages()
			})
		}()
	}
}

// ---- 镜像仓库凭据 ----

func (app *App) openRegDialog() {
	p := &app.imagesPage
	p.regOpen = true
	p.regErr = ""
	p.regEditID = ""
	p.regForm = registryForm{}
	app.reloadRegistries()
}

// registrySelectField 表单里的仓库选择。Select 绑定展示串，
// 提交时用 resolveRegID 换回 ID。
func (app *App) registrySelectField(c *ui.Context, selected *string) {
	opts := registryOptions(app.imagesPage.registries)
	if *selected == "" {
		*selected = opts[0]
	}
	ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
		ui.Text(c, "凭据").Width(88).TextColor(c.Theme().TextMuted)
		ui.Select(c, selected, opts)
	})
}

// registryOptions 仓库下拉选项（首项为不带凭据）
func registryOptions(regs []model.Registry) []string {
	opts := []string{"不带凭据"}
	for i := range regs {
		opts = append(opts, regs[i].Name)
	}
	return opts
}

// resolveRegID 展示串 → 仓库 ID（匿名返回 ""）
func (app *App) resolveRegID(display string) string {
	if display == "" || display == "不带凭据" {
		return ""
	}
	for i := range app.imagesPage.registries {
		if app.imagesPage.registries[i].Name == display {
			return app.imagesPage.registries[i].ID
		}
	}
	return ""
}

// reloadRegistries 后台加载仓库列表。
func (app *App) reloadRegistries() {
	go func() {
		registries, err := app.svc.ListRegistries()
		app.update(func() {
			if err != nil {
				app.imagesPage.regErr = err.Error()
				return
			}
			app.imagesPage.registries = registries
		})
	}()
}

// registryDialog 仓库凭据管理：上方列表（编辑/删除/测试），下方新增/编辑表单。
func (app *App) registryDialog(c *ui.Context) {
	p := &app.imagesPage
	if !p.regOpen {
		return
	}
	t := c.Theme()
	f := &p.regForm
	ui.Modal(c, &p.regOpen, func() {
		ui.Column(c).Width(520).Padding(20).Gap(10).Radius(12).
			Background(t.Background).Border(1, t.Border).Children(func() {
			ui.Text(c, "镜像仓库凭据").FontSize(16).Bold()

			// 已保存列表
			for _, reg := range p.registries {
				reg := reg
				ui.Row(c).Gap(8).AlignItems(ui.Center).Padding(6, 8).Radius(6).
					Background(t.Surface).Children(func() {
					ui.Column(c).Grow(1).Gap(1).Children(func() {
						ui.Text(c, reg.Name).SingleLine()
						ui.Text(c, reg.ServerAddress+" · "+reg.Username).
							FontSize(12).TextColor(t.TextMuted).SingleLine()
					})
					if p.regTesting == reg.ID {
						ui.Spinner(c)
					}
					ui.Button(c, "测试").OnClick(func() { app.testRegistry(reg.ID) })
					ui.Button(c, "编辑").OnClick(func() {
						p.regEditID = reg.ID
						p.regForm = registryForm{
							name:        reg.Name,
							server:      reg.ServerAddress,
							username:    reg.Username,
							description: reg.Description,
							// 密码留空 = 不修改
						}
					})
					ui.Button(c, "删除").OnClick(func() {
						id := reg.ID
						go func() {
							err := app.svc.DeleteRegistry(id)
							app.update(func() {
								if err != nil {
									p.regErr = err.Error()
									return
								}
								app.reloadRegistries()
							})
						}()
					})
				})
			}
			if len(p.registries) == 0 {
				ui.Text(c, "暂无保存的仓库，可在下方添加 Docker Hub / 私有仓库凭据").
					FontSize(12).TextColor(t.TextMuted)
			}

			ui.Divider(c)

			// 新增/编辑表单
			formTitle := "添加仓库"
			if p.regEditID != "" {
				formTitle = "编辑仓库（密码留空表示不修改）"
			}
			ui.Text(c, formTitle).Bold()
			ui.Row(c).Gap(8).Children(func() {
				ui.TextInput(c, &f.name).Placeholder("名称，如 Docker Hub").Grow(1)
				ui.TextInput(c, &f.server).Placeholder("地址，如 https://index.docker.io/v1/").Grow(1)
			})
			ui.Row(c).Gap(8).Children(func() {
				ui.TextInput(c, &f.username).Placeholder("用户名").Grow(1)
				ui.TextInput(c, &f.password).Placeholder("密码（编辑时留空不改）").Grow(1)
			})
			ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
				if p.regEditID != "" {
					ui.Button(c, "转为新增").OnClick(func() { p.regEditID = "" })
				}
				ui.PrimaryButton(c, "保存").OnClick(app.saveRegistry)
			})

			if p.regErr != "" {
				ui.Text(c, p.regErr).TextColor(t.Danger)
			}

			ui.Row(c).Gap(8).Justify(ui.End).Margin(8, 0, 0, 0).Children(func() {
				ui.Button(c, "关闭").OnClick(func() { p.regOpen = false })
			})
		})
	})
}

func (app *App) saveRegistry() {
	p := &app.imagesPage
	f := &p.regForm
	if f.name == "" || f.server == "" {
		p.regErr = "名称与地址必填"
		return
	}
	reg := &model.Registry{
		ID:            p.regEditID,
		Name:          f.name,
		ServerAddress: f.server,
		Username:      f.username,
		Password:      f.password,
		Description:   f.description,
	}
	go func() {
		err := app.svc.SaveRegistry(reg)
		app.update(func() {
			if err != nil {
				p.regErr = err.Error()
				return
			}
			p.regEditID = ""
			p.regForm = registryForm{}
			p.regErr = ""
			app.reloadRegistries()
		})
	}()
}

func (app *App) testRegistry(id string) {
	p := &app.imagesPage
	if p.regTesting != "" {
		return
	}
	p.regTesting = id
	app.win.Invalidate()
	go func() {
		status, err := app.svc.TestRegistryLogin(context.Background(), id)
		app.update(func() {
			p.regTesting = ""
			if err != nil {
				p.regErr = "登录失败：" + err.Error()
				return
			}
			p.regErr = ""
			app.showToast("登录成功：" + status)
		})
	}()
}

// ---- 进度弹窗（pull/push/build 共用） ----

// runImageOp 启动长操作并展示进度弹窗（同一时间一个）。
func (app *App) runImageOp(title string, fn func(emit func(string)) error) {
	p := &app.imagesPage
	if p.progress != nil {
		app.showToast("已有操作进行中")
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	prog := &opProgress{title: title, running: true, open: true, cancel: cancel}
	p.progress = prog
	if app.win != nil {
		app.win.Invalidate()
	}
	go func() {
		err := func() error {
			done := make(chan error, 1)
			go func() {
				done <- fn(func(line string) {
					app.update(func() {
						prog.lines = append(prog.lines, line)
						if len(prog.lines) > 200 {
							prog.lines = prog.lines[len(prog.lines)-200:]
						}
					})
				})
			}()
			select {
			case err := <-done:
				return err
			case <-ctx.Done():
				return errors.New("已取消")
			}
		}()
		app.update(func() {
			prog.running = false
			if err != nil && ctx.Err() == nil {
				prog.err = err.Error()
			} else if err == nil {
				prog.ok = true
			}
			app.refreshImages()
		})
	}()
}

// progressModal 进度弹窗：标题 + 尾部日志 + 状态；running 时不可关闭（可取消）。
func (app *App) progressModal(c *ui.Context) {
	p := &app.imagesPage
	prog := p.progress
	if prog == nil {
		return
	}
	t := c.Theme()
	ui.Modal(c, &prog.open, func() {
		ui.Column(c).Width(560).Padding(20).Gap(10).Radius(12).
			Background(t.Background).Border(1, t.Border).Children(func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				if prog.running {
					ui.Spinner(c)
				}
				ui.Text(c, prog.title).FontSize(15).Bold().Grow(1)
				if prog.ok {
					ui.Icon(c, icons.Check).TextColor(t.Success)
					ui.Text(c, "完成").TextColor(t.Success)
				}
				if prog.err != "" {
					ui.Icon(c, icons.CircleAlert).TextColor(t.Danger)
				}
			})
			// 尾部日志（最多展示 10 行）
			start := len(prog.lines) - 10
			if start < 0 {
				start = 0
			}
			ui.Column(c).Height(180).Padding(8).Radius(6).Gap(2).
				Background(t.Surface).Clip().Children(func() {
				if len(prog.lines) == 0 && prog.running {
					ui.Text(c, "连接中…").FontSize(12).TextColor(t.TextMuted)
				}
				for _, line := range prog.lines[start:] {
					ui.Text(c, line).Font(logFontFamily).FontSize(11).SingleLine()
				}
			})
			if prog.err != "" {
				ui.Text(c, prog.err).TextColor(t.Danger)
			}
			ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
				if prog.running {
					ui.Button(c, "取消").OnClick(func() { prog.cancel() })
				} else {
					ui.PrimaryButton(c, "关闭").OnClick(func() {
						prog.cancel()
						p.progress = nil
					})
				}
			})
		})
	})
	if !prog.open && !prog.running {
		prog.cancel()
		p.progress = nil
	}
}

// drainJSONMessages 消费 docker JSONMessage 进度流，转成可展示文本行。
func drainJSONMessages(r io.ReadCloser, emit func(string)) error {
	defer r.Close()
	dec := json.NewDecoder(r)
	for {
		var m jsonmessage.JSONMessage
		if err := dec.Decode(&m); err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}
		if m.Error != nil {
			return errors.New(m.Error.Message)
		}
		switch {
		case m.Stream != "":
			emit(strings.TrimRight(m.Stream, "\n"))
		case m.Status != "" || m.Progress != nil:
			line := m.Status
			if m.ID != "" {
				line += " [" + m.ID + "]"
			}
			if m.Progress != nil && m.Progress.String() != "" {
				line += "  " + m.Progress.String()
			}
			if line != "" {
				emit(line)
			}
		}
	}
}

// humanSize 字节数人性化展示
func humanSize(n int64) string {
	const kb, mb, gb = 1 << 10, 1 << 20, 1 << 30
	switch {
	case n >= gb:
		return fmt.Sprintf("%.2f GB", float64(n)/gb)
	case n >= mb:
		return fmt.Sprintf("%.1f MB", float64(n)/mb)
	case n >= kb:
		return fmt.Sprintf("%.1f KB", float64(n)/kb)
	default:
		return fmt.Sprintf("%d B", n)
	}
}

// ---- 镜像详情页 ----

// imageDetailState 镜像详情状态
type imageDetailState struct {
	hostID, id string
	inspect    *imageInspect
	history    []historyItem
	loading    bool
	err        string
	tab        int // 概览 / 历史
}

// imageInspect 详情页所需字段的裁剪版（避免直接依赖 docker 类型标签）
type imageInspect struct {
	ID           string
	RepoTags     []string
	RepoDigests  []string
	Created      string
	Author       string
	Architecture string
	OS           string
	DockerVer    string
	Size         int64
	Env          []string
	Cmd          []string
	ExposedPorts []string
	Labels       map[string]string
}

type historyItem struct {
	CreatedBy string
	CreatedAt string
	Size      int64
}

// imageDetailView 镜像详情页：概览（inspect 摘要）+ 历史（docker history）。
func (app *App) imageDetailView(c *ui.Context, r *ui.Route, hostID, id string) {
	d := &app.imageDetail
	if d.hostID != hostID || d.id != id {
		d.hostID, d.id = hostID, id
		d.inspect = nil
		d.history = nil
		d.err = ""
		d.loading = false
		app.loadImageDetail()
	}

	t := c.Theme()
	ui.Column(c).Fill().Children(func() {
		ui.Row(c).Gap(10).AlignItems(ui.Center).Padding(14, 20).Children(func() {
			ui.Button(c, "").OnClick(func() { app.router.Back() }).Children(func() {
				ui.Icon(c, icons.ArrowLeft)
				ui.Text(c, "返回")
			})
			name := id
			if d.inspect != nil && len(d.inspect.RepoTags) > 0 {
				name = d.inspect.RepoTags[0]
			}
			ui.Text(c, name).FontSize(16).Bold().Grow(1).SingleLine()
			if d.inspect != nil {
				ui.Text(c, humanSize(d.inspect.Size)).TextColor(t.TextMuted)
			}
			if d.inspect != nil {
				app.imageRowMenu(ui.Row(c).Gap(4).Children(func() {
					ui.Button(c, "").Children(func() { ui.Icon(c, icons.Pencil) })
				}), docker.ImageInfo{ID: d.id, RepoTags: d.inspect.RepoTags})
			}
		})

		ui.Tabs(c, &d.tab, "概览", "历史")
		switch d.tab {
		case 0:
			app.imageOverview(c)
		case 1:
			app.imageHistoryView(c)
		}
	})
}

// imageOverview 概览 tab
func (app *App) imageOverview(c *ui.Context) {
	d := &app.imageDetail
	if d.err != "" {
		errorBanner(c, d.err, app.dockerHint(), app.loadImageDetail)
		return
	}
	if d.loading && d.inspect == nil {
		ui.Row(c).Grow(1).Center().Gap(8).Children(func() {
			ui.Spinner(c)
			ui.Text(c, "加载详情中…").TextColor(c.Theme().TextMuted)
		})
		return
	}
	if d.inspect == nil {
		return
	}
	in := d.inspect
	ui.Scroll(c).Grow(1).Padding(8, 20, 20).Children(func() {
		kvRow(c, "镜像 ID", in.ID)
		if len(in.RepoTags) > 0 {
			kvRow(c, "标签", formatList(in.RepoTags, 6))
		}
		if len(in.RepoDigests) > 0 {
			kvRow(c, "摘要", formatList(in.RepoDigests, 3))
		}
		kvRow(c, "创建时间", in.Created)
		if in.Author != "" {
			kvRow(c, "作者", in.Author)
		}
		kvRow(c, "架构/系统", in.Architecture+" / "+in.OS)
		kvRow(c, "构建版本", in.DockerVer)
		kvRow(c, "大小", humanSize(in.Size))
		if len(in.ExposedPorts) > 0 {
			kvRow(c, "暴露端口", formatList(in.ExposedPorts, 8))
		}
		if len(in.Env) > 0 {
			kvRow(c, "环境变量", formatList(in.Env, 8))
		}
		if len(in.Cmd) > 0 {
			kvRow(c, "默认命令", strings.Join(in.Cmd, " "))
		}
		if len(in.Labels) > 0 {
			for k, v := range in.Labels {
				kvRow(c, "标签 "+k, v)
			}
		}
	})
}

// imageHistoryView 历史 tab
func (app *App) imageHistoryView(c *ui.Context) {
	d := &app.imageDetail
	t := c.Theme()
	if d.loading && len(d.history) == 0 && d.inspect == nil {
		ui.Row(c).Grow(1).Center().Gap(8).Children(func() {
			ui.Spinner(c)
			ui.Text(c, "加载历史中…").TextColor(t.TextMuted)
		})
		return
	}
	if len(d.history) == 0 {
		ui.Column(c).Grow(1).Center().Children(func() {
			ui.Text(c, "暂无历史").TextColor(t.TextMuted)
		})
		return
	}
	cols := []ui.TableColumn{
		{Title: "指令"},
		{Title: "大小", Width: 90, Align: ui.End},
		{Title: "创建时间", Width: 150},
	}
	ui.Table(c, nil, cols, len(d.history), func(row, col int) {
		h := d.history[row]
		switch col {
		case 0:
			ui.Text(c, h.CreatedBy).Font(logFontFamily).FontSize(12).SingleLine()
		case 1:
			ui.Text(c, humanSize(h.Size)).TextColor(t.TextMuted)
		case 2:
			ui.Text(c, h.CreatedAt).TextColor(t.TextMuted)
		}
	}).Grow(1).Padding(0, 20, 16, 20)
}

// loadImageDetail 后台加载 inspect + 历史。
func (app *App) loadImageDetail() {
	d := &app.imageDetail
	if d.loading || app.win == nil || d.id == "" {
		return
	}
	d.loading = true
	hostID, id := d.hostID, d.id
	go func() {
		insp, err := app.svc.GetImage(context.Background(), hostID, id)
		if err != nil {
			app.update(func() {
				d.loading = false
				if d.hostID == hostID && d.id == id {
					d.err = err.Error()
				}
			})
			return
		}
		history, err := app.svc.ImageHistory(context.Background(), hostID, id)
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
			d.inspect = &imageInspect{
				ID:           insp.ID,
				RepoTags:     insp.RepoTags,
				RepoDigests:  insp.RepoDigests,
				Created:      insp.Created,
				Author:       insp.Author,
				Architecture: insp.Architecture,
				OS:           insp.Os,
				DockerVer:    insp.DockerVersion,
				Size:         insp.Size,
				Env:          insp.Config.Env,
				Cmd:          insp.Config.Cmd,
				ExposedPorts: portNames(insp.Config.ExposedPorts),
				Labels:       insp.Config.Labels,
			}
			d.history = make([]historyItem, 0, len(history))
			for _, h := range history {
				d.history = append(d.history, historyItem{
					CreatedBy: h.CreatedBy,
					CreatedAt: time.Unix(h.Created, 0).Format("2006-01-02 15:04"),
					Size:      h.Size,
				})
			}
		})
	}()
}

// portNames 暴露端口集 → ["80/tcp", ...]（nat.PortSet 底层即 map[string]struct{}）
func portNames(ports map[string]struct{}) []string {
	out := make([]string, 0, len(ports))
	for p := range ports {
		out = append(out, p)
	}
	return out
}

// openBuildDialog 打开构建对话框（清空上次表单）。
func (app *App) openBuildDialog() {
	p := &app.imagesPage
	p.build = buildForm{}
	p.buildOpen = true
}
