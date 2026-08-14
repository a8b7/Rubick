package handler

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"time"

	"rubick/internal/model"
	"rubick/internal/repository"

	"github.com/docker/docker/api/types/registry"
	"github.com/gin-gonic/gin"
)

// ListRegistries 列出所有 Registry
func ListRegistries(c *gin.Context) {
	registries, err := repository.ListRegistries()
	if err != nil {
		ServerError(c, "获取 Registry 列表失败: "+err.Error())
		return
	}
	// 清除敏感字段
	for i := range registries {
		registries[i].ClearSensitiveFields()
	}
	Success(c, registries)
}

// CreateRegistry 创建 Registry
func CreateRegistry(c *gin.Context) {
	var reg model.Registry
	if err := c.ShouldBindJSON(&reg); err != nil {
		BadRequest(c, "无效的请求参数: "+err.Error())
		return
	}

	// 验证必填字段
	if reg.Name == "" {
		BadRequest(c, "Registry 名称不能为空")
		return
	}
	if reg.ServerAddress == "" {
		BadRequest(c, "Registry 地址不能为空")
		return
	}

	if err := repository.CreateRegistry(&reg); err != nil {
		ServerError(c, "创建 Registry 失败: "+err.Error())
		return
	}

	reg.ClearSensitiveFields()
	SuccessWithMessage(c, "Registry 创建成功", reg)
}

// GetRegistry 获取 Registry 详情
func GetRegistry(c *gin.Context) {
	id := c.Param("id")
	reg, err := repository.GetRegistryByID(id)
	if err != nil {
		NotFound(c, "Registry 不存在")
		return
	}
	reg.ClearSensitiveFields()
	Success(c, reg)
}

// UpdateRegistry 更新 Registry
func UpdateRegistry(c *gin.Context) {
	id := c.Param("id")

	var updates model.Registry
	if err := c.ShouldBindJSON(&updates); err != nil {
		BadRequest(c, "无效的请求参数: "+err.Error())
		return
	}

	if err := repository.UpdateRegistry(id, &updates); err != nil {
		ServerError(c, "更新 Registry 失败: "+err.Error())
		return
	}

	reg, _ := repository.GetRegistryByID(id)
	if reg != nil {
		reg.ClearSensitiveFields()
	}
	SuccessWithMessage(c, "Registry 更新成功", reg)
}

// DeleteRegistry 删除 Registry
func DeleteRegistry(c *gin.Context) {
	id := c.Param("id")

	if err := repository.DeleteRegistry(id); err != nil {
		ServerError(c, "删除 Registry 失败: "+err.Error())
		return
	}

	SuccessWithMessage(c, "Registry 删除成功", nil)
}

// TestRegistryConnection 测试 Registry 登录
func TestRegistryConnection(c *gin.Context) {
	id := c.Param("id")

	reg, err := repository.GetRegistryByID(id)
	if err != nil {
		NotFound(c, "Registry 不存在")
		return
	}

	// 使用指定主机（默认主机）的 Docker 客户端测试登录
	hostID := c.Query("host_id")
	host, err := getHost(hostID)
	if err != nil {
		ServerError(c, "获取主机失败: "+err.Error())
		return
	}

	cli, err := getClient(c.Request.Context(), host)
	if err != nil {
		ServerError(c, "获取 Docker 客户端失败: "+err.Error())
		return
	}

	auth := registry.AuthConfig{
		Username:      reg.Username,
		Password:      reg.Password,
		ServerAddress: reg.ServerAddress,
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()

	body, err := cli.RegistryLogin(ctx, auth)
	if err != nil {
		Success(c, gin.H{
			"success": false,
			"message": "登录失败: " + err.Error(),
		})
		return
	}

	Success(c, gin.H{
		"success": true,
		"message": body.Status,
	})
}

// getRegistryAuthConfig 根据 registry_id 或内联凭据构建 AuthConfig
// 优先使用保存的 Registry 凭据，其次使用请求中的内联凭据
func getRegistryAuthConfig(registryID, serverAddress, username, password string) (*registry.AuthConfig, error) {
	if registryID != "" {
		reg, err := repository.GetRegistryByID(registryID)
		if err != nil {
			return nil, fmt.Errorf("获取 Registry 失败: %w", err)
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

// encodeRegistryAuth 将 AuthConfig 编码为 base64 字符串（用于 pull/push 请求头）
func encodeRegistryAuth(auth *registry.AuthConfig) string {
	if auth == nil {
		return ""
	}
	authBytes, _ := json.Marshal(auth)
	return base64.StdEncoding.EncodeToString(authBytes)
}

// buildRegistryAuthConfigs 构建 build 用的 AuthConfigs 映射（key 为 server address）
func buildRegistryAuthConfigs() (map[string]registry.AuthConfig, error) {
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
