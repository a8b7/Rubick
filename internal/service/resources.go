package service

import (
	"context"
	"time"

	"rubick/internal/docker"
	"rubick/internal/model"
	"rubick/internal/repository"
)

// 卷与网络的业务方法（迁移计划 N2-5 / N2-7）。
// 变更操作带审计埋点；查询类不埋点（与 web 端审计口径一致）。

const (
	volumeAuditPath  = "/volumes"
	networkAuditPath = "/networks"
)

// ---- 卷 ----

// ListVolumes 列出卷（含用量）。
func (s *Service) ListVolumes(ctx context.Context, hostID string) ([]docker.VolumeInfo, error) {
	cli, err := s.clientFor(ctx, hostID)
	if err != nil {
		return nil, err
	}
	return docker.NewVolumeService(cli).List(ctx)
}

// CreateVolume 创建卷（审计埋点）。
func (s *Service) CreateVolume(ctx context.Context, hostID string, opts docker.CreateVolumeOptions) error {
	cli, err := s.clientFor(ctx, hostID)
	if err != nil {
		return err
	}
	start := time.Now()
	_, opErr := docker.NewVolumeService(cli).Create(ctx, opts)
	s.audit("POST", volumeAuditPath, start, opErr)
	return opErr
}

// RemoveVolume 删除卷（审计埋点）。
func (s *Service) RemoveVolume(ctx context.Context, hostID, name string, force bool) error {
	cli, err := s.clientFor(ctx, hostID)
	if err != nil {
		return err
	}
	start := time.Now()
	opErr := docker.NewVolumeService(cli).Remove(ctx, name, force)
	s.audit("DELETE", volumeAuditPath+"/"+name, start, opErr)
	return opErr
}

// ---- 网络 ----

// ListNetworks 列出网络。
func (s *Service) ListNetworks(ctx context.Context, hostID string) ([]docker.DockerNetwork, error) {
	cli, err := s.clientFor(ctx, hostID)
	if err != nil {
		return nil, err
	}
	return docker.NewNetworkService(cli).List(ctx)
}

// CreateNetwork 创建网络（审计埋点）。
func (s *Service) CreateNetwork(ctx context.Context, hostID string, opts docker.CreateNetworkOptions) error {
	cli, err := s.clientFor(ctx, hostID)
	if err != nil {
		return err
	}
	start := time.Now()
	_, opErr := docker.NewNetworkService(cli).Create(ctx, opts)
	s.audit("POST", networkAuditPath, start, opErr)
	return opErr
}

// RemoveNetwork 删除网络（审计埋点）。
func (s *Service) RemoveNetwork(ctx context.Context, hostID, id string) error {
	cli, err := s.clientFor(ctx, hostID)
	if err != nil {
		return err
	}
	start := time.Now()
	opErr := docker.NewNetworkService(cli).Remove(ctx, id)
	s.audit("DELETE", networkAuditPath+"/"+shortID(id), start, opErr)
	return opErr
}

// ---- 审计查询 ----

// AuditQuery 审计日志查询条件
type AuditQuery struct {
	Page     int
	PageSize int
	Method   string
	Path     string
}

// AuditPage 审计日志分页结果
type AuditPage struct {
	Logs  []model.AuditLog
	Total int64
}

// ListAuditLogs 分页查询审计日志。
func (s *Service) ListAuditLogs(q AuditQuery) (AuditPage, error) {
	if q.Page <= 0 {
		q.Page = 1
	}
	if q.PageSize <= 0 || q.PageSize > 200 {
		q.PageSize = 50
	}
	logs, total, err := repository.ListAuditLogs(q.Page, q.PageSize, q.Method, q.Path)
	return AuditPage{Logs: logs, Total: total}, err
}
