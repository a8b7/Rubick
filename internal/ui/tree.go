package appui

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"

	"rubick/internal/docker"
	"rubick/internal/model"
	"rubick/internal/ui/icons"
)

// 侧栏资源树（对齐 web 端 HostTree/ResourceGroup 的信息架构）：
//
//	主机行（在线点/右键菜单：详情·编辑·测试·设默认·删除）
//	  ├ 容器组（数量徽标）           ← 组行点击展开；条目点击直达详情
//	  │   ├ ▸ 各容器（状态点）
//	  ├ 镜像组 / 卷组 / 网络组 / Compose 组
//
// 树扁平化为 rows 交给 ui.List 虚拟化渲染；展开状态与每主机的资源缓存
// 存在 App。资源条目点击经 router.Push 打开详情页；树在 router.View
// 之外构建，页面切换时保持不变（保留选中与展开状态）。

// treeKind 行类型
type treeKind int

const (
	treeHost treeKind = iota
	treeGroup
	treeSub // compose 项目子分组（容器组内）
	treeItem
)

// treeRow 树的一行（扁平化结果）
type treeRow struct {
	kind    treeKind
	depth   int // 缩进：主机 0、组 1、条目 2
	hostID  string
	resType string // group/item: container/image/volume/network/compose
	id      string // item: 资源 ID
	name    string
	state   string // item: 容器/Compose 状态（着色点）
	sub     string // item: 副标题（镜像大小等）
	key     string // 列表 Key 与选中标识
}

func (r treeRow) selection() string { return r.key }

// hostTreeCache 一台主机的资源缓存
type hostTreeCache struct {
	loading   bool
	err       string
	container []docker.ContainerInfo
	image     []docker.ImageInfo
	volume    []docker.VolumeInfo
	network   []docker.DockerNetwork
	compose   []model.ComposeProject
}

// treeResTypes 侧栏资源组（顺序与 web 一致）
var treeResTypes = []struct{ typ, label string }{
	{"container", "容器"}, {"image", "镜像"}, {"volume", "卷"},
	{"network", "网络"}, {"compose", "Compose"},
}

// groupCount 组内条目数；container 组另计运行数
func groupCount(cache *hostTreeCache, typ string) (n, running int) {
	if cache == nil {
		return 0, 0
	}
	switch typ {
	case "container":
		n = len(cache.container)
		for _, ct := range cache.container {
			if ct.State == "running" {
				running++
			}
		}
	case "image":
		n = len(cache.image)
	case "volume":
		n = len(cache.volume)
	case "network":
		n = len(cache.network)
	case "compose":
		n = len(cache.compose)
	}
	return n, running
}

// hostTreeRows 扁平化当前可见行（主线程调用）
func (app *App) hostTreeRows() []treeRow {
	var rows []treeRow
	for i := range app.hosts {
		h := &app.hosts[i]
		rows = append(rows, treeRow{
			kind: treeHost, hostID: h.ID, name: h.Name, key: "h:" + h.ID,
		})
		if !app.expandedHosts[h.ID] {
			continue
		}
		cache := app.treeCache[h.ID]
		for _, g := range treeResTypes {
			n, _ := groupCount(cache, g.typ)
			rows = append(rows, treeRow{
				kind: treeGroup, depth: 1, hostID: h.ID, resType: g.typ,
				name: g.label, sub: fmt.Sprint(n),
				key: "g:" + h.ID + ":" + g.typ,
			})
			if n == 0 || !app.expandedGroups[h.ID+":"+g.typ] {
				continue
			}
			switch g.typ {
			case "container":
				// 按 compose 项目分组（label com.docker.compose.project），对齐 web
				groups, standalone := containerComposeGroups(cache.container)
				for _, grp := range groups {
					subKey := h.ID + ":csub:" + grp.name
					rows = append(rows, treeRow{
						kind: treeSub, depth: 2, hostID: h.ID, resType: "container",
						name: grp.name, sub: fmt.Sprint(len(grp.containers)),
						state: composeSubState(grp.containers),
						key:   "s:" + subKey,
					})
					if !app.expandedCompose[subKey] {
						continue
					}
					for _, ct := range grp.containers {
						rows = append(rows, treeRow{
							kind: treeItem, depth: 3, hostID: h.ID, resType: "container",
							id: ct.ID, name: ct.Name, state: ct.State,
							key: "i:" + h.ID + ":container:" + ct.ID,
						})
					}
				}
				if len(standalone) > 0 {
					subKey := h.ID + ":csub:__standalone__"
					rows = append(rows, treeRow{
						kind: treeSub, depth: 2, hostID: h.ID, resType: "container",
						name: "独立容器", sub: fmt.Sprint(len(standalone)),
						state: composeSubState(standalone),
						key:   "s:" + subKey,
					})
					if app.expandedCompose[subKey] {
						for _, ct := range standalone {
							rows = append(rows, treeRow{
								kind: treeItem, depth: 3, hostID: h.ID, resType: "container",
								id: ct.ID, name: ct.Name, state: ct.State,
								key: "i:" + h.ID + ":container:" + ct.ID,
							})
						}
					}
				}
			case "image":
				for _, im := range cache.image {
					if len(im.RepoTags) == 0 {
						continue // 无标签镜像不入树（列表页可见）
					}
					rows = append(rows, treeRow{
						kind: treeItem, depth: 2, hostID: h.ID, resType: "image",
						id: im.ID, name: imageDisplayName(im), sub: humanSize(im.Size),
						key: "i:" + h.ID + ":image:" + im.ID,
					})
				}
			case "volume":
				for _, v := range cache.volume {
					rows = append(rows, treeRow{
						kind: treeItem, depth: 2, hostID: h.ID, resType: "volume",
						id: v.Name, name: v.Name,
						key: "i:" + h.ID + ":volume:" + v.Name,
					})
				}
			case "network":
				for _, n := range cache.network {
					rows = append(rows, treeRow{
						kind: treeItem, depth: 2, hostID: h.ID, resType: "network",
						id: n.ID, name: n.Name,
						key: "i:" + h.ID + ":network:" + n.ID,
					})
				}
			case "compose":
				for _, cp := range cache.compose {
					rows = append(rows, treeRow{
						kind: treeItem, depth: 2, hostID: h.ID, resType: "compose",
						id: cp.ID, name: cp.Name, state: cp.Status,
						key: "i:" + h.ID + ":compose:" + cp.ID,
					})
				}
			}
		}
	}
	return rows
}

// treeView 侧栏：标题行（Logo + 添加主机）+ 资源树。
func (app *App) treeView(c *ui.Context) {
	t := c.Theme()
	ui.Column(c).Width(272).FillHeight().BorderWidth(0, 1, 0, 0).BorderColor(t.Border).
		Children(func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Padding(14, 14, 10, 14).Children(func() {
				ui.Text(c, "Rubick").FontSize(17).Bold().Grow(1)
				ui.Button(c, "").Tooltip("添加主机").OnClick(func() {
					app.router.Push("/hosts")
					app.openHostForm(nil)
				}).Children(func() {
					ui.Icon(c, icons.Plus)
				})
			})

			if app.hostsErr != "" {
				ui.Column(c).Padding(6, 14).Gap(6).Children(func() {
					ui.Text(c, "加载主机失败").TextColor(t.Danger).FontSize(12)
					ui.Button(c, "重试").OnClick(app.reloadHosts)
				})
			}

			rows := app.hostTreeRows()
			app.treeList.Key = func(i int) any { return rows[i].key }
			app.treeRows = rows
			ui.List(c, &app.treeList, len(rows), func(i int) {
				app.treeRowView(c, rows[i])
			}).Grow(1).Padding(2, 6, 8, 6)
		})
}

// treeRowView 渲染一行：hover/选中高亮 + 点击 + 右键菜单。
func (app *App) treeRowView(c *ui.Context, row treeRow) {
	t := c.Theme()
	el := ui.Row(c).Key(row.key).Gap(6).AlignItems(ui.Center).
		Padding(5, 8, 5, float32(8+row.depth*16)).Margin(1, 4).Radius(6).
		Children(func() {
			switch row.kind {
			case treeHost:
				app.treeHostRow(c, row, t)
			case treeGroup:
				app.treeGroupRow(c, row, t)
			case treeSub:
				app.treeSubRow(c, row, t)
			case treeItem:
				app.treeItemRow(c, row, t)
			}
		})
	// hover 与选中背景（Children 之后套用不影响布局）
	if el.Hovered() {
		el.Background(t.SurfaceHover)
	}
	if app.treeSelected == row.selection() {
		el.Background(t.Surface)
	}

	// 行为
	switch row.kind {
	case treeHost:
		el.OnClick(func() { app.toggleTreeHost(row.hostID) })
		el.ContextMenu(func(m *ui.Menu) {
			if m.Item("主机管理").Chosen() {
				app.router.Push("/hosts")
			}
			if m.Item("测试连接").Chosen() {
				app.testHost(row.hostID)
			}
			if h := app.hostByID(row.hostID); h != nil {
				if m.Item("设为默认").Disabled(h.IsDefault || h.Type == "local").Chosen() {
					app.setDefaultHost(h.ID)
				}
			}
			m.Separator()
			if m.Item("删除").Chosen() {
				if h := app.hostByID(row.hostID); h != nil {
					app.askDeleteHost(h)
				}
			}
		})
	case treeGroup:
		el.OnClick(func() { app.toggleTreeGroup(row.hostID, row.resType) })
		el.ContextMenu(func(m *ui.Menu) {
			if m.Item("打开列表").Chosen() {
				app.router.Push("/h/" + row.hostID + "/" + row.resType + "s")
			}
		})
	case treeSub:
		el.OnClick(func() { app.toggleTreeSub(strings.TrimPrefix(row.key, "s:")) })
		el.ContextMenu(func(m *ui.Menu) {
			if m.Item("全部启动").Chosen() {
				app.composeSubAction("start", row)
			}
			if m.Item("全部重启").Chosen() {
				app.composeSubAction("restart", row)
			}
			if m.Item("全部停止").Chosen() {
				app.composeSubAction("stop", row)
			}
		})
	case treeItem:
		r := row
		el.OnClick(func() { app.selectTree(r) })
		el.ContextMenu(func(m *ui.Menu) {
			if m.Item("打开详情").Chosen() {
				app.selectTree(r)
			}
			if r.resType == "container" {
				m.Separator()
				if m.Item("启动").Chosen() {
					app.containerTreeAction("start", r.hostID, r.id)
				}
				if m.Item("停止").Chosen() {
					app.containerTreeAction("stop", r.hostID, r.id)
				}
				if m.Item("重启").Chosen() {
					app.containerTreeAction("restart", r.hostID, r.id)
				}
			}
		})
	}
}

// treeHostRow 主机行内容：chevron + 名称 + 在线点/加载中
func (app *App) treeHostRow(c *ui.Context, row treeRow, t *ui.Theme) {
	expanded := app.expandedHosts[row.hostID]
	chev := ui.Icon(c, icons.ChevronRight).TextColor(t.TextMuted)
	if expanded {
		chev.Rotate(90)
	}
	name := ui.Text(c, row.name).Grow(1).SingleLine()
	if app.treeSelected == row.selection() {
		name.Bold()
	}
	h := app.hostByID(row.hostID)
	if h != nil && h.Type != "local" {
		statusDot(c, stateColor(t, map[bool]string{true: "running", false: "exited"}[h.IsActive || h.Type == "local"]))
	}
	if cache := app.treeCache[row.hostID]; cache != nil && cache.loading {
		ui.Spinner(c)
	}
}

// treeGroupRow 资源组行内容：chevron + 图标色 + 名称 + 数量
func (app *App) treeGroupRow(c *ui.Context, row treeRow, t *ui.Theme) {
	expanded := app.expandedGroups[row.hostID+":"+row.resType]
	chev := ui.Icon(c, icons.ChevronRight).TextColor(t.TextMuted)
	if expanded {
		chev.Rotate(90)
	}
	label := ui.Text(c, row.name).Grow(1).SingleLine()
	if app.treeSelected == row.selection() {
		label.Bold()
	}
	// 容器组有运行实例时数量用绿色
	color := t.TextMuted
	if row.resType == "container" {
		if _, running := groupCount(app.treeCache[row.hostID], "container"); running > 0 {
			color = t.Success
		}
	}
	ui.Text(c, row.sub).FontSize(11).TextColor(color)
}

// treeSubRow compose 子分组行内容：chevron + 运行状态点 + 项目名 + 数量
func (app *App) treeSubRow(c *ui.Context, row treeRow, t *ui.Theme) {
	expanded := app.expandedCompose[strings.TrimPrefix(row.key, "s:")]
	chev := ui.Icon(c, icons.ChevronRight).TextColor(t.TextMuted)
	if expanded {
		chev.Rotate(90)
	}
	statusDot(c, stateColor(t, normalizeTreeState(row.state)))
	ui.Text(c, row.name).Grow(1).SingleLine()
	ui.Text(c, row.sub).FontSize(11).TextColor(t.TextMuted)
}

// treeItemRow 资源条目行内容：状态点 + 名称（+ 副标题）
func (app *App) treeItemRow(c *ui.Context, row treeRow, t *ui.Theme) {
	switch row.resType {
	case "container", "compose":
		statusDot(c, stateColor(t, normalizeTreeState(row.state)))
	default:
		statusDot(c, t.TextMuted)
	}
	name := ui.Text(c, row.name).Grow(1).SingleLine()
	if app.treeSelected == row.selection() {
		name.Bold()
	}
	if row.sub != "" {
		ui.Text(c, row.sub).FontSize(11).TextColor(t.TextMuted)
	}
}

// normalizeTreeState compose 项目状态映射到通用状态色
func normalizeTreeState(status string) string {
	switch status {
	case "running":
		return "running"
	case "error":
		return "dead"
	default:
		return "exited"
	}
}

// composeSubGroup 一个 compose 项目的容器集合
type composeSubGroup struct {
	name       string
	containers []docker.ContainerInfo
}

// containerComposeGroups 按 com.docker.compose.project 标签分组；
// 返回按项目名排序的分组与不属于任何项目的独立容器。
func containerComposeGroups(containers []docker.ContainerInfo) ([]composeSubGroup, []docker.ContainerInfo) {
	index := map[string]int{}
	groups := []composeSubGroup{}
	standalone := []docker.ContainerInfo{}
	for _, ct := range containers {
		proj := ct.Labels["com.docker.compose.project"]
		if proj == "" {
			standalone = append(standalone, ct)
			continue
		}
		if i, ok := index[proj]; ok {
			groups[i].containers = append(groups[i].containers, ct)
			continue
		}
		index[proj] = len(groups)
		groups = append(groups, composeSubGroup{name: proj, containers: []docker.ContainerInfo{ct}})
	}
	// 与 web 一致：按项目名排序
	for i := 1; i < len(groups); i++ {
		for j := i; j > 0 && groups[j].name < groups[j-1].name; j-- {
			groups[j], groups[j-1] = groups[j-1], groups[j]
		}
	}
	return groups, standalone
}

// composeSubState 子分组行状态点：有运行中容器为 running（绿），否则 exited
func composeSubState(containers []docker.ContainerInfo) string {
	for _, ct := range containers {
		if ct.State == "running" {
			return "running"
		}
	}
	return "exited"
}

// toggleTreeSub 展开/收起 compose 子分组。
func (app *App) toggleTreeSub(subKey string) {
	if app.expandedCompose == nil {
		app.expandedCompose = map[string]bool{}
	}
	app.expandedCompose[subKey] = !app.expandedCompose[subKey]
}

// toggleTreeHost 展开/收起主机（懒加载资源缓存）。
func (app *App) toggleTreeHost(hostID string) {
	if app.expandedHosts == nil {
		app.expandedHosts = map[string]bool{}
	}
	app.expandedHosts[hostID] = !app.expandedHosts[hostID]
	if app.expandedHosts[hostID] {
		app.loadTreeCache(hostID)
	}
}

// toggleTreeGroup 展开/收起资源组。
func (app *App) toggleTreeGroup(hostID, resType string) {
	key := hostID + ":" + resType
	if app.expandedGroups == nil {
		app.expandedGroups = map[string]bool{}
	}
	app.expandedGroups[key] = !app.expandedGroups[key]
	if app.expandedGroups[key] {
		app.loadTreeCache(hostID) // 无缓存时补拉
	}
}

// selectTree 选中条目：跳转对应页面。
func (app *App) selectTree(row treeRow) {
	app.treeSelected = row.selection()
	switch row.resType {
	case "container":
		app.router.Push("/h/" + row.hostID + "/containers/" + row.id)
	case "image":
		app.router.Push("/h/" + row.hostID + "/images/" + row.id)
	case "compose":
		app.router.Push("/h/" + row.hostID + "/compose/" + row.id)
	case "volume":
		app.router.Push("/h/" + row.hostID + "/volumes")
	case "network":
		app.router.Push("/h/" + row.hostID + "/networks")
	}
}

// containerTreeAction 树上直接操作容器（不走列表页状态）。
func (app *App) containerTreeAction(action, hostID, id string) {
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
		}
		app.update(func() {
			if err != nil {
				app.showToast("操作失败：" + err.Error())
			} else {
				app.showToast("操作成功")
			}
			app.invalidateTreeHost(hostID)
			// 列表/详情若正显示该主机/容器也刷新
			if app.containersPage.hostID == hostID {
				app.loadContainers()
			}
			if app.detailPage.id == id {
				app.loadContainerDetail()
			}
		})
	}()
}

// composeSubAction 批量启停一个 compose 项目的全部容器（树上子分组右键）。
func (app *App) composeSubAction(action string, row treeRow) {
	cache := app.treeCache[row.hostID]
	if cache == nil {
		return
	}
	var containers []docker.ContainerInfo
	groups, standalone := containerComposeGroups(cache.container)
	if strings.HasSuffix(row.key, ":__standalone__") {
		containers = standalone
	} else {
		proj := row.name
		for _, g := range groups {
			if g.name == proj {
				containers = g.containers
				break
			}
		}
	}
	if len(containers) == 0 {
		return
	}
	hostID := row.hostID
	count := len(containers)
	go func() {
		ctx := context.Background()
		var failed []string
		for _, ct := range containers {
			var err error
			switch action {
			case "start":
				err = app.svc.StartContainer(ctx, hostID, ct.ID)
			case "stop":
				err = app.svc.StopContainer(ctx, hostID, ct.ID, nil)
			case "restart":
				err = app.svc.RestartContainer(ctx, hostID, ct.ID, nil)
			}
			if err != nil {
				failed = append(failed, ct.Name+": "+err.Error())
			}
		}
		app.update(func() {
			if len(failed) > 0 {
				app.showToast(fmt.Sprintf("部分失败（%d/%d）：%s", len(failed), count, strings.Join(failed, "；")))
			} else {
				app.showToast(fmt.Sprintf("%d 个容器已全部%s", count,
					map[string]string{"start": "启动", "stop": "停止", "restart": "重启"}[action]))
			}
			app.invalidateTreeHost(hostID)
			if app.containersPage.hostID == hostID {
				app.loadContainers()
			}
			if app.detailPage.hostID == hostID {
				app.loadContainerDetail()
			}
		})
	}()
}

// loadTreeCache 拉取一台主机的全部资源（并发拉取，全部完成后一次提交）。
func (app *App) loadTreeCache(hostID string) {
	if app.treeCache == nil {
		app.treeCache = map[string]*hostTreeCache{}
	}
	if cache := app.treeCache[hostID]; cache != nil && cache.loading {
		return
	}
	app.treeCache[hostID] = &hostTreeCache{loading: true}
	if app.win != nil {
		app.win.Invalidate()
	}
	go func() {
		cache := &hostTreeCache{}
		ctx := context.Background()
		var wg sync.WaitGroup
		var mu sync.Mutex
		run := func(f func() error) {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if err := f(); err != nil {
					mu.Lock()
					if cache.err == "" {
						cache.err = err.Error()
					}
					mu.Unlock()
				}
			}()
		}
		run(func() error {
			items, err := app.svc.ListContainers(ctx, hostID, true)
			cache.container = items
			return err
		})
		run(func() error {
			items, err := app.svc.ListImages(ctx, hostID)
			cache.image = items
			return err
		})
		run(func() error {
			items, err := app.svc.ListVolumes(ctx, hostID)
			cache.volume = items
			return err
		})
		run(func() error {
			items, err := app.svc.ListNetworks(ctx, hostID)
			cache.network = items
			return err
		})
		run(func() error {
			items, err := app.svc.ListComposeProjects(hostID)
			cache.compose = items
			return err
		})
		wg.Wait()
		app.update(func() {
			cache.loading = false
			app.treeCache[hostID] = cache
		})
	}()
}

// invalidateTreeHost 资源变更后刷新对应主机缓存（有展开才重拉）。
func (app *App) invalidateTreeHost(hostID string) {
	if hostID == "" {
		return
	}
	delete(app.treeCache, hostID)
	if app.expandedHosts[hostID] {
		app.loadTreeCache(hostID)
	}
}
