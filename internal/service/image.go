package service

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/docker/docker/api/types/image"
	"github.com/docker/docker/api/types/registry"

	"rubick/internal/docker"
	"rubick/internal/model"
	"rubick/internal/repository"
)

// 审计路径前缀
const (
	imageAuditPath    = "/images"
	registryAuditPath = "/registries"
)

// ListImages 列出镜像。
func (s *Service) ListImages(ctx context.Context, hostID string) ([]docker.ImageInfo, error) {
	cli, err := s.clientFor(ctx, hostID)
	if err != nil {
		return nil, err
	}
	return docker.NewImageService(cli).List(ctx, true)
}

// GetImage 获取镜像 inspect 详情。
func (s *Service) GetImage(ctx context.Context, hostID, imageID string) (image.InspectResponse, error) {
	cli, err := s.clientFor(ctx, hostID)
	if err != nil {
		return image.InspectResponse{}, err
	}
	return docker.NewImageService(cli).Get(ctx, imageID)
}

// ImageHistory 镜像构建历史（docker history）。
func (s *Service) ImageHistory(ctx context.Context, hostID, imageID string) ([]image.HistoryResponseItem, error) {
	cli, err := s.clientFor(ctx, hostID)
	if err != nil {
		return nil, err
	}
	return docker.NewImageService(cli).History(ctx, imageID)
}

// RemoveImage 删除镜像（审计埋点）。
func (s *Service) RemoveImage(ctx context.Context, hostID, imageID string, force bool) error {
	cli, err := s.clientFor(ctx, hostID)
	if err != nil {
		return err
	}
	start := time.Now()
	_, opErr := docker.NewImageService(cli).Remove(ctx, imageID, force)
	s.audit("DELETE", imageAuditPath+"/"+shortID(imageID), start, opErr)
	return opErr
}

// TagImage 给镜像打标签（审计埋点）。
func (s *Service) TagImage(ctx context.Context, hostID, imageID, repo, tag string) error {
	cli, err := s.clientFor(ctx, hostID)
	if err != nil {
		return err
	}
	start := time.Now()
	opErr := docker.NewImageService(cli).Tag(ctx, imageID, repo, tag)
	s.audit("POST", imageAuditPath+"/"+shortID(imageID)+"/tag", start, opErr)
	return opErr
}

// PruneImages 清理未使用镜像（审计埋点）。
func (s *Service) PruneImages(ctx context.Context, hostID string, all bool) (image.PruneReport, error) {
	cli, err := s.clientFor(ctx, hostID)
	if err != nil {
		return image.PruneReport{}, err
	}
	start := time.Now()
	report, opErr := docker.NewImageService(cli).Prune(ctx, all)
	s.audit("POST", imageAuditPath+"/prune", start, opErr)
	return report, opErr
}

// PullImage 拉取镜像，返回 JSONMessage 进度流（调用方解码并 Close）。
// registryID 非空时优先使用已保存仓库凭据（回填到 opts 内联字段，与
// web handler 同模式），其次使用 opts 自带用户名/密码（可匿名）。
func (s *Service) PullImage(ctx context.Context, hostID string, opts docker.PullOptions, registryID string) (io.ReadCloser, error) {
	if opts.Image == "" {
		return nil, errors.New("请填写镜像名")
	}
	auth, err := s.registryAuth(registryID, opts.Registry, opts.Username, opts.Password)
	if err != nil {
		return nil, err
	}
	if auth != nil {
		opts.Username, opts.Password, opts.Registry = auth.Username, auth.Password, auth.ServerAddress
	}

	cli, err := s.clientFor(ctx, hostID)
	if err != nil {
		return nil, err
	}
	start := time.Now()
	r, opErr := docker.NewImageService(cli).Pull(ctx, opts)
	s.audit("POST", imageAuditPath+"/create", start, opErr)
	return r, opErr
}

// PushImage 推送镜像，返回 JSONMessage 进度流。
func (s *Service) PushImage(ctx context.Context, hostID, imageRef, registryID string, all bool) (io.ReadCloser, error) {
	auth, err := s.registryAuth(registryID, "", "", "")
	if err != nil {
		return nil, err
	}
	cli, err := s.clientFor(ctx, hostID)
	if err != nil {
		return nil, err
	}
	start := time.Now()
	r, opErr := docker.NewImageService(cli).Push(ctx, imageRef, docker.PushOptions{
		All:          all,
		RegistryAuth: encodeRegistryAuth(auth),
	})
	s.audit("POST", imageAuditPath+"/"+shortID(imageRef)+"/push", start, opErr)
	return r, opErr
}

// SearchImages 在 Docker Hub 搜索镜像。
func (s *Service) SearchImages(ctx context.Context, hostID, term string, limit int) ([]docker.SearchResult, error) {
	cli, err := s.clientFor(ctx, hostID)
	if err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = 10
	}
	return docker.NewImageService(cli).Search(ctx, docker.SearchOptions{Term: term, Limit: limit})
}

// BuildImage 构建镜像（contextReader 为 tar 构建上下文流），返回进度流。
func (s *Service) BuildImage(ctx context.Context, hostID string, contextReader io.Reader, opts docker.BuildOptions) (io.ReadCloser, error) {
	if len(opts.Tags) == 0 || opts.Tags[0] == "" {
		return nil, errors.New("请填写镜像标签")
	}
	authConfigs, err := s.buildAuthConfigs()
	if err != nil {
		return nil, err
	}
	opts.AuthConfigs = authConfigs

	cli, err := s.clientFor(ctx, hostID)
	if err != nil {
		return nil, err
	}
	start := time.Now()
	r, opErr := docker.NewImageService(cli).Build(ctx, contextReader, opts)
	s.audit("POST", imageAuditPath+"/build", start, opErr)
	return r, opErr
}

// registryAuth 解析推送/拉取凭据：registryID 优先，其次内联账密（可全空 = 匿名）。
func (s *Service) registryAuth(registryID, serverAddress, username, password string) (*registry.AuthConfig, error) {
	if registryID != "" {
		reg, err := repository.GetRegistryByID(registryID)
		if err != nil {
			return nil, fmt.Errorf("获取镜像仓库配置失败: %w", err)
		}
		return &registry.AuthConfig{
			Username:      reg.Username,
			Password:      reg.Password,
			ServerAddress: reg.ServerAddress,
		}, nil
	}
	if username != "" && password != "" {
		return &registry.AuthConfig{
			Username:      username,
			Password:      password,
			ServerAddress: serverAddress,
		}, nil
	}
	return nil, nil
}

// buildAuthConfigs 汇总已保存仓库凭据（build 从私有基础镜像拉取时使用）。
func (s *Service) buildAuthConfigs() (map[string]registry.AuthConfig, error) {
	registries, err := repository.ListRegistries()
	if err != nil {
		return nil, err
	}
	configs := make(map[string]registry.AuthConfig)
	for _, reg := range registries {
		if reg.Username == "" {
			continue
		}
		configs[reg.ServerAddress] = registry.AuthConfig{
			Username:      reg.Username,
			Password:      reg.Password,
			ServerAddress: reg.ServerAddress,
		}
	}
	return configs, nil
}

// encodeRegistryAuth AuthConfig → base64（pull/push 请求头 X-Registry-Auth）
func encodeRegistryAuth(auth *registry.AuthConfig) string {
	if auth == nil {
		return ""
	}
	authBytes, _ := json.Marshal(auth)
	return base64.StdEncoding.EncodeToString(authBytes)
}

// ListRegistries 已保存的镜像仓库凭据列表（清除敏感字段）。
func (s *Service) ListRegistries() ([]model.Registry, error) {
	registries, err := repository.ListRegistries()
	if err != nil {
		return nil, err
	}
	for i := range registries {
		registries[i].ClearSensitiveFields()
	}
	return registries, nil
}

// SaveRegistry 新建或更新镜像仓库凭据（id 为空即新建；审计埋点）。
func (s *Service) SaveRegistry(reg *model.Registry) error {
	start := time.Now()
	var opErr error
	if reg.ID == "" {
		opErr = repository.CreateRegistry(reg)
	} else {
		// 密码留空表示不修改（ClearSensitiveFields 已清空回显）
		opErr = repository.UpdateRegistry(reg.ID, reg)
	}
	path := registryAuditPath
	if reg.ID != "" {
		path += "/" + shortID(reg.ID)
	}
	s.audit("PUT", path, start, opErr)
	return opErr
}

// DeleteRegistry 删除镜像仓库凭据（审计埋点）。
func (s *Service) DeleteRegistry(id string) error {
	start := time.Now()
	opErr := repository.DeleteRegistry(id)
	s.audit("DELETE", registryAuditPath+"/"+shortID(id), start, opErr)
	return opErr
}

// TestRegistryLogin 测试已保存仓库的登录（按 ID 取库内解密凭据；审计埋点）。
func (s *Service) TestRegistryLogin(ctx context.Context, id string) (string, error) {
	reg, err := repository.GetRegistryByID(id)
	if err != nil {
		return "", fmt.Errorf("获取仓库配置失败: %w", err)
	}
	cli, err := s.clientFor(ctx, "")
	if err != nil {
		return "", err
	}
	start := time.Now()
	body, opErr := cli.RegistryLogin(ctx, registry.AuthConfig{
		Username:      reg.Username,
		Password:      reg.Password,
		ServerAddress: reg.ServerAddress,
	})
	s.audit("POST", registryAuditPath+"/login", start, opErr)
	if opErr != nil {
		return "", opErr
	}
	return body.Status, nil
}
