package appui

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"

	"rubick/internal/docker"
)

// makeLines 生成带文本的行（seq 未分配，由 appendLogLines 分配）
func makeLines(prefix string, n int) []logLine {
	lines := make([]logLine, n)
	for i := range lines {
		lines[i] = logLine{text: fmt.Sprintf("%s-%d", prefix, i)}
	}
	return lines
}

// TestAppendLogLinesSeq 验证 seq 主线程递增分配且裁剪后保持稳定。
func TestAppendLogLinesSeq(t *testing.T) {
	lg := &logViewState{}
	appendLogLines(lg, makeLines("a", 10))
	if lg.nextSeq != 10 {
		t.Fatalf("nextSeq = %d, want 10", lg.nextSeq)
	}
	if len(lg.filtered) != 10 {
		t.Fatalf("filtered = %d, want 10", len(lg.filtered))
	}
	firstSeq := lg.lines[0].seq
	appendLogLines(lg, makeLines("b", 5))
	if lg.lines[0].seq != firstSeq {
		t.Fatal("已有行的 seq 不应变化")
	}
	if lg.lines[10].seq != firstSeq+10 {
		t.Fatalf("新行 seq 应递增: %d", lg.lines[10].seq)
	}
}

// TestLogRingTrim 环形缓冲：超过上限裁剪最旧行，过滤索引重建。
func TestLogRingTrim(t *testing.T) {
	lg := &logViewState{}
	total := logCap + 500 // 触发一次裁剪
	batch := make([]logLine, total)
	for i := range batch {
		batch[i] = logLine{text: fmt.Sprintf("line-%d", i)}
	}
	// 分批追加（模拟真实流入）
	for i := 0; i < total; i += 1000 {
		end := i + 1000
		if end > total {
			end = total
		}
		appendLogLines(lg, batch[i:end])
	}
	if len(lg.lines) > logCap {
		t.Fatalf("lines = %d, 应不超过 %d", len(lg.lines), logCap)
	}
	// 最老的行应被裁掉：裁剪发生在越过上限的那一刻（batch 粒度），
	// 这里 20×1000 恰好到 20000，最后一扎 500 触发裁剪 → 丢弃前 2000 行
	wantFirst := "line-2000"
	if lg.lines[0].text != wantFirst {
		t.Fatalf("第一行 = %s, want %s", lg.lines[0].text, wantFirst)
	}
	// seq 仍严格递增且 Key 唯一（列表选中态稳定的前提）
	seen := map[int]bool{}
	for i, l := range lg.lines {
		if i > 0 && l.seq <= lg.lines[i-1].seq {
			t.Fatal("裁剪后 seq 应保持递增")
		}
		if seen[l.seq] {
			t.Fatal("seq 重复")
		}
		seen[l.seq] = true
	}
	if len(lg.filtered) != len(lg.lines) {
		t.Fatalf("无过滤时 filtered 应与 lines 等长: %d vs %d", len(lg.filtered), len(lg.lines))
	}
}

// TestLogFilter 过滤命中与重建。
func TestLogFilter(t *testing.T) {
	lg := &logViewState{}
	appendLogLines(lg, []logLine{
		{text: "INFO starting"},
		{text: "ERROR boom"},
		{text: "info ok"},
		{text: "WARN careful"},
	})
	lg.filter = "info"
	rebuildLogFilter(lg)
	if len(lg.filtered) != 2 {
		t.Fatalf("info 命中 = %d, want 2（大小写不敏感）", len(lg.filtered))
	}
	lg.filter = "ERROR"
	rebuildLogFilter(lg)
	if len(lg.filtered) != 1 || lg.lines[lg.filtered[0]].text != "ERROR boom" {
		t.Fatalf("ERROR 命中不符合预期: %v", lg.filtered)
	}
	// 过滤生效期间追加：只增量补充新命中行（不回扫旧数据；改过滤字时全量重建）
	lg.filter = "ERROR"
	lg.filtered = nil
	lg2 := lg
	appendLogLines(lg2, []logLine{{text: "another ERROR"}, {text: "plain"}})
	if len(lg2.filtered) != 1 {
		t.Fatalf("追加后新增命中 = %d, want 1（增量语义）", len(lg2.filtered))
	}
	// 清空过滤 → 全量
	lg2.filter = ""
	rebuildLogFilter(lg2)
	if len(lg2.filtered) != len(lg2.lines) {
		t.Fatal("清空过滤应命中全部")
	}
}

// TestAppendSeriesStats 统计序列有界。
func TestAppendSeriesStats(t *testing.T) {
	var s []float32
	for i := 0; i < statsMaxPoints+30; i++ {
		s = appendSeries(s, float32(i))
	}
	if len(s) != statsMaxPoints {
		t.Fatalf("len = %d, want %d", len(s), statsMaxPoints)
	}
	if s[len(s)-1] != float32(statsMaxPoints+29) {
		t.Fatalf("末尾采样不符: %v", s[len(s)-1])
	}
}

// TestLogTextColor 级别着色。
func TestLogTextColor(t *testing.T) {
	th := ui.LightTheme()
	cases := []struct {
		line logLine
		want ui.Color
	}{
		{logLine{text: "stderr line", stderr: true}, th.Danger},
		{logLine{text: "has ERROR inside"}, th.Danger},
		{logLine{text: "has FATAL inside"}, th.Danger},
		{logLine{text: "has WARN inside"}, th.Warning},
		{logLine{text: "plain stdout"}, th.Text},
	}
	for i, c := range cases {
		if got := logTextColor(th, &c.line); got != c.want {
			t.Fatalf("case %d: 颜色不符", i)
		}
	}
}

// TestContainerComposeGroups 容器按 compose 项目分组（对齐 web 逻辑）。
func TestContainerComposeGroups(t *testing.T) {
	containers := []docker.ContainerInfo{
		{Name: "web-1", State: "running", Labels: map[string]string{"com.docker.compose.project": "myapp"}},
		{Name: "standalone", State: "exited"},
		{Name: "db-1", State: "running", Labels: map[string]string{"com.docker.compose.project": "myapp"}},
		{Name: "api-1", State: "exited", Labels: map[string]string{"com.docker.compose.project": "api"}},
	}
	groups, standalone := containerComposeGroups(containers)

	if len(groups) != 2 {
		t.Fatalf("分组数 = %d, want 2", len(groups))
	}
	// 按项目名排序：api 在前
	if groups[0].name != "api" || len(groups[0].containers) != 1 {
		t.Fatalf("第一组应为 api(1): %+v", groups[0])
	}
	if groups[1].name != "myapp" || len(groups[1].containers) != 2 {
		t.Fatalf("第二组应为 myapp(2): %+v", groups[1])
	}
	if composeSubState(groups[1].containers) != "running" {
		t.Fatal("myapp 组有运行容器，状态应为 running")
	}
	if len(standalone) != 1 || standalone[0].Name != "standalone" {
		t.Fatalf("独立容器不符: %+v", standalone)
	}
	if composeSubState(standalone) != "exited" {
		t.Fatal("独立容器无运行实例，状态应为 exited")
	}
}
