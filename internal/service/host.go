package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"rubick/internal/model"
	"rubick/internal/repository"
)

// hostAuditPath 审计路径前缀（沿用原 REST 语义，便于审计页按 path 过滤）
const hostAuditPath = "/hosts"

// ListHosts 列出所有主机（清除敏感字段）。
func (s *Service) ListHosts() ([]model.Host, error) {
	hosts, err := repository.ListHosts()
	if err != nil {
		return nil, err
	}
	for i := range hosts {
		hosts[i].ClearSensitiveFields()
	}
	return hosts, nil
}

// CreateHost 创建主机。校验类型；设为默认时清除其他主机的默认标记。
func (s *Service) CreateHost(host *model.Host) error {
	start := time.Now()
	opErr := s.createHost(host)
	s.audit("POST", hostAuditPath, start, opErr)
	return opErr
}

func (s *Service) createHost(host *model.Host) error {
	if !validHostType(host.Type) {
		return errors.New("无效的主机类型，必须是 local、tcp 或 ssh")
	}
	if host.IsDefault {
		if err := repository.ClearDefaultHost(); err != nil {
			return err
		}
	}
	return repository.CreateHost(host)
}

// HostUpdate 主机更新入参：指针字段为 nil 表示不更新（区别于零值），
// 避免把未提交的 is_active/skip_tls_verify 等字段误清零。
type HostUpdate struct {
	Name          *string
	Host          *string
	Type          *string
	Description   *string
	IsDefault     *bool
	IsActive      *bool
	SkipTLSVerify *bool
	DockerPort    *int
	SSHPort       *int
	SSHUser       *string
	SSHAuthType   *string
	SSHPassword   *string
	SSHPrivateKey *string
	TLSCertID     *string
}

// UpdateHost 更新主机，并移除缓存的 Docker 连接使新配置生效。
func (s *Service) UpdateHost(id string, u HostUpdate) error {
	start := time.Now()
	opErr := s.updateHost(id, u)
	s.audit("PUT", hostAuditPath+"/"+shortID(id), start, opErr)
	return opErr
}

func (s *Service) updateHost(id string, u HostUpdate) error {
	if _, err := repository.GetHostByID(id); err != nil {
		return fmt.Errorf("主机不存在: %w", err)
	}
	if u.Type != nil && !validHostType(*u.Type) {
		return errors.New("无效的主机类型，必须是 local、tcp 或 ssh")
	}
	if u.IsDefault != nil && *u.IsDefault {
		if err := repository.ClearDefaultHost(); err != nil {
			return err
		}
	}

	// 转成 repository 层的字段映射（键为 gorm 列名）
	fields := map[string]interface{}{}
	if u.Name != nil && *u.Name != "" {
		fields["name"] = *u.Name
	}
	if u.Host != nil && *u.Host != "" {
		fields["host"] = *u.Host
	}
	if u.Type != nil && *u.Type != "" {
		fields["type"] = *u.Type
	}
	if u.Description != nil {
		fields["description"] = *u.Description
	}
	if u.IsDefault != nil {
		fields["is_default"] = *u.IsDefault
	}
	if u.IsActive != nil {
		fields["is_active"] = *u.IsActive
	}
	if u.SkipTLSVerify != nil {
		fields["skip_tls_verify"] = *u.SkipTLSVerify
	}
	if u.DockerPort != nil && *u.DockerPort > 0 {
		fields["docker_port"] = *u.DockerPort
	}
	if u.SSHPort != nil && *u.SSHPort > 0 {
		fields["ssh_port"] = *u.SSHPort
	}
	if u.SSHUser != nil && *u.SSHUser != "" {
		fields["ssh_user"] = *u.SSHUser
	}
	if u.SSHAuthType != nil && *u.SSHAuthType != "" {
		fields["ssh_auth_type"] = *u.SSHAuthType
	}
	if u.SSHPassword != nil && *u.SSHPassword != "" {
		fields["ssh_password"] = *u.SSHPassword
	}
	if u.SSHPrivateKey != nil && *u.SSHPrivateKey != "" {
		fields["ssh_private_key"] = *u.SSHPrivateKey
	}
	if u.TLSCertID != nil && *u.TLSCertID != "" {
		fields["tls_cert_id"] = *u.TLSCertID
	}

	if err := repository.UpdateHost(id, fields); err != nil {
		return err
	}
	// 与原 handler 一致：更新后移除缓存连接，下次访问按新配置重连
	return s.manager.RemoveClient(id)
}

// DeleteHost 删除主机。本地主机不可删除；删除后移除缓存连接。
func (s *Service) DeleteHost(id string) error {
	start := time.Now()
	opErr := s.deleteHost(id)
	s.audit("DELETE", hostAuditPath+"/"+shortID(id), start, opErr)
	return opErr
}

func (s *Service) deleteHost(id string) error {
	host, err := repository.GetHostByID(id)
	if err != nil {
		return fmt.Errorf("主机不存在: %w", err)
	}
	if host.Type == "local" {
		return errors.New("不能删除本地主机")
	}
	if err := s.manager.RemoveClient(id); err != nil {
		return err
	}
	return repository.DeleteHost(id)
}

// TestHostResult 主机连接测试结果
type TestHostResult struct {
	Success bool
	Message string
}

// TestHost 测试主机连接并持久化在线状态（侧栏红/绿点依据 is_active）。
func (s *Service) TestHost(ctx context.Context, id string) TestHostResult {
	start := time.Now()
	res := s.testHost(ctx, id)
	path := hostAuditPath + "/" + shortID(id) + "/test"
	if res.Success {
		s.audit("POST", path, start, nil)
	} else {
		s.audit("POST", path, start, errors.New(res.Message))
	}
	return res
}

func (s *Service) testHost(ctx context.Context, id string) TestHostResult {
	host, err := repository.GetHostByID(id)
	if err != nil {
		return TestHostResult{Success: false, Message: "主机不存在"}
	}
	if err := s.manager.TestConnection(ctx, host); err != nil {
		_ = repository.SetHostActive(id, false)
		return TestHostResult{Success: false, Message: "连接失败: " + err.Error()}
	}
	_ = repository.SetHostActive(id, true)
	return TestHostResult{Success: true, Message: "连接成功"}
}

// SetDefaultHost 设为默认主机（事务内清除其他默认标记）。
func (s *Service) SetDefaultHost(id string) error {
	start := time.Now()
	opErr := repository.SetDefaultHost(id)
	s.audit("POST", hostAuditPath+"/"+shortID(id)+"/default", start, opErr)
	return opErr
}

// GetHost 按 ID 获取主机（清除敏感字段）。
func (s *Service) GetHost(id string) (*model.Host, error) {
	host, err := repository.GetHostByID(id)
	if err != nil {
		return nil, err
	}
	host.ClearSensitiveFields()
	return host, nil
}

// validHostType 校验主机类型
func validHostType(t string) bool {
	return t == "local" || t == "tcp" || t == "ssh"
}

// shortID 取 ID 前 12 位用于审计路径展示（与 docker 短 ID 惯例一致）
func shortID(id string) string {
	if len(id) > 12 {
		return id[:12]
	}
	return id
}
