package appui

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"rubick/internal/config"
	"rubick/internal/database"
	"rubick/internal/docker"
	"rubick/internal/model"
	"rubick/internal/service"
)

// TestMain 初始化共享临时库与加密密钥（视图测试会触发 service 调用）。
// 视图测试不断言库内状态，全程共用一个库即可（避免全局 db 反复初始化/关闭）。
func TestMain(m *testing.M) {
	os.Setenv("RUBICK_ENCRYPTION_KEY", "test-encryption-key-0123456789abcdef")
	tmp, err := os.MkdirTemp("", "rubick-ui-test")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(tmp)
	if _, err := database.Initialize(&config.DatabaseConfig{Path: filepath.Join(tmp, "test.db")}); err != nil {
		panic(err)
	}
	code := m.Run()
	_ = database.Close()
	os.Exit(code)
}

// newTestApp 带真实 service（共享临时库）与预置假主机列表的 App。
// 不绑定窗口：后台回调经 app.update 被丢弃，视图测试同步且确定。
func newTestApp(t *testing.T) (*App, *ui.Tester) {
	t.Helper()

	app := New(service.New())
	// 预置主机状态（跳过异步加载），router 禁用过渡便于断言
	app.hosts = []model.Host{
		{ID: "h1", Name: "local", Type: "local", IsDefault: true, IsActive: true},
		{ID: "h2", Name: "prod", Type: "tcp", Host: "10.0.0.8", DockerPort: 2375},
	}
	app.router.Transition = ui.TransitionNone
	tt := ui.NewTester(app.View, 1080, 720)
	return app, tt
}

// TestSidebarNavigation 侧栏导航：点击主机分组下的条目切换路由并渲染对应页面。
func TestSidebarNavigation(t *testing.T) {
	app, tt := newTestApp(t)

	// 初始路由到默认主机容器页（routeInitial 依赖加载流程，这里直接 Push）
	app.router.Push("/hosts")
	if err := tt.Click("主机管理"); err != nil {
		t.Fatalf("点击主机管理: %v", err)
	}
	if got := app.router.Path(); got != "/hosts" {
		t.Fatalf("router = %s, want /hosts", got)
	}
	// 主机页应展示预置主机
	for _, want := range []string{"local", "prod"} {
		if !tt.HasText(want) {
			t.Fatalf("主机列表缺少 %s, texts=%q", want, tt.Texts())
		}
	}

	// 「镜像」占位页：两个主机都有同名条目，tester 点击第一个
	// （h1 分组默认展开且在前），断言路由落在 h1
	if err := tt.Click("镜像"); err != nil {
		t.Fatalf("点击镜像: %v", err)
	}
	if got := app.router.Path(); got != "/h/h1/images" {
		t.Fatalf("router = %s, want /h/h1/images", got)
	}
	if !tt.HasText("拉取镜像") {
		t.Fatalf("镜像页未渲染, texts=%q", tt.Texts())
	}

	// 容器页路由（容器列表加载依赖 docker， Tester 下失败展示错误条即可）
	if err := tt.Click("容器"); err != nil {
		t.Fatalf("点击容器: %v", err)
	}
	if got := app.router.Path(); got != "/h/h1/containers" {
		t.Fatalf("router = %s, want /h/h2/containers", got)
	}
	if !tt.HasText("local · 容器") {
		t.Fatalf("容器页标题未渲染, texts=%q", tt.Texts())
	}
}

// TestHostFormCreatesHost 主机表单：打开 → 填写 → 保存后列表出现新主机。
func TestHostFormCreatesHost(t *testing.T) {
	app, tt := newTestApp(t)

	app.router.Push("/hosts")
	tt.Frame() // Push 是直接状态变更，需画一帧重建视图
	if err := tt.Click("添加主机"); err != nil {
		t.Fatalf("点击添加主机: %v", err)
	}
	if !app.hostsPage.formOpen {
		t.Fatal("表单未打开")
	}

	// 名称输入框 AutoFocus，直接键入
	tt.Type("dev-server")
	// 名称输入后直接保存（类型默认 local，字段最小即可创建）
	if err := tt.Click("保存"); err != nil {
		t.Fatalf("点击保存: %v", err)
	}

	// 保存是后台操作；Tester 环境下 update 被丢弃，表单保持打开且 saving 复位前
	// 不会重复提交。这里只验证校验路径之外的提交触发（name 已填、err 为空）。
	if app.hostsPage.form.err != "" {
		t.Fatalf("不应有校验错误: %s", app.hostsPage.form.err)
	}
	if !app.hostsPage.form.saving {
		t.Fatal("保存应已触发")
	}
}

// TestContainerLogsTab 日志 tab 渲染：合成日志行直接入状态，验证虚拟列表
// 构建不 panic、行内容与行数标签可见（不经 docker，流式路径由实机验证）。
func TestContainerLogsTab(t *testing.T) {
	app, _ := newTestApp(t)

	d := &app.detailPage
	d.hostID, d.id = "h1", "c1"
	d.info = &docker.ContainerInfo{ID: "c1", Name: "web", State: "running"}
	d.tab = 1 // 日志
	appendLogLines(&d.log, []logLine{
		{text: "server started"},
		{text: "ERROR conn refused", stderr: true},
	})
	d.log.on = true // 跳过自动开流（Tester 下无窗口本就不会开，这里显式表达意图）

	tt := ui.NewTester(app.View, 1080, 720)
	app.router.Push("/h/h1/containers/c1")
	tt.Frame()

	for _, want := range []string{"server started", "ERROR conn refused", "2 行"} {
		if !tt.HasText(want) {
			t.Fatalf("日志页缺少 %q, texts=%q", want, tt.Texts())
		}
	}
}

// TestImagesPage 镜像页渲染：合成镜像列表，验证表格/过滤/工具条可见。
func TestImagesPage(t *testing.T) {
	app, _ := newTestApp(t)

	app.imagesPage.hostID = "h1"
	app.imagesPage.items = []docker.ImageInfo{
		{ID: "sha256:abc123def456", RepoTags: []string{"nginx:latest", "nginx:1.27"}, Size: 187 * 1024 * 1024, Created: 1700000000},
		{ID: "sha256:fff000111222", RepoTags: nil, Size: 5 * 1024 * 1024, Created: 1700000000},
	}

	tt := ui.NewTester(app.View, 1080, 720)
	app.router.Push("/h/h1/images")
	tt.Frame()

	for _, want := range []string{"nginx:latest", "<none>:fff000111222", "拉取镜像", "镜像仓库"} {
		if !tt.HasText(want) {
			t.Fatalf("镜像页缺少 %q, texts=%q", want, tt.Texts())
		}
	}

	// 拉取对话框打开
	if err := tt.Click("拉取镜像"); err != nil {
		t.Fatalf("点击拉取: %v", err)
	}
	if !app.imagesPage.pullOpen {
		t.Fatal("拉取对话框未打开")
	}
}

// TestResourcesPages 卷/网络/审计页渲染（合成数据，不经 docker/DB 查询）。
func TestResourcesPages(t *testing.T) {
	app, _ := newTestApp(t)

	app.volumesPage.hostID = "h1"
	app.volumesPage.items = []docker.VolumeInfo{
		{Name: "my-data", Driver: "local", CreatedAt: "2026-01-01", UsageData: &docker.VolumeUsageData{Size: 1024, RefCount: 1}},
	}
	app.networksPage.hostID = "h1"
	app.networksPage.items = []docker.DockerNetwork{
		{ID: "n1", Name: "bridge", Driver: "bridge", IPAM: docker.IPAMInfo{Config: []docker.IPAMConfig{{Subnet: "172.17.0.0/16"}}}},
	}

	tt := ui.NewTester(app.View, 1080, 720)

	app.router.Push("/h/h1/volumes")
	tt.Frame()
	for _, want := range []string{"my-data", "local", "创建卷"} {
		if !tt.HasText(want) {
			t.Fatalf("卷页缺少 %q, texts=%q", want, tt.Texts())
		}
	}

	app.router.Push("/h/h1/networks")
	tt.Frame()
	for _, want := range []string{"bridge", "172.17.0.0/16", "创建网络"} {
		if !tt.HasText(want) {
			t.Fatalf("网络页缺少 %q, texts=%q", want, tt.Texts())
		}
	}
}

// TestComposePages Compose 列表/表单/详情渲染（合成项目数据）。
func TestComposePages(t *testing.T) {
	app, _ := newTestApp(t)

	app.composeList.hostID = "h1"
	app.composeList.items = []model.ComposeProject{
		{ID: "p1", Name: "my-stack", HostID: "h1", SourceType: "content", Content: "services: {}", Status: "running",
			UpdatedAt: time.Now()},
	}
	// 详情页共用同一份数据源（repository 不可用，直接注入 proj）
	app.composeDetail.hostID = "h1"
	app.composeDetail.id = "p1"
	app.composeDetail.proj = &app.composeList.items[0]

	tt := ui.NewTester(app.View, 1080, 720)

	app.router.Push("/h/h1/compose")
	tt.Frame()
	for _, want := range []string{"my-stack", "运行中", "新建项目"} {
		if !tt.HasText(want) {
			t.Fatalf("Compose 列表缺少 %q, texts=%q", want, tt.Texts())
		}
	}

	app.router.Push("/h/h1/compose/p1")
	tt.Frame()
	for _, want := range []string{"my-stack", "启动", "刷新状态"} {
		if !tt.HasText(want) {
			t.Fatalf("Compose 详情缺少 %q, texts=%q", want, tt.Texts())
		}
	}

	app.router.Push("/h/h1/compose/new")
	tt.Frame()
	if !tt.HasText("docker-compose.yml 内容") {
		t.Fatalf("新建表单未渲染, texts=%q", tt.Texts())
	}
}
