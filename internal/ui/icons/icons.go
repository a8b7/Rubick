// Package icons 内嵌应用使用的 Lucide 图标子集。
//
// 图标来自 lucide-static v0.469.0（ISC License，© Lucide Contributors），
// 已去除文件内注释；stroke=currentColor，由 ui.Icon 按文字颜色渲染。
package icons

import (
	_ "embed"

	"github.com/egoist/mygo/ui"
)

//go:embed svg/server.svg
var serverRaw []byte

//go:embed svg/box.svg
var boxRaw []byte

//go:embed svg/hard-drive.svg
var hardDriveRaw []byte

//go:embed svg/database.svg
var databaseRaw []byte

//go:embed svg/network.svg
var networkRaw []byte

//go:embed svg/layers.svg
var layersRaw []byte

//go:embed svg/scroll-text.svg
var scrollTextRaw []byte

//go:embed svg/plus.svg
var plusRaw []byte

//go:embed svg/refresh-cw.svg
var refreshRaw []byte

//go:embed svg/trash-2.svg
var trashRaw []byte

//go:embed svg/play.svg
var playRaw []byte

//go:embed svg/square.svg
var squareRaw []byte

//go:embed svg/rotate-cw.svg
var rotateRaw []byte

//go:embed svg/pencil.svg
var pencilRaw []byte

//go:embed svg/plug-zap.svg
var plugZapRaw []byte

//go:embed svg/star.svg
var starRaw []byte

//go:embed svg/search.svg
var searchRaw []byte

//go:embed svg/terminal.svg
var terminalRaw []byte

//go:embed svg/activity.svg
var activityRaw []byte

//go:embed svg/file-text.svg
var fileTextRaw []byte

//go:embed svg/arrow-left.svg
var arrowLeftRaw []byte

//go:embed svg/copy.svg
var copyRaw []byte

//go:embed svg/info.svg
var infoRaw []byte

//go:embed svg/x.svg
var xRaw []byte

//go:embed svg/check.svg
var checkRaw []byte

//go:embed svg/circle-alert.svg
var circleAlertRaw []byte

// 解析一次，全局复用（SVG 结构只读）。
var (
	// Server 主机管理
	Server = ui.MustParseSVG(serverRaw)
	// Box 容器
	Box = ui.MustParseSVG(boxRaw)
	// HardDrive 镜像
	HardDrive = ui.MustParseSVG(hardDriveRaw)
	// Database 卷
	Database = ui.MustParseSVG(databaseRaw)
	// Network 网络
	Network = ui.MustParseSVG(networkRaw)
	// Layers Compose
	Layers = ui.MustParseSVG(layersRaw)
	// ScrollText 审计
	ScrollText = ui.MustParseSVG(scrollTextRaw)
	// Plus 新建
	Plus = ui.MustParseSVG(plusRaw)
	// Refresh 刷新
	Refresh = ui.MustParseSVG(refreshRaw)
	// Trash 删除
	Trash = ui.MustParseSVG(trashRaw)
	// Play 启动
	Play = ui.MustParseSVG(playRaw)
	// Square 停止
	Square = ui.MustParseSVG(squareRaw)
	// Rotate 重启
	Rotate = ui.MustParseSVG(rotateRaw)
	// Pencil 编辑
	Pencil = ui.MustParseSVG(pencilRaw)
	// PlugZap 测试连接
	PlugZap = ui.MustParseSVG(plugZapRaw)
	// Star 默认
	Star = ui.MustParseSVG(starRaw)
	// Search 搜索
	Search = ui.MustParseSVG(searchRaw)
	// Terminal 终端
	Terminal = ui.MustParseSVG(terminalRaw)
	// Activity 统计
	Activity = ui.MustParseSVG(activityRaw)
	// FileText 日志
	FileText = ui.MustParseSVG(fileTextRaw)
	// ArrowLeft 返回
	ArrowLeft = ui.MustParseSVG(arrowLeftRaw)
	// Copy 复制
	Copy = ui.MustParseSVG(copyRaw)
	// Info 信息
	Info = ui.MustParseSVG(infoRaw)
	// X 关闭
	X = ui.MustParseSVG(xRaw)
	// Check 成功
	Check = ui.MustParseSVG(checkRaw)
	// CircleAlert 警告
	CircleAlert = ui.MustParseSVG(circleAlertRaw)
)

//go:embed svg/chevron-right.svg
var chevronRightRaw []byte

// ChevronRight 展开/收起箭头（配合 Rotate 使用）
var ChevronRight = ui.MustParseSVG(chevronRightRaw)

//go:embed svg/folder.svg
var folderRaw []byte

// Folder 目录
var Folder = ui.MustParseSVG(folderRaw)
