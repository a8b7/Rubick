package appui

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"

	"rubick/internal/docker"
	"rubick/internal/ui/icons"
)

// 本文件是页面共用的展示组件与映射工具。

// pageHeader 页头：标题 + 副标题 + 右侧操作区（actions 为 nil 时省略）。
func pageHeader(c *ui.Context, title, subtitle string, actions func()) {
	t := c.Theme()
	head := ui.Row(c).Gap(12).AlignItems(ui.Center).
		Padding(16, 20, 12, 20).Children(func() {
		col := ui.Column(c).Gap(2)
		col.Children(func() {
			ui.Text(c, title).FontSize(17).Bold()
			if subtitle != "" {
				ui.Text(c, subtitle).FontSize(12).TextColor(t.TextMuted)
			}
		})
		if actions != nil {
			ui.Spacer(c)
			actions()
		}
	})
	_ = head
}

// statusDot 彩色圆点（状态徽标的前半部分）
func statusDot(c *ui.Context, color ui.Color) {
	ui.Box(c).Size(8, 8).Radius(999).Background(color)
}

// statusBadge 圆点 + 状态文字
func statusBadge(c *ui.Context, state string) ui.Element {
	t := c.Theme()
	return ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
		statusDot(c, stateColor(t, state))
		ui.Text(c, stateText(state))
	})
}

// errorBanner 错误提示条：消息 + 可选引导 + 可选重试。
func errorBanner(c *ui.Context, msg, hint string, onRetry func()) {
	if msg == "" {
		return
	}
	t := c.Theme()
	ui.Row(c).Gap(8).AlignItems(ui.Center).
		Padding(8, 12).Margin(0, 20, 8, 20).
		Radius(8).Background(t.Danger.Alpha(0.12)).Children(func() {
		ui.Icon(c, icons.CircleAlert).TextColor(t.Danger)
		text := msg
		if hint != "" {
			text += "（" + hint + "）"
		}
		ui.Text(c, text).Grow(1).TextColor(t.Danger).SingleLine()
		if onRetry != nil {
			ui.Button(c, "重试").OnClick(onRetry)
		}
	})
}

// kvRow 详情页的键值行：左侧键名固定宽，右侧值可选复制。
func kvRow(c *ui.Context, k, v string) {
	t := c.Theme()
	ui.Row(c).Gap(12).Padding(6, 0).AlignItems(ui.Start).Children(func() {
		ui.Text(c, k).Width(96).TextColor(t.TextMuted)
		ui.Text(c, v).Grow(1).Selectable()
	})
}

// placeholderView 未移植页面的占位视图（迁移计划 N2 各阶段补齐）。
func (app *App) placeholderView(c *ui.Context, r *ui.Route, icon *ui.SVG, title, phase string) {
	t := c.Theme()
	ui.Column(c).Fill().Center().Gap(10).Children(func() {
		ui.Icon(c, icon).FontSize(40).TextColor(t.TextMuted)
		ui.Text(c, title).FontSize(16).Bold()
		ui.Text(c, "该页面将在迁移阶段 "+phase+" 移植").TextColor(t.TextMuted)
	})
}

// stateText Docker 容器状态的中文展示
func stateText(state string) string {
	switch state {
	case "running":
		return "运行中"
	case "exited":
		return "已退出"
	case "paused":
		return "已暂停"
	case "created":
		return "已创建"
	case "restarting":
		return "重启中"
	case "removing":
		return "删除中"
	case "dead":
		return "异常"
	default:
		return state
	}
}

// stateColor 状态对应的主题色
func stateColor(t *ui.Theme, state string) ui.Color {
	switch state {
	case "running":
		return t.Success
	case "paused":
		return t.Warning
	case "created":
		return t.Accent
	case "exited", "dead":
		return t.TextMuted
	default: // restarting / removing 等异常态
		return t.Danger
	}
}

// formatPorts 端口绑定列表 → 紧凑展示（如 "8080:80/tcp"、"80/tcp"）
func formatPorts(bindings []docker.PortBinding) string {
	parts := make([]string, 0, len(bindings))
	for _, b := range bindings {
		if b.PublicPort > 0 {
			parts = append(parts, fmt.Sprintf("%d:%d/%s", b.PublicPort, b.PrivatePort, b.Type))
		} else {
			parts = append(parts, fmt.Sprintf("%d/%s", b.PrivatePort, b.Type))
		}
	}
	return strings.Join(parts, ", ")
}

// shortID 取 ID 前 12 位展示（与 docker 短 ID 惯例一致）
func shortID(id string) string {
	if len(id) > 12 {
		return id[:12]
	}
	return id
}
