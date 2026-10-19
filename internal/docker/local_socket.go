package docker

import (
	"context"
	"os"
	"path/filepath"
	"runtime"

	"github.com/docker/docker/client"
)

// defaultUnixSocket 常规默认 socket 路径（Linux 常规路径 / OrbStack 软链入口）
const defaultUnixSocket = "/var/run/docker.sock"

// localSocketCandidates 返回按优先级排序的本地 Docker socket 候选路径。
// 顺序：Docker Desktop 新版路径 → 常规/OrbStack 软链路径。
// 非 macOS 平台上首个候选一般不存在，探测会自然回落到默认路径，行为不变。
func localSocketCandidates() []string {
	candidates := make([]string, 0, 2)
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		candidates = append(candidates, filepath.Join(home, ".docker", "run", "docker.sock"))
	}
	return append(candidates, defaultUnixSocket)
}

// isUsableSocket 判断路径是否存在且为 unix socket 文件
func isUsableSocket(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && fi.Mode()&os.ModeSocket != 0
}

// ResolveLocalSocket 解析本地 Docker socket 地址。
// 返回 (地址, 是否来自环境变量)：
//   - $DOCKER_HOST 已设置：返回其值，explicit 为 true（沿用原有 FromEnv 行为）；
//   - 否则按候选路径有序探测，返回第一个存在的 socket（unix:// 前缀）；
//   - 都未命中：返回空串，调用方回落到 docker client 默认行为。
func ResolveLocalSocket() (string, bool) {
	if host := os.Getenv("DOCKER_HOST"); host != "" {
		return host, true
	}
	if runtime.GOOS == "windows" {
		// Windows 走 named pipe，不在 unix socket 探测范围内
		return "", false
	}
	for _, sock := range localSocketCandidates() {
		if isUsableSocket(sock) {
			return "unix://" + sock, false
		}
	}
	return "", false
}

// dialLocalClient 按有序探测建立「可用」的本地 Docker client。
//
// 探测顺序：$DOCKER_HOST（显式指定时保持原有 FromEnv 行为，含 TLS 配置）→
// 存在性探测命中的候选 socket → 默认路径兜底。候选逐个做 Ping 验证，
// 第一个可连的胜出——存在但已失联的残留 socket（如 Docker Desktop 未运行时
// 遗留的 ~/.docker/run/docker.sock）会被跳过，回落到 /var/run/docker.sock
// （OrbStack 等通过软链可达）。全部不可用时返回最后一个地址及错误。
// 超时由 ctx 控制。探测为纯临时连接，不读写 ClientManager 状态。
func dialLocalClient(ctx context.Context) (*client.Client, string, error) {
	// 显式 DOCKER_HOST：不参与候选探测，行为与原 FromEnv 完全一致；
	// 但仍需 Ping 验证可达性（否则 docker-status 会误报可用）
	if host := os.Getenv("DOCKER_HOST"); host != "" {
		cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
		if err != nil {
			return nil, host, err
		}
		if _, err := cli.Ping(ctx); err != nil {
			cli.Close()
			return nil, host, err
		}
		return cli, host, nil
	}
	// Windows 默认走 named pipe，由 FromEnv 默认值处理，不做 unix 探测
	if runtime.GOOS == "windows" {
		cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
		if err != nil {
			return nil, "", err
		}
		if _, err := cli.Ping(ctx); err != nil {
			cli.Close()
			return nil, "", err
		}
		return cli, "", nil
	}

	// 候选地址去重：存在性探测命中的优先，默认路径兜底
	seen := make(map[string]bool)
	var addrs []string
	if addr, _ := ResolveLocalSocket(); addr != "" {
		seen[addr] = true
		addrs = append(addrs, addr)
	}
	if fallback := "unix://" + defaultUnixSocket; !seen[fallback] {
		addrs = append(addrs, fallback)
	}

	lastAddr := addrs[0]
	var lastErr error
	for _, addr := range addrs {
		cli, err := client.NewClientWithOpts(client.WithHost(addr), client.WithAPIVersionNegotiation())
		if err != nil {
			lastAddr, lastErr = addr, err
			continue
		}
		_, err = cli.Ping(ctx)
		if err == nil {
			// Ping 通过（API 版本懒协商），直接复用该 client
			return cli, addr, nil
		}
		lastAddr, lastErr = addr, err
		cli.Close()
	}
	return nil, lastAddr, lastErr
}

// ProbeLocalDaemon 一次性探测本地 Docker daemon 可用性。
//
// 独立创建临时 client 并在返回前关闭，不触碰 ClientManager 的连接缓存，
// 因此探测失败不会污染管理器状态（供 /docker-status 兜底端点调用）。
// 超时由 ctx 控制（调用方建议 ≤2s）。返回实际使用的 socket 地址；
// 不可用时 error 非 nil，地址为最后一个尝试的候选（可用于前端排查展示）。
func ProbeLocalDaemon(ctx context.Context) (string, error) {
	cli, addr, err := dialLocalClient(ctx)
	if err != nil {
		return addr, err
	}
	defer cli.Close()
	return addr, nil
}
