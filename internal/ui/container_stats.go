package appui

import (
	"context"
	"fmt"

	"github.com/docker/go-units"
	"github.com/egoist/mygo/ui"

	"rubick/internal/docker"
)

// 容器统计 tab（迁移计划 N2-3）：
//   - 订阅 docker stats 流（约 1s 一条），主线程维护采样序列（有上界）
//   - CPU / 内存两条自绘折线（ui Draw + Path），顶部瞬时值卡片

// statsMaxPoints 折线保留的采样数
const statsMaxPoints = 120

// statsViewState 统计 tab 状态
type statsViewState struct {
	on     bool
	err    string
	cancel context.CancelFunc

	latest *docker.ContainerStats
	cpu    []float32 // CPU 使用率序列（%）
	mem    []float32 // 内存占用率序列（%）
}

// containerStatsView 统计 tab
func (app *App) containerStatsView(c *ui.Context) {
	p := &app.detailPage
	st := &p.stats
	if !st.on {
		app.startStats()
	}
	t := c.Theme()

	if st.err != "" {
		errorBanner(c, st.err, app.dockerHint(), app.restartStats)
	}

	// 首个采样到达前的加载态（latest 为 nil 时不能解引用）
	if st.latest == nil {
		if st.err == "" {
			ui.Row(c).Grow(1).Center().Gap(8).Children(func() {
				ui.Spinner(c)
				ui.Text(c, "等待统计数据…").TextColor(t.TextMuted)
			})
		}
		return
	}

	// 瞬时值卡片
	ui.Row(c).Gap(10).Padding(4, 20, 12, 20).Children(func() {
		app.statCard(c, "CPU", fmt.Sprintf("%.2f%%", st.latest.CPUPercent), t.Accent)
		if st.latest.MemoryLimit > 0 {
			app.statCard(c, "内存", fmt.Sprintf("%s / %s（%.1f%%）",
				units.HumanSize(float64(st.latest.MemoryUsage)),
				units.HumanSize(float64(st.latest.MemoryLimit)),
				st.latest.MemoryPercent), t.Success)
		} else {
			app.statCard(c, "内存", units.HumanSize(float64(st.latest.MemoryUsage)), t.Success)
		}
		app.statCard(c, "网络", fmt.Sprintf("↓ %s ↑ %s",
			units.HumanSize(float64(st.latest.NetworkRx)),
			units.HumanSize(float64(st.latest.NetworkTx))), t.Warning)
		app.statCard(c, "磁盘 IO", fmt.Sprintf("读 %s 写 %s",
			units.HumanSize(float64(st.latest.BlockRead)),
			units.HumanSize(float64(st.latest.BlockWrite))), t.TextMuted)
		app.statCard(c, "进程数", fmt.Sprintf("%d", st.latest.Pids), t.TextMuted)
	})

	// 折线图
	ui.Row(c).Gap(16).Grow(1).Padding(0, 20, 16, 20).Children(func() {
		app.sparkline(c, "CPU 使用率（%）", st.cpu, 100, t.Accent)
		app.sparkline(c, "内存占用率（%）", st.mem, 100, t.Success)
	})
}

// statCard 瞬时值卡片
func (app *App) statCard(c *ui.Context, label, value string, color ui.Color) {
	t := c.Theme()
	ui.Column(c).Grow(1).Gap(2).Padding(10, 12).Radius(8).
		Background(t.Surface).Children(func() {
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			statusDot(c, color)
			ui.Text(c, label).FontSize(12).TextColor(t.TextMuted)
		})
		ui.Text(c, value).FontSize(13).SingleLine()
	})
}

// sparkline 自绘折线：series 归一化到 [0, max]（max 为下限，超出自动扩展）
func (app *App) sparkline(c *ui.Context, title string, series []float32, max float32, color ui.Color) {
	t := c.Theme()
	ui.Column(c).Grow(1).Gap(4).Children(func() {
		ui.Text(c, title).FontSize(12).TextColor(t.TextMuted)
		ui.Box(c).Grow(1).Height(140).Radius(8).Background(t.Surface).Clip().
			Draw(func(p *ui.Painter, r ui.Rect) {
				n := len(series)
				if n < 2 {
					return
				}
				// 上限取 series 峰值与 max 的较大者，留 10% 头部空间
				peak := max
				for _, v := range series {
					if v > peak {
						peak = v
					}
				}
				peak *= 1.1
				var path ui.Path
				for i, v := range series {
					x := r.X + r.W*float32(i)/float32(n-1)
					y := r.Y + r.H - r.H*(v/peak)
					if i == 0 {
						path.MoveTo(x, y)
					} else {
						path.LineTo(x, y)
					}
				}
				p.StrokePath(&path, 2, color)
			})
		latest := "—"
		if n := len(series); n > 0 {
			latest = fmt.Sprintf("当前 %.1f", series[n-1])
		}
		ui.Text(c, latest).FontSize(11).TextColor(t.TextMuted)
	})
}

// startStats 开始订阅统计流。
func (app *App) startStats() {
	p := &app.detailPage
	st := &p.stats
	if st.cancel != nil || app.win == nil {
		return
	}
	hostID, id := p.hostID, p.id
	if id == "" {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	st.cancel = cancel
	st.on = true
	st.err = ""

	go func() {
		statsCh, errCh, err := app.svc.ContainerStatsStream(ctx, hostID, id)
		if err != nil {
			app.update(func() { st.err = err.Error() })
			return
		}
		for {
			select {
			case s, ok := <-statsCh:
				if !ok {
					return
				}
				app.update(func() {
					st.latest = s
					st.cpu = appendSeries(st.cpu, float32(s.CPUPercent))
					st.mem = appendSeries(st.mem, float32(s.MemoryPercent))
				})
			case e := <-errCh:
				if e != nil && ctx.Err() == nil {
					app.update(func() { st.err = e.Error() })
				}
				return
			case <-ctx.Done():
				return
			}
		}
	}()
}

// stopStats 停止统计订阅。
func (app *App) stopStats() {
	st := &app.detailPage.stats
	if st.cancel != nil {
		st.cancel()
		st.cancel = nil
	}
}

// restartStats 重置错误后重新订阅。
func (app *App) restartStats() {
	app.stopStats()
	st := &app.detailPage.stats
	st.err = ""
	st.on = false
	app.startStats()
}

// appendSeries 追加采样并保持序列长度有界
func appendSeries(s []float32, v float32) []float32 {
	s = append(s, v)
	if len(s) > statsMaxPoints {
		s = s[len(s)-statsMaxPoints:]
	}
	return s
}
