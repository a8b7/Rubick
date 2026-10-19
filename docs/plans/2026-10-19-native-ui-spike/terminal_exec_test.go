package spike

// N0-2 真实对接测试：MyGo terminal（libghostty-vt）↔ docker exec PTY。
//
// 验证点（对应方案 §4 N0-2 通过标准）：
//  1. 交互可用：向 shell 发送 echo，屏幕文本出现命令输出（双向流不断）
//  2. resize 生效：view 变大后容器内 stty size 与 term.Size() 一致
//  3. 断开不崩：Close 后 exec 终止、Done 关闭、无 panic
//
// 依赖本机 Docker（OrbStack）与运行中的含 sh 容器；不可用时 Skip。

import (
	"context"
	"fmt"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"

	containerTypes "github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"

	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"
)

// containerListOptions 只列运行中的容器（exec 需要 running 状态）
var containerListOptions = containerTypes.ListOptions{All: false}

// waitFor 轮询直到 cond 成立或超时（渲染帧由 Tester 驱动）。
// screen 用于超时时报出终端屏幕内容，便于诊断。
func waitFor(t *testing.T, tt *ui.Tester, what string, cond func() bool, screen func() string) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("超时等待: %s\n屏幕内容:\n%s", what, screen())
		}
		time.Sleep(10 * time.Millisecond)
		tt.Frame()
	}
}

func TestTerminalDockerExec(t *testing.T) {
	if testing.Short() {
		t.Skip("需要真实 Docker（下载 libghostty-vt 并连接容器）")
	}
	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
		t.Skip("仅验证 macOS/Linux")
	}

	ctx := context.Background()
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		t.Skipf("Docker 客户端不可用: %v", err)
	}
	containerID, image := pickShellContainer(t, ctx, cli)
	t.Logf("使用容器 %s (%s)", containerID, image)

	// 先加载 libghostty-vt（用户缓存命中则直接用，无 cgo）
	if err := terminal.Load(); err != nil {
		t.Fatalf("加载 libghostty-vt 失败: %v", err)
	}

	ec, _, err := NewExecConn(ctx, cli, containerID, []string{"/bin/sh"}, []string{"PS1=$ ", "ENV="})
	if err != nil {
		t.Skipf("容器 exec 不可用（可能无 /bin/sh）: %v", err)
	}
	defer ec.Close()

	term, err := terminal.New(terminal.Options{Conn: ec})
	if err != nil {
		t.Fatalf("创建终端失败: %v", err)
	}
	defer term.Close()

	tt := ui.NewTester(func(c *ui.Context) {
		terminal.View(c, term).Fill().AutoFocus()
	}, 480, 240)
	screen := func() string { return term.Text() }

	// 1) 提示符出现：容器输出 → Conn 读流 → vt 渲染 通路正常
	waitFor(t, tt, "shell 提示符", func() bool { return strings.Contains(term.Text(), "$") }, screen)

	// terminal 插件启动时会向 Conn 写入终端查询序列（kitty keyboard/DA 等），
	// busybox sh 不响应它们，残留会污染行缓冲甚至吞掉后续输入
	// （实测 "echo rubic" 被 ESC 序列解析吞掉）。先发 ^U（VKILL）清行。
	term.Send([]byte("\x15"))
	waitFor(t, tt, "清行后回显 ^U", func() bool { return len(term.Text()) > 0 }, screen)
	time.Sleep(100 * time.Millisecond)
	tt.Frame()

	// 2) 交互：键盘输入 → 容器执行 → 输出渲染。
	//    用算术表达式使输出（rubick_42）区别于输入回显
	term.Send([]byte("echo rubick_$((20+22))\r"))
	waitFor(t, tt, "命令输出 rubick_42", func() bool { return strings.Contains(term.Text(), "rubick_42") }, screen)

	// 3) resize 传播：放大 view → terminal resize → Conn.Resize → 容器内 stty
	tt.SetSize(960, 600)
	waitFor(t, tt, "terminal 尺寸变化", func() bool {
		cols, rows := term.Size()
		return cols > 80 || rows > 24
	}, screen)
	// resize 传播到容器侧是异步的（view→terminal→Conn→docker→pty），
	// 给稳定期，避免 stty 在 resize 生效前执行读到的旧行列
	time.Sleep(500 * time.Millisecond)
	tt.Frame()
	term.Send([]byte("stty size\r"))
	wantCols, wantRows := term.Size()
	t.Logf("期望尺寸: %d 行 x %d 列", wantRows, wantCols)
	sttyRe := regexp.MustCompile(`(?m)^(\d+) (\d+)\s*$`)
	waitFor(t, tt, "stty size 与终端尺寸一致", func() bool {
		m := sttyRe.FindStringSubmatch(term.Text())
		if m == nil {
			return false
		}
		var gotRows, gotCols int
		fmt.Sscanf(m[0], "%d %d", &gotRows, &gotCols)
		return gotRows == wantRows && gotCols == wantCols
	}, screen)

	// 4) 断开不崩：Close 后 exec 流关闭，终端收到 EOF 结束
	if err := ec.Close(); err != nil {
		t.Errorf("关闭 exec 连接失败: %v", err)
	}
	select {
	case <-term.Done():
		// 正常：连接断开后终端结束
	case <-time.After(5 * time.Second):
		t.Errorf("断开连接后终端未在 5s 内结束")
	}
}

// pickShellContainer 选一个运行中且大概率带 /bin/sh 的容器
func pickShellContainer(t *testing.T, ctx context.Context, cli *client.Client) (string, string) {
	t.Helper()
	summaries, err := cli.ContainerList(ctx, containerListOptions)
	if err != nil {
		t.Skipf("Docker 不可用: %v", err)
	}
	for _, s := range summaries {
		for _, hint := range []string{"alpine", "busybox", "debian", "ubuntu", "postgres"} {
			if strings.Contains(s.Image, hint) {
				return s.ID, s.Image
			}
		}
	}
	if len(summaries) > 0 {
		return summaries[0].ID, summaries[0].Image
	}
	t.Skip("没有运行中的容器")
	return "", ""
}
