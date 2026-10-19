package docker

import (
	"net"
	"os"
	"path/filepath"
	"testing"
)

// createUnixSocket 在指定路径创建真实的 unix socket 文件（测试用）
func createUnixSocket(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("创建目录失败: %v", err)
	}
	ln, err := net.Listen("unix", path)
	if err != nil {
		t.Fatalf("创建 unix socket 失败: %v", err)
	}
	t.Cleanup(func() { _ = ln.Close() })
}

// TestResolveLocalSocketFromEnv 设置 DOCKER_HOST 时应显式采用环境变量值
func TestResolveLocalSocketFromEnv(t *testing.T) {
	t.Setenv("DOCKER_HOST", "unix:///tmp/custom-docker.sock")
	// HOME 指向空目录，排除候选路径干扰
	t.Setenv("HOME", t.TempDir())

	addr, explicit := ResolveLocalSocket()
	if !explicit {
		t.Fatalf("期望 explicit=true, 实际 false")
	}
	if addr != "unix:///tmp/custom-docker.sock" {
		t.Fatalf("期望地址 unix:///tmp/custom-docker.sock, 实际 %s", addr)
	}
}

// TestResolveLocalSocketDockerDesktopPath 无 DOCKER_HOST 时应探测到
// Docker Desktop 新版路径 ~/.docker/run/docker.sock
func TestResolveLocalSocketDockerDesktopPath(t *testing.T) {
	t.Setenv("DOCKER_HOST", "")
	home := t.TempDir()
	t.Setenv("HOME", home)

	// 本机若已存在常规路径 socket，无法区分命中来源，跳过
	if isUsableSocket(defaultUnixSocket) {
		t.Skip("本机存在 /var/run/docker.sock，跳过候选路径测试")
	}

	createUnixSocket(t, filepath.Join(home, ".docker", "run", "docker.sock"))

	addr, explicit := ResolveLocalSocket()
	if explicit {
		t.Fatalf("期望 explicit=false, 实际 true")
	}
	want := "unix://" + filepath.Join(home, ".docker", "run", "docker.sock")
	if addr != want {
		t.Fatalf("期望地址 %s, 实际 %s", want, addr)
	}
}

// TestResolveLocalSocketDefaultPath 仅存在常规路径时应回落到 /var/run/docker.sock
func TestResolveLocalSocketDefaultPath(t *testing.T) {
	t.Setenv("DOCKER_HOST", "")
	t.Setenv("HOME", t.TempDir())

	if isUsableSocket(defaultUnixSocket) {
		t.Skip("本机存在 /var/run/docker.sock，跳过默认路径测试")
	}

	addr, explicit := ResolveLocalSocket()
	if explicit || addr != "" {
		t.Fatalf("期望返回空地址, 实际 addr=%s explicit=%v", addr, explicit)
	}
}

// TestLocalSocketCandidatesOrder 候选路径顺序：Docker Desktop 新版路径优先于常规路径
func TestLocalSocketCandidatesOrder(t *testing.T) {
	candidates := localSocketCandidates()
	if len(candidates) < 2 {
		t.Fatalf("期望至少 2 个候选路径, 实际 %d", len(candidates))
	}
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("无法获取用户目录，跳过顺序测试")
	}
	wantFirst := filepath.Join(home, ".docker", "run", "docker.sock")
	if candidates[0] != wantFirst {
		t.Fatalf("期望首个候选为 %s, 实际 %s", wantFirst, candidates[0])
	}
	if candidates[len(candidates)-1] != defaultUnixSocket {
		t.Fatalf("期望末位候选为 %s, 实际 %s", defaultUnixSocket, candidates[len(candidates)-1])
	}
}

// TestIsUsableSocket 非 socket 文件不应被判定可用
func TestIsUsableSocket(t *testing.T) {
	dir := t.TempDir()
	regular := filepath.Join(dir, "not-a-socket")
	if err := os.WriteFile(regular, []byte("x"), 0o644); err != nil {
		t.Fatalf("创建普通文件失败: %v", err)
	}
	if isUsableSocket(regular) {
		t.Fatalf("普通文件不应被判定为可用 socket")
	}
	if isUsableSocket(filepath.Join(dir, "not-exist.sock")) {
		t.Fatalf("不存在的路径不应被判定为可用 socket")
	}
}
