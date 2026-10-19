package service

import (
	"context"
	"fmt"
	"io"
	"time"

	"rubick/internal/docker"
	"rubick/internal/model"
	"rubick/internal/repository"
)

// Compose 项目业务（迁移计划 N2-6 / N2-7）。
// 项目元数据存 repository（SQLite）；up/down/logs/ps 经 CommandExecutor
// （本地或 SSH）驱动 docker compose CLI。

const composeAuditPath = "/compose"

// composeExecutor 按 主机类型 构建 compose 命令执行器（caller 负责 Close）。
func (s *Service) composeExecutor(ctx context.Context, hostID string) (docker.CommandExecutor, *model.Host, error) {
	host, err := s.resolveHost(hostID)
	if err != nil {
		return nil, nil, fmt.Errorf("获取主机失败: %w", err)
	}
	switch host.Type {
	case "local":
		exec, err := docker.NewLocalExecutor()
		return exec, host, err
	case "ssh":
		exec, err := docker.NewSSHExecutor(&docker.ConnectionConfig{
			Type:          docker.ConnectionTypeSSH,
			Host:          host.Host,
			SSHUser:       host.SSHUser,
			SSHAuthType:   host.SSHAuthType,
			SSHPrivateKey: host.SSHPrivateKey,
			SSHPassword:   host.SSHPassword,
			SSHPort:       host.SSHPort,
		})
		return exec, host, err
	default:
		return nil, nil, fmt.Errorf("Compose 操作暂不支持 %s 类型主机（仅本地/SSH）", host.Type)
	}
}

// composeOpts 把项目配置转成 compose 命令选项
func composeOpts(p *model.ComposeProject) docker.ComposeOptions {
	return docker.ComposeOptions{
		ProjectName: p.Name,
		WorkDir:     p.WorkDir,
		EnvFile:     p.EnvFile,
		ComposeFile: p.ComposeFile,
		UseWorkDir:  p.SourceType == "directory",
	}
}

// ListComposeProjects 列出主机的 Compose 项目。
func (s *Service) ListComposeProjects(hostID string) ([]model.ComposeProject, error) {
	return repository.ListComposeProjects(hostID)
}

// GetComposeProject 按 ID 取项目。
func (s *Service) GetComposeProject(id string) (*model.ComposeProject, error) {
	return repository.GetComposeProjectByID(id)
}

// SaveComposeProject 新建或更新项目（ID 空 = 新建；审计埋点）。
func (s *Service) SaveComposeProject(p *model.ComposeProject) error {
	start := time.Now()
	var opErr error
	path := composeAuditPath
	if p.ID == "" {
		if p.HostID == "" {
			opErr = fmt.Errorf("缺少主机")
		} else {
			opErr = repository.CreateComposeProject(p)
		}
	} else {
		opErr = repository.UpdateComposeProject(p.ID, p)
		path += "/" + shortID(p.ID)
	}
	s.audit("PUT", path, start, opErr)
	return opErr
}

// DeleteComposeProject 删除项目（仅元数据，不动容器；审计埋点）。
func (s *Service) DeleteComposeProject(id string) error {
	start := time.Now()
	opErr := repository.DeleteComposeProject(id)
	s.audit("DELETE", composeAuditPath+"/"+shortID(id), start, opErr)
	return opErr
}

// ComposeUp 启动项目（up -d 后台模式，返回命令输出；审计埋点）。
// 目录模式直接用 WorkDir；内容模式由 compose 服务写临时文件。
func (s *Service) ComposeUp(ctx context.Context, hostID string, p *model.ComposeProject, build bool) (string, error) {
	exec, _, err := s.composeExecutor(ctx, hostID)
	if err != nil {
		return "", err
	}
	defer exec.Close()

	start := time.Now()
	svc := docker.NewComposeService(exec)
	r, opErr := svc.Up(ctx, p.Content, docker.UpOptions{
		ComposeOptions: composeOpts(p),
		Build:          build,
		Detach:         true,
		RemoveOrphans:  true,
	})
	if opErr == nil {
		_, _ = io.Copy(io.Discard, r)
		r.Close()
	}
	s.audit("POST", composeAuditPath+"/"+shortID(p.ID)+"/up", start, opErr)
	if opErr != nil {
		return "", opErr
	}
	// 启动后记录状态（尽力而为）
	_ = repository.UpdateComposeProjectStatus(p.ID, "running")
	return "启动完成", nil
}

// ComposeDown 停止并移除项目容器（审计埋点）。
func (s *Service) ComposeDown(ctx context.Context, hostID string, p *model.ComposeProject) (string, error) {
	exec, _, err := s.composeExecutor(ctx, hostID)
	if err != nil {
		return "", err
	}
	defer exec.Close()

	start := time.Now()
	svc := docker.NewComposeService(exec)
	out, opErr := svc.Down(ctx, p.Content, composeOpts(p), docker.DownOptions{RemoveOrphans: true})
	s.audit("POST", composeAuditPath+"/"+shortID(p.ID)+"/down", start, opErr)
	if opErr != nil {
		return "", opErr
	}
	_ = repository.UpdateComposeProjectStatus(p.ID, "stopped")
	return string(out), nil
}

// ComposePs 查询项目服务状态（并回写项目状态，尽力而为）。
func (s *Service) ComposePs(ctx context.Context, hostID string, p *model.ComposeProject) ([]docker.ServiceStatus, error) {
	exec, _, err := s.composeExecutor(ctx, hostID)
	if err != nil {
		return nil, err
	}
	defer exec.Close()

	svc := docker.NewComposeService(exec)
	statuses, err := svc.Ps(ctx, p.Content, composeOpts(p))
	if err != nil {
		return nil, err
	}
	state := "stopped"
	if len(statuses) > 0 {
		state = "running"
		for _, st := range statuses {
			if st.State != "running" {
				state = "error"
				break
			}
		}
	}
	_ = repository.UpdateComposeProjectStatus(p.ID, state)
	return statuses, nil
}

// ComposeLogs 项目日志流（原始文本流；流关闭时连带关闭执行器）。
func (s *Service) ComposeLogs(ctx context.Context, hostID string, p *model.ComposeProject, tail string) (io.ReadCloser, error) {
	exec, _, err := s.composeExecutor(ctx, hostID)
	if err != nil {
		return nil, err
	}
	svc := docker.NewComposeService(exec)
	r, err := svc.Logs(ctx, p.Content, docker.LogsOptions{
		ComposeOptions: composeOpts(p),
		Follow:         true,
		Tail:           tail,
		Timestamps:     false,
	})
	if err != nil {
		exec.Close()
		return nil, err
	}
	return &executorStream{ReadCloser: r, exec: exec}, nil
}

// executorStream 流关闭时连带关闭 compose 执行器（SSH 连接等资源）
type executorStream struct {
	io.ReadCloser
	exec docker.CommandExecutor
}

func (e *executorStream) Close() error {
	err := e.ReadCloser.Close()
	if cerr := e.exec.Close(); err == nil {
		err = cerr
	}
	return err
}
