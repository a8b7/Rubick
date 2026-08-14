package docker

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/docker/docker/api/types"
	containerTypes "github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
	"github.com/docker/docker/pkg/stdcopy"
	"github.com/docker/go-connections/nat"
)

// ContainerService 容器服务
type ContainerService struct {
	client *client.Client
}

// NewContainerService 创建容器服务
func NewContainerService(cli *client.Client) *ContainerService {
	return &ContainerService{client: cli}
}

// ContainerInfo 容器信息
type ContainerInfo struct {
	ID         string            `json:"id"`
	Name       string            `json:"name"`
	Image      string            `json:"image"`
	ImageID    string            `json:"image_id"`
	State      string            `json:"state"`
	Status     string            `json:"status"`
	Created    int64             `json:"created"`
	Ports      []PortBinding     `json:"ports"`
	Labels     map[string]string `json:"labels"`
	Command    string            `json:"command"`
	HostConfig HostConfig        `json:"host_config"`
	Mounts     []MountInfo       `json:"mounts"`
	Networks   []NetworkInfo     `json:"networks"`

	// 扩展字段（详情/编辑用）
	Env           []string          `json:"env"`
	RestartPolicy RestartPolicyInfo `json:"restart_policy"`
	Memory        int64             `json:"memory"`
	NanoCPUs      int64             `json:"nano_cpus"`
	PortBindings  map[string]string `json:"port_bindings"` // "80/tcp": "8080"（每个容器端口取第一个绑定）
}

// RestartPolicyInfo 重启策略信息
type RestartPolicyInfo struct {
	Name              string `json:"name"`
	MaximumRetryCount int    `json:"maximum_retry_count"`
}

// MountInfo 挂载信息
type MountInfo struct {
	Type        string `json:"type"`
	Source      string `json:"source"`
	Destination string `json:"destination"`
	Mode        string `json:"mode"`
	RW          bool   `json:"rw"`
}

// NetworkInfo 网络信息
type NetworkInfo struct {
	Name        string `json:"name"`
	NetworkID   string `json:"network_id"`
	IPAddress   string `json:"ip_address"`
	MacAddress  string `json:"mac_address"`
	Gateway     string `json:"gateway"`
}

// PortBinding 端口绑定
type PortBinding struct {
	IP          string `json:"ip"`
	PrivatePort int    `json:"private_port"`
	PublicPort  int    `json:"public_port"`
	Type        string `json:"type"`
}

// HostConfig 主机配置
type HostConfig struct {
	NetworkMode string `json:"network_mode"`
}

// CreateContainerOptions 创建容器选项
type CreateContainerOptions struct {
	Name       string            `json:"name"`
	Image      string            `json:"image"`
	Cmd        []string          `json:"cmd"`
	Env        []string          `json:"env"`
	WorkingDir string            `json:"working_dir"`
	Ports      map[string]string `json:"ports"` // "80/tcp": "8080"
	Volumes    []string          `json:"volumes"`
	Network    string            `json:"network"`
	Labels     map[string]string `json:"labels"`
	Restart    string            `json:"restart"`
}

// ContainerStats 容器资源统计（CPU/内存为瞬时值，网络/块IO为容器启动以来的累计值，
// 调用方按时间差计算速率）
type ContainerStats struct {
	CPUPercent    float64 `json:"cpu_percent"`
	MemoryUsage   uint64  `json:"memory_usage"`
	MemoryLimit   uint64  `json:"memory_limit"`
	MemoryPercent float64 `json:"memory_percent"`
	NetworkRx     uint64  `json:"network_rx"`
	NetworkTx     uint64  `json:"network_tx"`
	BlockRead     uint64  `json:"block_read"`
	BlockWrite    uint64  `json:"block_write"`
	Pids          uint64  `json:"pids"`
	OnlineCPUs    uint32  `json:"online_cpus"`
}

// List 列出容器
func (s *ContainerService) List(ctx context.Context, all bool) ([]ContainerInfo, error) {
	containers, err := s.client.ContainerList(ctx, containerTypes.ListOptions{
		All: all,
	})
	if err != nil {
		return nil, fmt.Errorf("获取容器列表失败: %w", err)
	}

	result := make([]ContainerInfo, 0, len(containers))
	for _, c := range containers {
		info := ContainerInfo{
			ID:      c.ID,
			Name:    getContainerName(c.Names),
			Image:   c.Image,
			ImageID: c.ImageID,
			State:   c.State,
			Status:  c.Status,
			Created: c.Created,
			Labels:  c.Labels,
			Command: c.Command,
			HostConfig: HostConfig{
				NetworkMode: c.HostConfig.NetworkMode,
			},
		}

		// 转换端口信息
		for _, port := range c.Ports {
			info.Ports = append(info.Ports, PortBinding{
				IP:          port.IP,
				PrivatePort: int(port.PrivatePort),
				PublicPort:  int(port.PublicPort),
				Type:        port.Type,
			})
		}

		result = append(result, info)
	}

	return result, nil
}

// Get 获取容器详情
func (s *ContainerService) Get(ctx context.Context, containerID string) (*ContainerInfo, error) {
	c, err := s.client.ContainerInspect(ctx, containerID)
	if err != nil {
		return nil, fmt.Errorf("获取容器详情失败: %w", err)
	}

	info := &ContainerInfo{
		ID:      c.ID,
		Name:    c.Name,
		Image:   c.Config.Image,
		ImageID: c.Image,
		State:   c.State.Status,
		Status:  buildStatusString(c.State),
		Created: mustParseInt64(c.Created),
		Labels:  c.Config.Labels,
		Command: strings.Join(c.Config.Cmd, " "),
		HostConfig: HostConfig{
			NetworkMode: string(c.HostConfig.NetworkMode),
		},
	}

	// 转换端口信息
	for port, bindings := range c.NetworkSettings.Ports {
		if bindings == nil {
			info.Ports = append(info.Ports, PortBinding{
				PrivatePort: int(port.Int()),
				Type:        port.Proto(),
			})
			continue
		}
		for _, binding := range bindings {
			info.Ports = append(info.Ports, PortBinding{
				IP:          binding.HostIP,
				PrivatePort: int(port.Int()),
				PublicPort:  mustParseInt(binding.HostPort),
				Type:        port.Proto(),
			})
		}
	}

	// 转换挂载信息
	for _, mount := range c.Mounts {
		info.Mounts = append(info.Mounts, MountInfo{
			Type:        string(mount.Type),
			Source:      mount.Source,
			Destination: mount.Destination,
			Mode:        mount.Mode,
			RW:          mount.RW,
		})
	}

	// 转换网络信息
	for name, network := range c.NetworkSettings.Networks {
		info.Networks = append(info.Networks, NetworkInfo{
			Name:       name,
			NetworkID:  network.NetworkID,
			IPAddress:  network.IPAddress,
			MacAddress: network.MacAddress,
			Gateway:    network.Gateway,
		})
	}

	// 扩展字段
	info.Env = c.Config.Env
	info.RestartPolicy = RestartPolicyInfo{
		Name:              string(c.HostConfig.RestartPolicy.Name),
		MaximumRetryCount: c.HostConfig.RestartPolicy.MaximumRetryCount,
	}
	info.Memory = c.HostConfig.Memory
	info.NanoCPUs = c.HostConfig.NanoCPUs
	info.PortBindings = make(map[string]string)
	for port, bindings := range c.HostConfig.PortBindings {
		if len(bindings) > 0 {
			info.PortBindings[string(port)] = bindings[0].HostPort
		} else {
			info.PortBindings[string(port)] = ""
		}
	}

	return info, nil
}

// Create 创建容器
func (s *ContainerService) Create(ctx context.Context, opts CreateContainerOptions) (containerTypes.CreateResponse, error) {
	// 构建端口绑定配置
	portSet := make(nat.PortSet)
	portMap := make(nat.PortMap)
	for containerPort, hostPort := range opts.Ports {
		port := nat.Port(containerPort)
		portSet[port] = struct{}{}
		portMap[port] = []nat.PortBinding{
			{HostPort: hostPort},
		}
	}

	// 构建重启策略
	var restartPolicy containerTypes.RestartPolicy
	switch opts.Restart {
	case "always":
		restartPolicy = containerTypes.RestartPolicy{Name: "always"}
	case "on-failure":
		restartPolicy = containerTypes.RestartPolicy{Name: "on-failure"}
	case "unless-stopped":
		restartPolicy = containerTypes.RestartPolicy{Name: "unless-stopped"}
	default:
		restartPolicy = containerTypes.RestartPolicy{Name: "no"}
	}

	config := &containerTypes.Config{
		Image:        opts.Image,
		Cmd:          opts.Cmd,
		Env:          opts.Env,
		WorkingDir:   opts.WorkingDir,
		Labels:       opts.Labels,
		ExposedPorts: portSet,
	}

	hostConfig := &containerTypes.HostConfig{
		PortBindings:  portMap,
		RestartPolicy: restartPolicy,
		NetworkMode:   containerTypes.NetworkMode(opts.Network),
		Binds:         opts.Volumes,
	}

	resp, err := s.client.ContainerCreate(ctx, config, hostConfig, nil, nil, opts.Name)
	if err != nil {
		return containerTypes.CreateResponse{}, fmt.Errorf("创建容器失败: %w", err)
	}

	return resp, nil
}

// Start 启动容器
func (s *ContainerService) Start(ctx context.Context, containerID string) error {
	err := s.client.ContainerStart(ctx, containerID, containerTypes.StartOptions{})
	if err != nil {
		return fmt.Errorf("启动容器失败: %w", err)
	}
	return nil
}

// Stop 停止容器
func (s *ContainerService) Stop(ctx context.Context, containerID string, timeout *int) error {
	if timeout == nil {
		t := 10
		timeout = &t
	}
	err := s.client.ContainerStop(ctx, containerID, containerTypes.StopOptions{Timeout: timeout})
	if err != nil {
		return fmt.Errorf("停止容器失败: %w", err)
	}
	return nil
}

// Restart 重启容器
func (s *ContainerService) Restart(ctx context.Context, containerID string, timeout *int) error {
	if timeout == nil {
		t := 10
		timeout = &t
	}
	err := s.client.ContainerRestart(ctx, containerID, containerTypes.StopOptions{Timeout: timeout})
	if err != nil {
		return fmt.Errorf("重启容器失败: %w", err)
	}
	return nil
}

// Remove 删除容器
func (s *ContainerService) Remove(ctx context.Context, containerID string, force, removeVolumes bool) error {
	err := s.client.ContainerRemove(ctx, containerID, containerTypes.RemoveOptions{
		Force:         force,
		RemoveVolumes: removeVolumes,
	})
	if err != nil {
		return fmt.Errorf("删除容器失败: %w", err)
	}
	return nil
}

// GetImageID 获取容器使用的镜像ID
func (s *ContainerService) GetImageID(ctx context.Context, containerID string) (string, error) {
	c, err := s.client.ContainerInspect(ctx, containerID)
	if err != nil {
		return "", fmt.Errorf("获取容器详情失败: %w", err)
	}
	return c.Image, nil
}

// Logs 获取容器日志
func (s *ContainerService) Logs(ctx context.Context, containerID string, opts containerTypes.LogsOptions) (io.ReadCloser, error) {
	reader, err := s.client.ContainerLogs(ctx, containerID, opts)
	if err != nil {
		return nil, fmt.Errorf("获取容器日志失败: %w", err)
	}
	return reader, nil
}

// DemuxLogs 将 Docker 多路复用日志流（每帧带 8 字节头）合并为纯文本流，
// 否则日志内容中会夹杂不可见的帧头字节
func DemuxLogs(reader io.ReadCloser) io.ReadCloser {
	pr, pw := io.Pipe()
	go func() {
		_, err := stdcopy.StdCopy(pw, pw, reader)
		reader.Close()
		pw.CloseWithError(err)
	}()
	return pr
}

// Stats 获取容器资源统计（单次采样）
func (s *ContainerService) Stats(ctx context.Context, containerID string) (*ContainerStats, error) {
	resp, err := s.client.ContainerStats(ctx, containerID, false)
	if err != nil {
		return nil, fmt.Errorf("获取容器统计失败: %w", err)
	}
	defer resp.Body.Close()

	var v containerTypes.StatsResponse
	if err := json.NewDecoder(resp.Body).Decode(&v); err != nil {
		return nil, fmt.Errorf("解析容器统计失败: %w", err)
	}
	return calculateContainerStats(&v), nil
}

// StatsChannel 返回持续推送的容器统计通道（约每秒一条），ctx 取消时通道关闭。
// 容器停止等原因导致流结束时，通过 errCh 返回错误
func (s *ContainerService) StatsChannel(ctx context.Context, containerID string) (<-chan *ContainerStats, <-chan error) {
	statsCh := make(chan *ContainerStats)
	errCh := make(chan error, 1)

	go func() {
		defer close(statsCh)

		resp, err := s.client.ContainerStats(ctx, containerID, true)
		if err != nil {
			errCh <- fmt.Errorf("获取容器统计失败: %w", err)
			return
		}
		defer resp.Body.Close()

		decoder := json.NewDecoder(resp.Body)
		for {
			var v containerTypes.StatsResponse
			if err := decoder.Decode(&v); err != nil {
				if ctx.Err() == nil {
					errCh <- fmt.Errorf("统计流已结束: %w", err)
				}
				return
			}
			stats := calculateContainerStats(&v)
			select {
			case statsCh <- stats:
			case <-ctx.Done():
				return
			}
		}
	}()

	return statsCh, errCh
}

// calculateContainerStats 将 Docker 原始统计转换为展示用的聚合值（与 docker stats CLI 口径一致）
func calculateContainerStats(v *containerTypes.StatsResponse) *ContainerStats {
	stats := &ContainerStats{
		MemoryLimit: v.MemoryStats.Limit,
		Pids:        v.PidsStats.Current,
		OnlineCPUs:  v.CPUStats.OnlineCPUs,
	}

	// CPU 使用率 = (容器CPU增量 / 系统CPU增量) * 核数 * 100
	cpuDelta := float64(v.CPUStats.CPUUsage.TotalUsage) - float64(v.PreCPUStats.CPUUsage.TotalUsage)
	systemDelta := float64(v.CPUStats.SystemUsage) - float64(v.PreCPUStats.SystemUsage)
	if systemDelta > 0 && cpuDelta > 0 {
		onlineCPUs := v.CPUStats.OnlineCPUs
		if onlineCPUs == 0 {
			onlineCPUs = uint32(len(v.CPUStats.CPUUsage.PercpuUsage))
		}
		if onlineCPUs == 0 {
			onlineCPUs = v.NumProcs
		}
		if onlineCPUs == 0 {
			onlineCPUs = 1
		}
		stats.OnlineCPUs = onlineCPUs
		stats.CPUPercent = (cpuDelta / systemDelta) * float64(onlineCPUs) * 100
	}

	// 内存：从 usage 中扣除缓存页（cgroup v2: inactive_file；v1: total_inactive_file）
	if v.MemoryStats.PrivateWorkingSet > 0 { // Windows
		stats.MemoryUsage = v.MemoryStats.PrivateWorkingSet
	} else {
		stats.MemoryUsage = v.MemoryStats.Usage
		if v.MemoryStats.Stats != nil {
			inactive := uint64(0)
			if v2, ok := v.MemoryStats.Stats["inactive_file"]; ok {
				inactive = v2
			} else if v1, ok := v.MemoryStats.Stats["total_inactive_file"]; ok {
				inactive = v1
			}
			if stats.MemoryUsage > inactive {
				stats.MemoryUsage -= inactive
			}
		}
	}
	if v.MemoryStats.Limit > 0 {
		stats.MemoryPercent = float64(stats.MemoryUsage) / float64(v.MemoryStats.Limit) * 100
	}

	// 网络：多网卡累加
	for _, net := range v.Networks {
		stats.NetworkRx += net.RxBytes
		stats.NetworkTx += net.TxBytes
	}

	// 块IO：按操作类型累加字节数
	for _, entry := range v.BlkioStats.IoServiceBytesRecursive {
		switch entry.Op {
		case "read":
			stats.BlockRead += entry.Value
		case "write":
			stats.BlockWrite += entry.Value
		}
	}

	return stats
}

// ExecCreate 创建执行命令
func (s *ContainerService) ExecCreate(ctx context.Context, containerID string, cmd []string, user string) (containerTypes.ExecCreateResponse, error) {
	config := containerTypes.ExecOptions{
		AttachStdout: true,
		AttachStderr: true,
		AttachStdin:  true,
		Tty:          true,
		Cmd:          cmd,
		User:         user,
	}

	resp, err := s.client.ContainerExecCreate(ctx, containerID, config)
	if err != nil {
		return containerTypes.ExecCreateResponse{}, fmt.Errorf("创建执行命令失败: %w", err)
	}

	return resp, nil
}

// ExecAttach 连接到执行命令
func (s *ContainerService) ExecAttach(ctx context.Context, execID string) (types.HijackedResponse, error) {
	config := containerTypes.ExecAttachOptions{
		Detach: false,
		Tty:    true,
	}

	resp, err := s.client.ContainerExecAttach(ctx, execID, config)
	if err != nil {
		return types.HijackedResponse{}, fmt.Errorf("连接执行命令失败: %w", err)
	}

	return resp, nil
}

// ExecResize 调整执行命令终端大小
func (s *ContainerService) ExecResize(ctx context.Context, execID string, width, height uint) error {
	err := s.client.ContainerExecResize(ctx, execID, containerTypes.ResizeOptions{
		Height: height,
		Width:  width,
	})
	if err != nil {
		return fmt.Errorf("调整终端大小失败: %w", err)
	}
	return nil
}

// Pause 暂停容器
func (s *ContainerService) Pause(ctx context.Context, containerID string) error {
	if err := s.client.ContainerPause(ctx, containerID); err != nil {
		return fmt.Errorf("暂停容器失败: %w", err)
	}
	return nil
}

// Unpause 恢复容器
func (s *ContainerService) Unpause(ctx context.Context, containerID string) error {
	if err := s.client.ContainerUnpause(ctx, containerID); err != nil {
		return fmt.Errorf("恢复容器失败: %w", err)
	}
	return nil
}

// Rename 重命名容器
func (s *ContainerService) Rename(ctx context.Context, containerID, newName string) error {
	if newName == "" {
		return fmt.Errorf("新名称不能为空")
	}
	if err := s.client.ContainerRename(ctx, containerID, newName); err != nil {
		return fmt.Errorf("重命名容器失败: %w", err)
	}
	return nil
}

// UpdateOptions 容器更新选项（无需重建，即时生效）
type UpdateOptions struct {
	Memory          int64  `json:"memory"`
	MemorySwap      int64  `json:"memory_swap"`
	CPUShares       int64  `json:"cpu_shares"`
	CPUPeriod       int64  `json:"cpu_period"`
	CPUQuota        int64  `json:"cpu_quota"`
	CPUSetCPUs      string `json:"cpuset_cpus"`
	CPUSetMems      string `json:"cpuset_mems"`
	NanoCPUs        int64  `json:"nano_cpus"`
	BlkioWeight     uint16 `json:"blkio_weight"`
	RestartPolicy   string `json:"restart_policy"`
	RestartMaxCount int    `json:"restart_max_count"`
}

// Update 更新容器配置（重启策略、资源限制等，无需重建）
func (s *ContainerService) Update(ctx context.Context, containerID string, opts UpdateOptions) (containerTypes.UpdateResponse, error) {
	restartPolicy := containerTypes.RestartPolicy{Name: "no"}
	if opts.RestartPolicy != "" {
		restartPolicy = containerTypes.RestartPolicy{
			Name:              containerTypes.RestartPolicyMode(opts.RestartPolicy),
			MaximumRetryCount: opts.RestartMaxCount,
		}
	}

	// Docker 要求 MemorySwap >= Memory。当设置了内存限制但未指定 swap 时，
	// 将 swap 设为 -1（无限），避免 "Memory limit should be smaller than memoryswap" 错误
	if opts.Memory > 0 && opts.MemorySwap == 0 {
		opts.MemorySwap = -1
	}

	config := containerTypes.UpdateConfig{
		Resources: containerTypes.Resources{
			Memory:      opts.Memory,
			MemorySwap:  opts.MemorySwap,
			CPUShares:   opts.CPUShares,
			CPUPeriod:   opts.CPUPeriod,
			CPUQuota:    opts.CPUQuota,
			CpusetCpus:  opts.CPUSetCPUs,
			CpusetMems:  opts.CPUSetMems,
			NanoCPUs:    opts.NanoCPUs,
			BlkioWeight: opts.BlkioWeight,
		},
		RestartPolicy: restartPolicy,
	}

	resp, err := s.client.ContainerUpdate(ctx, containerID, config)
	if err != nil {
		return containerTypes.UpdateResponse{}, fmt.Errorf("更新容器配置失败: %w", err)
	}
	return resp, nil
}

// RecreateOptions 重建容器选项（用于修改不可热更新的配置：环境变量、端口映射等）
type RecreateOptions struct {
	Env        []string          `json:"env"`  // 完整替换的环境变量列表
	Ports      map[string]string `json:"ports"` // "80/tcp": "8080"，空值表示只暴露不绑定
	Restart    string            `json:"restart"`
	Memory     int64             `json:"memory"`
	NanoCPUs   int64             `json:"nano_cpus"`
	StartAfter bool              `json:"start_after"` // 重建后是否自动启动
}

// Recreate 重建容器（停止→删除→以相同名称和更新后的配置重建）
// 用于修改 Docker 不允许热更新的配置（环境变量、端口映射等）
func (s *ContainerService) Recreate(ctx context.Context, containerID string, opts RecreateOptions) (string, error) {
	inspect, err := s.client.ContainerInspect(ctx, containerID)
	if err != nil {
		return "", fmt.Errorf("获取容器详情失败: %w", err)
	}

	// 停止并删除旧容器
	_ = s.client.ContainerStop(ctx, containerID, containerTypes.StopOptions{})
	if err := s.client.ContainerRemove(ctx, containerID, containerTypes.RemoveOptions{Force: true}); err != nil {
		return "", fmt.Errorf("删除旧容器失败: %w", err)
	}

	// 名称去掉前导斜杠
	name := strings.TrimPrefix(inspect.Name, "/")

	// 端口映射
	var portMap nat.PortMap
	portSet := make(nat.PortSet)
	if opts.Ports == nil {
		// 未指定时保留现有端口映射
		portMap = inspect.HostConfig.PortBindings
		for port := range portMap {
			portSet[port] = struct{}{}
		}
		for port := range inspect.Config.ExposedPorts {
			portSet[port] = struct{}{}
		}
	} else {
		portMap = make(nat.PortMap)
		for containerPort, hostPort := range opts.Ports {
			port := nat.Port(containerPort)
			portSet[port] = struct{}{}
			if hostPort != "" {
				portMap[port] = []nat.PortBinding{{HostPort: hostPort}}
			}
		}
	}

	// 重启策略：未指定时保留原策略
	restartPolicy := inspect.HostConfig.RestartPolicy
	switch opts.Restart {
	case "always":
		restartPolicy = containerTypes.RestartPolicy{Name: "always"}
	case "on-failure":
		restartPolicy = containerTypes.RestartPolicy{Name: "on-failure"}
	case "unless-stopped":
		restartPolicy = containerTypes.RestartPolicy{Name: "unless-stopped"}
	case "no":
		restartPolicy = containerTypes.RestartPolicy{Name: "no"}
	}

	// 环境变量：未指定时保留原配置
	env := opts.Env
	if env == nil {
		env = inspect.Config.Env
	}

	config := &containerTypes.Config{
		Image:        inspect.Config.Image,
		Cmd:          inspect.Config.Cmd,
		Env:          env,
		WorkingDir:   inspect.Config.WorkingDir,
		Labels:       inspect.Config.Labels,
		Entrypoint:   inspect.Config.Entrypoint,
		ExposedPorts: portSet,
	}

	hostConfig := &containerTypes.HostConfig{
		PortBindings:  portMap,
		RestartPolicy: restartPolicy,
		NetworkMode:   inspect.HostConfig.NetworkMode,
		Binds:         inspect.HostConfig.Binds,
		AutoRemove:    inspect.HostConfig.AutoRemove,
		Resources: containerTypes.Resources{
			Memory:   opts.Memory,
			NanoCPUs: opts.NanoCPUs,
		},
	}

	resp, err := s.client.ContainerCreate(ctx, config, hostConfig, nil, nil, name)
	if err != nil {
		return "", fmt.Errorf("重建容器失败: %w", err)
	}

	if opts.StartAfter {
		if err := s.client.ContainerStart(ctx, resp.ID, containerTypes.StartOptions{}); err != nil {
			return resp.ID, fmt.Errorf("容器已重建但启动失败: %w", err)
		}
	}

	return resp.ID, nil
}

// getContainerName 获取容器名称（去掉前导斜杠）
func getContainerName(names []string) string {
	if len(names) == 0 {
		return ""
	}
	name := names[0]
	if len(name) > 0 && name[0] == '/' {
		name = name[1:]
	}
	return name
}

// mustParseInt 安全解析整数
func mustParseInt(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

// mustParseInt64 安全解析 int64
func mustParseInt64(s string) int64 {
	n, _ := strconv.ParseInt(s, 10, 64)
	return n
}

// buildStatusString 构建状态字符串
func buildStatusString(state *containerTypes.State) string {
	var parts []string
	parts = append(parts, state.Status)
	if state.Running {
		if state.StartedAt != "" {
			parts = append(parts, "since", state.StartedAt)
		}
	} else if state.ExitCode != 0 {
		parts = append(parts, fmt.Sprintf("exit code %d", state.ExitCode))
	}
	return strings.Join(parts, " ")
}
