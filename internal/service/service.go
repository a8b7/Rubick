// Package service 是 native UI 的唯一数据入口：聚合 internal/docker 的
// Docker 客户端管理与 internal/repository 的持久化，向 internal/ui 提供
// 与具体 UI 框架无关的业务方法。
//
// App 模式不再经过 HTTP（internal/handler 仅供 cmd/server API 服务复用），
// 原审计中间件的能力改为本层的 audit 埋点保留（见 audit.go）。
package service

import (
	"context"

	"github.com/docker/docker/client"

	"rubick/internal/docker"
	"rubick/internal/model"
	"rubick/internal/repository"
)

// Service 业务服务聚合根。并发安全：各方法独立调用 docker/repository，
// 无共享可变状态。
type Service struct {
	manager *docker.ClientManager
}

// New 创建服务（复用 docker.ClientManager 单例）。
func New() *Service {
	return &Service{manager: docker.GetManager()}
}

// DockerStatus 本地 Docker daemon 探测结果（App 启动引导用）。
type DockerStatus struct {
	Available bool
	Socket    string
	Hint      string
}

// ProbeDocker 探测本地 Docker daemon 可用性。走一次性临时 client，
// 不读写连接缓存，失败不影响现有连接状态。
func (s *Service) ProbeDocker(ctx context.Context) DockerStatus {
	ctx, cancel := context.WithTimeout(ctx, dockerProbeTimeout)
	defer cancel()

	socket, err := docker.ProbeLocalDaemon(ctx)
	if err != nil {
		return DockerStatus{
			Available: false,
			Socket:    socket,
			Hint:      "未检测到 Docker 服务，请启动 Docker Desktop 或 OrbStack",
		}
	}
	return DockerStatus{Available: true, Socket: socket}
}

// resolveHost 解析目标主机：hostID 为空时回退默认主机（无默认则回落本地）。
func (s *Service) resolveHost(hostID string) (*model.Host, error) {
	if hostID == "" {
		return repository.GetDefaultHost()
	}
	return repository.GetHostByID(hostID)
}

// client 获取指定主机的 Docker API 客户端（带连接缓存）。
func (s *Service) client(ctx context.Context, host *model.Host) (*client.Client, error) {
	conn, err := s.manager.GetClient(ctx, host)
	if err != nil {
		return nil, err
	}
	return conn.Connect(ctx)
}
