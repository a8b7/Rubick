package appui

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	containerTypes "github.com/docker/docker/api/types/container"
	"github.com/docker/docker/pkg/stdcopy"
	"github.com/egoist/mygo/ui"

	"rubick/internal/ui/icons"
)

// 容器日志 tab（迁移计划 N2-3 / N0-3）：
//   - 流式增量：后台 goroutine 读 docker logs 流，攒批经 Window.Update 提交
//   - 虚拟列表：ui.List 只构建可见行，FollowEnd 跟随尾部（滚开即停，滚回即续）
//   - 环形缓冲：超过容量裁剪最旧行，内存有上界（N0-3 验收点）
//   - 关键字过滤：命中索引重建，追加时增量补充
//   - stderr 着色：stdcopy 分流保留来源（stdout/stderr），叠加关键字级别色

const (
	// logTailAttach 首次打开回填的历史行数
	logTailAttach = "500"
	// logCap 日志缓冲上限（行）；超过后裁剪 logTrim 行
	logCap = 20000
	// logTrim 每次裁剪的行数
	logTrim = 2000
	// logFlushInterval 攒批刷新间隔（避免高频日志每行一帧）
	logFlushInterval = 120 * time.Millisecond
	// logFlushAt 攒批行数上限（达到即刷，不等间隔）
	logFlushAt = 400
	// logScanBuf 单行最大长度
	logScanBuf = 1024 * 1024
)

// logFontFamily 日志等宽字体
const logFontFamily = "Menlo"

// logLine 单行日志；seq 为主线程分配的递增序号，作为列表 Key
// 保证环形裁剪后列表位置与选中态稳定
type logLine struct {
	seq    int
	text   string
	stderr bool
}

// logViewState 日志 tab 状态（仅主线程读写；流 goroutine 只经 app.update 触碰）
type logViewState struct {
	on        bool // 已开启（或开启过）流
	streaming bool
	err       string
	cancel    context.CancelFunc

	lines    []logLine // 全部行（环形裁剪）
	filtered []int     // 命中过滤的行在 lines 中的下标
	filter   string    // 过滤关键字（TextInput 绑定）
	nextSeq  int       // 下一个行序号（主线程分配）

	list ui.ListState
}

// matchLog 行是否命中过滤关键字（空关键字全命中，大小写不敏感）
func matchLog(l *logLine, filter string) bool {
	if filter == "" {
		return true
	}
	return strings.Contains(strings.ToLower(l.text), strings.ToLower(filter))
}

// rebuildLogFilter 全量重建命中索引（过滤字变化 / 环形裁剪后调用）
func rebuildLogFilter(lg *logViewState) {
	lg.filtered = lg.filtered[:0]
	for i := range lg.lines {
		if matchLog(&lg.lines[i], lg.filter) {
			lg.filtered = append(lg.filtered, i)
		}
	}
}

// appendLogLines 追加一批行（主线程调用）：分配 seq、环形裁剪、过滤索引维护
func appendLogLines(lg *logViewState, batch []logLine) {
	for i := range batch {
		batch[i].seq = lg.nextSeq
		lg.nextSeq++
	}
	lg.lines = append(lg.lines, batch...)
	if len(lg.lines) > logCap {
		lg.lines = append([]logLine(nil), lg.lines[logTrim:]...)
		rebuildLogFilter(lg)
		return
	}
	base := len(lg.lines) - len(batch)
	for i := range batch {
		if matchLog(&batch[i], lg.filter) {
			lg.filtered = append(lg.filtered, base+i)
		}
	}
}

// containerLogsView 日志 tab
func (app *App) containerLogsView(c *ui.Context) {
	p := &app.detailPage
	lg := &p.log
	if !lg.on {
		app.startLogStream()
	}
	t := c.Theme()

	// 工具条：过滤 / 停止·继续 / 清空 / 行数
	ui.Row(c).Gap(8).AlignItems(ui.Center).Padding(0, 20, 8, 20).Children(func() {
		ui.Icon(c, icons.Search).TextColor(t.TextMuted)
		if ui.TextInput(c, &lg.filter).Placeholder("过滤关键字").Grow(1).Changed() {
			rebuildLogFilter(lg)
		}
		if lg.streaming {
			ui.Button(c, "").Tooltip("停止").OnClick(app.stopLogStream).Children(func() {
				ui.Icon(c, icons.Square)
			})
		} else {
			ui.PrimaryButton(c, "").Tooltip("继续").OnClick(app.startLogStream).Children(func() {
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
		errorBanner(c, lg.err, "", app.startLogStream)
	}

	// 日志虚拟列表（FollowEnd：新行到达时跟随尾部，用户上滚即停）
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

// logTextColor 行着色：stderr 红；含 ERROR/FATAL/PANIC 红、WARN 黄
func logTextColor(t *ui.Theme, l *logLine) ui.Color {
	if l.stderr {
		return t.Danger
	}
	u := strings.ToUpper(l.text)
	switch {
	case strings.Contains(u, "ERROR"), strings.Contains(u, "FATAL"), strings.Contains(u, "PANIC"):
		return t.Danger
	case strings.Contains(u, "WARN"):
		return t.Warning
	default:
		return t.Text
	}
}

// startLogStream 开始（或继续）日志流。
func (app *App) startLogStream() {
	p := &app.detailPage
	lg := &p.log
	if lg.streaming || app.win == nil {
		return
	}
	hostID, id := p.hostID, p.id
	if id == "" {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	lg.cancel = cancel
	lg.on = true
	lg.streaming = true
	lg.err = ""

	go func() {
		r, err := app.svc.ContainerLogs(ctx, hostID, id, containerTypes.LogsOptions{
			ShowStdout: true,
			ShowStderr: true,
			Follow:     true,
			Tail:       logTailAttach,
			Timestamps: false,
		})
		if err != nil {
			app.update(func() {
				lg.streaming = false
				if ctx.Err() == nil {
					lg.err = err.Error()
				}
			})
			return
		}
		defer r.Close()
		app.pumpLogStream(ctx, r, lg)
	}()
}

// stopLogStream 停止日志流（ctx 取消会解除读阻塞并收尾）。
func (app *App) stopLogStream() {
	lg := &app.detailPage.log
	if lg.cancel != nil {
		lg.cancel()
		lg.cancel = nil
	}
	lg.streaming = false
}

// pumpLogStream 把多路复用的 docker 流按 stdout/stderr 分流，两路各一个
// 扫描 goroutine，行汇入同一 channel，由收集 goroutine 攒批提交主线程。
// ctx 取消时全部收尾退出。
func (app *App) pumpLogStream(ctx context.Context, r io.Reader, lg *logViewState) {
	stdoutR, stdoutW := io.Pipe()
	stderrR, stderrW := io.Pipe()

	// 分流：stdcopy.StdCopy 把 stdout/stderr 帧分别写入两个 writer，
	// 并剥离 8 字节帧头（Tty 容器无帧头时按 stdout 处理，行为与 docker CLI 一致）
	go func() {
		_, _ = stdcopy.StdCopy(stdoutW, stderrW, r)
		stdoutW.Close()
		stderrW.Close()
	}()

	lines := make(chan logLine, 1024)
	var wg sync.WaitGroup
	pump := func(rd io.Reader, stderr bool) {
		defer wg.Done()
		sc := bufio.NewScanner(rd)
		sc.Buffer(make([]byte, 0, 64*1024), logScanBuf)
		for sc.Scan() {
			select {
			case lines <- logLine{text: sc.Text(), stderr: stderr}:
			case <-ctx.Done():
				return
			}
		}
	}
	wg.Add(2)
	go pump(stdoutR, false)
	go pump(stderrR, true)
	go func() {
		wg.Wait()
		close(lines)
	}()

	app.collectLogLines(ctx, lines, lg, func() {
		app.update(func() { lg.streaming = false })
	})
}

// collectLogLines 收集 goroutine：攒批（logFlushAt 行 / logFlushInterval），
// 经 update 提交主线程。onEnd 在通道关闭时调用（标记流结束）。
func (app *App) collectLogLines(ctx context.Context, lines <-chan logLine, lg *logViewState, onEnd func()) {
	var batch []logLine
	flush := func() {
		if len(batch) == 0 {
			return
		}
		b := batch
		batch = nil
		app.update(func() { appendLogLines(lg, b) })
	}
	ticker := time.NewTicker(logFlushInterval)
	defer ticker.Stop()
	for {
		select {
		case l, ok := <-lines:
			if !ok {
				flush()
				if onEnd != nil {
					onEnd()
				}
				return
			}
			batch = append(batch, l)
			if len(batch) >= logFlushAt {
				flush()
			}
		case <-ticker.C:
			flush()
		case <-ctx.Done():
			flush()
			return
		}
	}
}

// pumpTextLogStream 纯文本日志流（无多路复用帧头，如 compose logs）：
// 单扫描 goroutine + 共享收集器。ctx 取消时收尾退出。
func (app *App) pumpTextLogStream(ctx context.Context, r io.Reader, lg *logViewState) {
	lines := make(chan logLine, 1024)
	go func() {
		defer close(lines)
		sc := bufio.NewScanner(r)
		sc.Buffer(make([]byte, 0, 64*1024), logScanBuf)
		for sc.Scan() {
			select {
			case lines <- logLine{text: sc.Text()}:
			case <-ctx.Done():
				return
			}
		}
	}()
	app.collectLogLines(ctx, lines, lg, func() {
		app.update(func() { lg.streaming = false })
	})
}
