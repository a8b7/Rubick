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
// stderr 合并进 stdout，并剥离 Docker 多路复用帧头（与原 WS 日志通路一致；
// docker v28 的 LogsOptions 已无 Tty 字段，TTY 容器的原始流也能被透传）。
func (s *Service) ContainerLogs(ctx context.Context, hostID, id string, opts containerTypes.LogsOptions) (io.ReadCloser, error) {
	cli, err := s.clientFor(ctx, hostID)
	if err != nil {
		return nil, err
	}
	r, err := docker.NewContainerService(cli).Logs(ctx, id, opts)
	if err != nil {
		return nil, err
	}
	return docker.DemuxLogs(r), nil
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
