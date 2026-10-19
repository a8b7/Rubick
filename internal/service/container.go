package service

import (
	"context"
	"fmt"
	"io"
	"time"

	containerTypes "github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"

	"rubick/internal/docker"
)

// containerAuditPath 审计路径前缀（沿用原 REST 语义）
const containerAuditPath = "/containers"

// ContainerService 容器业务（挂在 Service 上，见 service.go）
//
// 所有方法都先解析主机（hostID 为空回退默认主机），再走 docker.ContainerService。

// ListContainers 列出指定主机的容器。
func (s *Service) ListContainers(ctx context.Context, hostID string, all bool) ([]docker.ContainerInfo, error) {
	cli, err := s.clientFor(ctx, hostID)
	if err != nil {
		return nil, err
	}
	return docker.NewContainerService(cli).List(ctx, all)
}

// GetContainer 获取容器详情。
func (s *Service) GetContainer(ctx context.Context, hostID, id string) (*docker.ContainerInfo, error) {
	cli, err := s.clientFor(ctx, hostID)
	if err != nil {
		return nil, err
	}
	return docker.NewContainerService(cli).Get(ctx, id)
}

// ContainerLogs 拉取容器日志流（调用方负责 Close）。
// 返回原始多路复用流（Tty=false 时带 8 字节帧头）：桌面 UI 用 stdcopy
// 分流以保留 stderr 来源（着色）；仅合并不区分来源时可用 docker.DemuxLogs。
func (s *Service) ContainerLogs(ctx context.Context, hostID, id string, opts containerTypes.LogsOptions) (io.ReadCloser, error) {
	cli, err := s.clientFor(ctx, hostID)
	if err != nil {
		return nil, err
	}
	return docker.NewContainerService(cli).Logs(ctx, id, opts)
}

// StartContainer 启动容器（审计埋点）。
func (s *Service) StartContainer(ctx context.Context, hostID, id string) error {
	cli, err := s.clientFor(ctx, hostID)
	if err != nil {
		return err
	}
	start := time.Now()
	opErr := docker.NewContainerService(cli).Start(ctx, id)
	s.audit("POST", containerAuditPath+"/"+shortID(id)+"/start", start, opErr)
	return opErr
}

// StopContainer 停止容器（timeout 为 nil 用 Docker 默认 10s）。
func (s *Service) StopContainer(ctx context.Context, hostID, id string, timeout *int) error {
	cli, err := s.clientFor(ctx, hostID)
	if err != nil {
		return err
	}
	start := time.Now()
	opErr := docker.NewContainerService(cli).Stop(ctx, id, timeout)
	s.audit("POST", containerAuditPath+"/"+shortID(id)+"/stop", start, opErr)
	return opErr
}

// RestartContainer 重启容器。
func (s *Service) RestartContainer(ctx context.Context, hostID, id string, timeout *int) error {
	cli, err := s.clientFor(ctx, hostID)
	if err != nil {
		return err
	}
	start := time.Now()
	opErr := docker.NewContainerService(cli).Restart(ctx, id, timeout)
	s.audit("POST", containerAuditPath+"/"+shortID(id)+"/restart", start, opErr)
	return opErr
}

// RemoveContainer 删除容器（审计埋点）。
func (s *Service) RemoveContainer(ctx context.Context, hostID, id string, force, removeVolumes bool) error {
	cli, err := s.clientFor(ctx, hostID)
	if err != nil {
		return err
	}
	start := time.Now()
	opErr := docker.NewContainerService(cli).Remove(ctx, id, force, removeVolumes)
	s.audit("DELETE", containerAuditPath+"/"+shortID(id), start, opErr)
	return opErr
}

// PauseContainer / UnpauseContainer 暂停与恢复。
func (s *Service) PauseContainer(ctx context.Context, hostID, id string) error {
	cli, err := s.clientFor(ctx, hostID)
	if err != nil {
		return err
	}
	start := time.Now()
	opErr := docker.NewContainerService(cli).Pause(ctx, id)
	s.audit("POST", containerAuditPath+"/"+shortID(id)+"/pause", start, opErr)
	return opErr
}

func (s *Service) UnpauseContainer(ctx context.Context, hostID, id string) error {
	cli, err := s.clientFor(ctx, hostID)
	if err != nil {
		return err
	}
	start := time.Now()
	opErr := docker.NewContainerService(cli).Unpause(ctx, id)
	s.audit("POST", containerAuditPath+"/"+shortID(id)+"/unpause", start, opErr)
	return opErr
}

// CreateContainer 创建容器（审计埋点）。
func (s *Service) CreateContainer(ctx context.Context, hostID string, opts docker.CreateContainerOptions) (containerTypes.CreateResponse, error) {
	cli, err := s.clientFor(ctx, hostID)
	if err != nil {
		return containerTypes.CreateResponse{}, err
	}
	start := time.Now()
	resp, opErr := docker.NewContainerService(cli).Create(ctx, opts)
	s.audit("POST", containerAuditPath, start, opErr)
	return resp, opErr
}

// RenameContainer 重命名容器。
func (s *Service) RenameContainer(ctx context.Context, hostID, id, newName string) error {
	cli, err := s.clientFor(ctx, hostID)
	if err != nil {
		return err
	}
	start := time.Now()
	opErr := docker.NewContainerService(cli).Rename(ctx, id, newName)
	s.audit("POST", containerAuditPath+"/"+shortID(id)+"/rename", start, opErr)
	return opErr
}

// clientFor 解析主机并取 Docker 客户端。
func (s *Service) clientFor(ctx context.Context, hostID string) (*client.Client, error) {
	host, err := s.resolveHost(hostID)
	if err != nil {
		return nil, fmt.Errorf("获取主机失败: %w", err)
	}
	cli, err := s.client(ctx, host)
	if err != nil {
		return nil, fmt.Errorf("获取 Docker 客户端失败: %w", err)
	}
	return cli, nil
}

// ContainerExec 在容器内打开交互式 exec 会话（Tty=true 的原始 PTY 流），
// 返回的连接供 terminal 插件使用（调用方负责 Close）。
// 注意 N0-2/D9 结论：terminal 插件连接后会发送终端查询序列，非交互 shell
// 不响应时会污染行缓冲，UI 侧须在会话建立后先发 ^U（0x15）清行。
func (s *Service) ContainerExec(ctx context.Context, hostID, id string) (*docker.ExecConn, error) {
	cli, err := s.clientFor(ctx, hostID)
	if err != nil {
		return nil, err
	}
	conn, _, err := docker.NewExecConn(ctx, cli, id,
		[]string{"/bin/sh"},
		[]string{"TERM=xterm-256color"})
	if err != nil {
		return nil, fmt.Errorf("打开终端失败: %w", err)
	}
	return conn, nil
}

// ContainerStatsStream 订阅容器统计流（约每秒一条，ctx 取消时结束）。
func (s *Service) ContainerStatsStream(ctx context.Context, hostID, id string) (<-chan *docker.ContainerStats, <-chan error, error) {
	cli, err := s.clientFor(ctx, hostID)
	if err != nil {
		return nil, nil, err
	}
	statsCh, errCh := docker.NewContainerService(cli).StatsChannel(ctx, id)
	return statsCh, errCh, nil
}

// ContainerFiles 浏览容器内目录（CopyFromContainer tar 解析）。
func (s *Service) ContainerFiles(ctx context.Context, hostID, id, path string) ([]docker.ContainerFile, error) {
	cli, err := s.clientFor(ctx, hostID)
	if err != nil {
		return nil, err
	}
	return docker.NewContainerService(cli).ListFiles(ctx, id, path)
}

// DownloadContainerFile 下载容器内路径：文件返回内容，目录返回 tar 包。
func (s *Service) DownloadContainerFile(ctx context.Context, hostID, id, path string) (*docker.ContainerDownload, error) {
	cli, err := s.clientFor(ctx, hostID)
	if err != nil {
		return nil, err
	}
	start := time.Now()
	dl, opErr := docker.NewContainerService(cli).Download(ctx, id, path)
	s.audit("GET", containerAuditPath+"/"+shortID(id)+"/archive", start, opErr)
	return dl, opErr
}

// UploadContainerFiles 上传文件到容器目录（审计埋点）。
func (s *Service) UploadContainerFiles(ctx context.Context, hostID, id, dstDir string, items []docker.UploadFileItem) error {
	cli, err := s.clientFor(ctx, hostID)
	if err != nil {
		return err
	}
	start := time.Now()
	tarReader, opErr := docker.BuildUploadTar(items)
	if opErr != nil {
		return opErr
	}
	opErr = docker.NewContainerService(cli).CopyTo(ctx, id, dstDir, tarReader)
	s.audit("POST", containerAuditPath+"/"+shortID(id)+"/archive", start, opErr)
	return opErr
}
