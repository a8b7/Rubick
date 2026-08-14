package handler

import (
	"encoding/json"
	"io"
	"path/filepath"
	"strconv"
	"strings"

	"rubick/internal/docker"

	"github.com/gin-gonic/gin"
)

// ListImages 列出镜像
func ListImages(c *gin.Context) {
	hostID := c.Query("host_id")
	all := c.Query("all") == "true"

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

	svc := docker.NewImageService(cli)
	images, err := svc.List(c.Request.Context(), all)
	if err != nil {
		ServerError(c, "获取镜像列表失败: "+err.Error())
		return
	}

	Success(c, images)
}

// PullImage 拉取镜像（SSE 流式输出进度）
func PullImage(c *gin.Context) {
	var req struct {
		HostID     string `json:"host_id"`
		Image      string `json:"image" binding:"required"`
		RegistryID string `json:"registry_id"`
		Registry   string `json:"registry"`
		Username   string `json:"username"`
		Password   string `json:"password"`
		Platform   string `json:"platform"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, "无效的请求参数: "+err.Error())
		return
	}

	host, err := getHost(req.HostID)
	if err != nil {
		ServerError(c, "获取主机失败: "+err.Error())
		return
	}

	cli, err := getClient(c.Request.Context(), host)
	if err != nil {
		ServerError(c, "获取 Docker 客户端失败: "+err.Error())
		return
	}

	auth, err := getRegistryAuthConfig(req.RegistryID, req.Registry, req.Username, req.Password)
	if err != nil {
		ServerError(c, "获取 Registry 凭据失败: "+err.Error())
		return
	}

	opts := docker.PullOptions{
		Image:    req.Image,
		Platform: req.Platform,
	}
	if auth != nil {
		opts.Username = auth.Username
		opts.Password = auth.Password
		opts.Registry = auth.ServerAddress
	}

	svc := docker.NewImageService(cli)
	reader, err := svc.Pull(c.Request.Context(), opts)
	if err != nil {
		ServerError(c, "拉取镜像失败: "+err.Error())
		return
	}

	streamDockerOutput(c, reader)
}

// GetImage 获取镜像详情（inspect）
func GetImage(c *gin.Context) {
	imageID := c.Param("id")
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

	svc := docker.NewImageService(cli)
	inspect, err := svc.GetInfo(c.Request.Context(), imageID)
	if err != nil {
		NotFound(c, "镜像不存在: "+err.Error())
		return
	}

	Success(c, inspect)
}

// RemoveImage 删除镜像
func RemoveImage(c *gin.Context) {
	imageID := c.Param("id")
	hostID := c.Query("host_id")
	force := c.Query("force") == "true"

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

	svc := docker.NewImageService(cli)
	resp, err := svc.Remove(c.Request.Context(), imageID, force)
	if err != nil {
		ServerError(c, "删除镜像失败: "+err.Error())
		return
	}

	SuccessWithMessage(c, "镜像删除成功", resp)
}

// TagImage 标记镜像
func TagImage(c *gin.Context) {
	imageID := c.Param("id")
	hostID := c.Query("host_id")

	var req struct {
		Repo string `json:"repo" binding:"required"`
		Tag  string `json:"tag"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, "无效的请求参数: "+err.Error())
		return
	}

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

	svc := docker.NewImageService(cli)
	if err := svc.Tag(c.Request.Context(), imageID, req.Repo, req.Tag); err != nil {
		ServerError(c, "标记镜像失败: "+err.Error())
		return
	}

	SuccessWithMessage(c, "镜像标记成功", nil)
}

// SearchImages 搜索镜像
func SearchImages(c *gin.Context) {
	hostID := c.Query("host_id")
	term := c.Query("term")
	limit := c.DefaultQuery("limit", "25")

	if term == "" {
		BadRequest(c, "搜索关键词不能为空")
		return
	}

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

	svc := docker.NewImageService(cli)
	results, err := svc.Search(c.Request.Context(), docker.SearchOptions{
		Term:  term,
		Limit: atoiSafe(limit, 25),
	})
	if err != nil {
		ServerError(c, "搜索镜像失败: "+err.Error())
		return
	}

	Success(c, results)
}

// BuildImage 构建镜像（multipart: dockerfile_content 或 context 文件，SSE 流式输出）
func BuildImage(c *gin.Context) {
	hostID := c.PostForm("host_id")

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

	// 解析构建选项
	var opts docker.BuildOptions
	optionsJSON := c.PostForm("options")
	if optionsJSON != "" {
		if err := json.Unmarshal([]byte(optionsJSON), &opts); err != nil {
			BadRequest(c, "无效的构建选项: "+err.Error())
			return
		}
	}

	// 构建上下文：优先使用上传的 context 文件，否则使用 Dockerfile 内容
	var contextReader io.ReadCloser

	file, err := c.FormFile("context")
	if err == nil && file != nil {
		src, err := file.Open()
		if err != nil {
			ServerError(c, "打开构建上下文失败: "+err.Error())
			return
		}

		ext := strings.ToLower(filepath.Ext(file.Filename))
		switch ext {
		case ".zip":
			contextReader, err = docker.ZipToTar(src)
			src.Close()
			if err != nil {
				ServerError(c, "转换构建上下文失败: "+err.Error())
				return
			}
		default:
			// tar / tar.gz / 其他均直接透传
			contextReader = src
		}
		defer contextReader.Close()
	} else {
		dockerfileContent := c.PostForm("dockerfile_content")
		if strings.TrimSpace(dockerfileContent) == "" {
			BadRequest(c, "请提供 Dockerfile 内容或上传构建上下文")
			return
		}
		dockerfileName := opts.Dockerfile
		if dockerfileName == "" {
			dockerfileName = "Dockerfile"
		}
		contextReader, err = docker.NewDockerfileContext(dockerfileContent, dockerfileName)
		if err != nil {
			BadRequest(c, "生成构建上下文失败: "+err.Error())
			return
		}
		defer contextReader.Close()
	}

	// 附加已保存 Registry 的凭据（用于拉取私有基础镜像）
	authConfigs, err := buildRegistryAuthConfigs()
	if err != nil {
		ServerError(c, "获取 Registry 凭据失败: "+err.Error())
		return
	}
	opts.AuthConfigs = authConfigs

	svc := docker.NewImageService(cli)
	output, err := svc.Build(c.Request.Context(), contextReader, opts)
	if err != nil {
		ServerError(c, "构建镜像失败: "+err.Error())
		return
	}

	streamDockerOutput(c, output)
}

// PushImage 推送镜像（SSE 流式输出进度）
func PushImage(c *gin.Context) {
	var req struct {
		HostID     string `json:"host_id"`
		ImageRef   string `json:"image_ref" binding:"required"` // 完整镜像引用，如 ghcr.io/org/app:v1
		RegistryID string `json:"registry_id"`
		Registry   string `json:"registry"`
		Username   string `json:"username"`
		Password   string `json:"password"`
		All        bool   `json:"all"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, "无效的请求参数: "+err.Error())
		return
	}

	host, err := getHost(req.HostID)
	if err != nil {
		ServerError(c, "获取主机失败: "+err.Error())
		return
	}

	cli, err := getClient(c.Request.Context(), host)
	if err != nil {
		ServerError(c, "获取 Docker 客户端失败: "+err.Error())
		return
	}

	auth, err := getRegistryAuthConfig(req.RegistryID, req.Registry, req.Username, req.Password)
	if err != nil {
		ServerError(c, "获取 Registry 凭据失败: "+err.Error())
		return
	}

	svc := docker.NewImageService(cli)
	output, err := svc.Push(c.Request.Context(), req.ImageRef, docker.PushOptions{
		RegistryAuth: encodeRegistryAuth(auth),
		All:          req.All,
	})
	if err != nil {
		ServerError(c, "推送镜像失败: "+err.Error())
		return
	}

	streamDockerOutput(c, output)
}

// GetImageHistory 获取镜像历史（docker history）
func GetImageHistory(c *gin.Context) {
	imageID := c.Param("id")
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

	svc := docker.NewImageService(cli)
	history, err := svc.History(c.Request.Context(), imageID)
	if err != nil {
		ServerError(c, "获取镜像历史失败: "+err.Error())
		return
	}

	Success(c, history)
}

// GetImageLayers 获取镜像分层信息
func GetImageLayers(c *gin.Context) {
	imageID := c.Param("id")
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

	svc := docker.NewImageService(cli)
	layers, err := svc.Layers(c.Request.Context(), imageID)
	if err != nil {
		ServerError(c, "获取镜像分层失败: "+err.Error())
		return
	}

	Success(c, layers)
}

// atoiSafe 安全解析整数，失败时返回默认值
func atoiSafe(s string, def int) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return n
}
