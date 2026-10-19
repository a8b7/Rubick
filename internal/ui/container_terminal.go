package appui

import (
	"context"

	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"

	"rubick/internal/ui/icons"
)

// 容器终端 tab（迁移计划 N2-3，前置 N0-2/D9 结论）：
//   - docker exec（Tty=true 原始 PTY）→ ExecConn → libghostty 终端组件
//   - terminal 插件连接后会向 Conn 发终端查询序列，非交互 shell 不响应会
//     污染行缓冲，故会话建立后先发 ^U（0x15）清行再交给用户
//   - resize 由 terminal → Conn.Resize → ContainerExecResize 传播（字符列/行，
//     非像素）；链路异步，UI 不假设同步完成

// termStateKind 终端会话状态
type termStateKind int

const (
	termIdle     termStateKind = iota // 未开始（tab 首次打开时自动开始）
	termStarting                      // 建立中（加载 lib / exec / 挂载）
	termReady                         // 会话可用
	termExited                        // 会话结束（shell 退出 / 连接断开）
	termFailed                        // 建立失败（不自动重试，避免错误风暴；可手动重开）
)

// termViewState 终端 tab 状态
type termViewState struct {
	state  termStateKind
	err    string
	term   *terminal.Terminal
	conn   interface{ Close() error } // ExecConn（只用于关闭）
	cancel context.CancelFunc
}

// containerTerminalView 终端 tab
func (app *App) containerTerminalView(c *ui.Context) {
	p := &app.detailPage
	tm := &p.term
	t := c.Theme()

	switch {
	case tm.state == termReady && tm.term != nil:
		// 终端视图（自动获焦；session 结束由 watcher goroutine 置态）
		terminal.View(c, tm.term).Grow(1)
		ui.Row(c).Gap(8).AlignItems(ui.Center).Padding(0, 20, 10, 20).Children(func() {
			ui.Spinner(c)
			ui.Text(c, "会话进行中 · /bin/sh").FontSize(12).TextColor(t.TextMuted).Grow(1)
			ui.Button(c, "").OnClick(app.restartTerminal).Children(func() {
				ui.Icon(c, icons.Rotate)
				ui.Text(c, "重开")
			})
		})
	case tm.state == termExited || tm.state == termFailed:
		ui.Column(c).Grow(1).Center().Gap(10).Children(func() {
			ui.Icon(c, icons.Terminal).FontSize(36).TextColor(t.TextMuted)
			msg := "会话已结束"
			if tm.err != "" {
				msg = tm.err
			}
			ui.Text(c, msg).TextColor(t.TextMuted)
			ui.PrimaryButton(c, "").OnClick(app.restartTerminal).Children(func() {
				ui.Icon(c, icons.Play)
				ui.Text(c, "重新打开终端")
			})
		})
	case tm.state == termStarting:
		ui.Row(c).Grow(1).Center().Gap(8).Children(func() {
			ui.Spinner(c)
			ui.Text(c, "正在连接容器终端…").TextColor(t.TextMuted)
		})
	default: // termIdle：自动开始（失败进入 termFailed，不会走到这里反复重试）
		app.startTerminal()
		ui.Row(c).Grow(1).Center().Gap(8).Children(func() {
			ui.Spinner(c)
			ui.Text(c, "正在打开终端…").TextColor(t.TextMuted)
		})
	}
}

// startTerminal 建立 exec 终端会话（后台）。状态机防重入：
// 同步置 starting 后才起 goroutine，view 重建不会重复触发。
func (app *App) startTerminal() {
	p := &app.detailPage
	tm := &p.term
	if tm.state == termStarting || tm.state == termReady || app.win == nil {
		return
	}
	hostID, id := p.hostID, p.id
	if id == "" {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	tm.cancel = cancel
	tm.state = termStarting
	tm.err = ""

	go func() {
		// 首次使用会下载 libghostty-vt 到用户缓存（无 cgo）
		if err := terminal.Load(); err != nil {
			app.update(func() {
				tm.state = termFailed
				tm.err = "加载终端组件失败: " + err.Error()
			})
			return
		}
		conn, err := app.svc.ContainerExec(ctx, hostID, id)
		if err != nil {
			app.update(func() {
				tm.state = termFailed
				tm.err = err.Error()
			})
			return
		}
		term, err := terminal.New(terminal.Options{Conn: conn})
		if err != nil {
			conn.Close()
			app.update(func() {
				tm.state = termFailed
				tm.err = "初始化终端失败: " + err.Error()
			})
			return
		}
		// D9：连接建立后先发 ^U 清行，避免查询序列残留吞掉用户输入前缀
		term.Send([]byte("\x15"))

		// 会话结束监听：shell 退出或连接断开 → 置 exited（允许重开）
		go func() {
			<-term.Done()
			app.update(func() {
				if tm.term == term {
					tm.state = termExited
				}
			})
		}()

		app.update(func() {
			tm.term = term
			tm.conn = conn
			tm.state = termReady
		})
	}()
}

// closeTerminal 关闭并复位终端会话（切换容器/页面清理用，主线程调用）。
func (app *App) closeTerminal() {
	tm := &app.detailPage.term
	if tm.cancel != nil {
		tm.cancel()
		tm.cancel = nil
	}
	if tm.term != nil {
		tm.term.Close()
	}
	if tm.conn != nil {
		tm.conn.Close()
	}
	*tm = termViewState{}
}

// restartTerminal 关闭旧会话并重开。
func (app *App) restartTerminal() {
	app.closeTerminal()
	app.startTerminal()
}
