package handler

import (
	"context"
	"fmt"
	"io"

	"rubick/internal/docker"
	"rubick/internal/model"
	"rubick/internal/repository"

	containerTypes "github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
	"github.com/gin-gonic/gin"
)

// ListContainers 列出容器
func ListContainers(c *gin.Context) {
	hostID := c.Query("host_id")
	all := c.Query("all") == "true"

	// 获取主机
	host, err := getHost(hostID)
	if err != nil {
		ServerError(c, "获取主机失败: "+err.Error())
		return
	}

	// 获取 Docker 客户端
	cli, err := getClient(c.Request.Context(), host)
	if err != nil {
		ServerError(c, "获取 Docker 客户端失败: "+err.Error())
		return
	}

	svc := docker.NewContainerService(cli)
	containers, err := svc.List(c.Request.Context(), all)
	if err != nil {
		ServerError(c, "获取容器列表失败: "+err.Error())
		return
	}

	Success(c, containers)
}

// CreateContainer 创建容器
func CreateContainer(c *gin.Context) {
	hostID := c.Query("host_id")

	var req docker.CreateContainerOptions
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

	svc := docker.NewContainerService(cli)
	resp, err := svc.Create(c.Request.Context(), req)
	if err != nil {
		ServerError(c, "创建容器失败: "+err.Error())
		return
	}

	Success(c, gin.H{
		"id":       resp.ID,
		"warnings": resp.Warnings,
	})
}

// GetContainer 获取容器详情
func GetContainer(c *gin.Context) {
	containerID := c.Param("id")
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

	svc := docker.NewContainerService(cli)
	inspect, err := svc.Get(c.Request.Context(), containerID)
	if err != nil {
		NotFound(c, "容器不存在: "+err.Error())
		return
	}

	Success(c, inspect)
}

// StartContainer 启动容器
func StartContainer(c *gin.Context) {
	containerID := c.Param("id")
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

	svc := docker.NewContainerService(cli)
	if err := svc.Start(c.Request.Context(), containerID); err != nil {
		ServerError(c, "启动容器失败: "+err.Error())
		return
	}

	SuccessWithMessage(c, "容器启动成功", nil)
}

// StopContainer 停止容器
func StopContainer(c *gin.Context) {
	containerID := c.Param("id")
	hostID := c.Query("host_id")

	var req struct {
		Timeout int `json:"timeout"`
	}
	c.ShouldBindJSON(&req)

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

	svc := docker.NewContainerService(cli)
	timeout := req.Timeout
	if timeout == 0 {
		timeout = 10
	}
	if err := svc.Stop(c.Request.Context(), containerID, &timeout); err != nil {
		ServerError(c, "停止容器失败: "+err.Error())
		return
	}

	SuccessWithMessage(c, "容器停止成功", nil)
}

// RestartContainer 重启容器
func RestartContainer(c *gin.Context) {
	containerID := c.Param("id")
	hostID := c.Query("host_id")

	var req struct {
		Timeout int `json:"timeout"`
	}
	c.ShouldBindJSON(&req)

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

	svc := docker.NewContainerService(cli)
	timeout := req.Timeout
	if timeout == 0 {
		timeout = 10
	}
	if err := svc.Restart(c.Request.Context(), containerID, &timeout); err != nil {
		ServerError(c, "重启容器失败: "+err.Error())
		return
	}

	SuccessWithMessage(c, "容器重启成功", nil)
}

// RemoveContainer 删除容器
func RemoveContainer(c *gin.Context) {
	containerID := c.Param("id")
	hostID := c.Query("host_id")
	force := c.Query("force") == "true"
	volumes := c.Query("volumes") == "true"
	removeImage := c.Query("remove_image") == "true"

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

	svc := docker.NewContainerService(cli)

	// 如果需要删除镜像，先获取容器的镜像信息
	var imageID string
	if removeImage {
		imageID, err = svc.GetImageID(c.Request.Context(), containerID)
		if err != nil {
			ServerError(c, "获取容器镜像信息失败: "+err.Error())
			return
		}
	}

	// 删除容器
	if err := svc.Remove(c.Request.Context(), containerID, force, volumes); err != nil {
		ServerError(c, "删除容器失败: "+err.Error())
		return
	}

	// 删除镜像
	if removeImage && imageID != "" {
		imageSvc := docker.NewImageService(cli)
		if _, err := imageSvc.Remove(c.Request.Context(), imageID, true); err != nil {
			SuccessWithMessage(c, "容器已删除，但删除镜像失败: "+err.Error(), nil)
			return
		}
	}

	SuccessWithMessage(c, "容器删除成功", nil)
}

// GetContainerLogs 获取容器日志
func GetContainerLogs(c *gin.Context) {
	containerID := c.Param("id")
	hostID := c.Query("host_id")

	tail := c.DefaultQuery("tail", "100")
	follow := c.Query("follow") == "true"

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

	svc := docker.NewContainerService(cli)
	reader, err := svc.Logs(c.Request.Context(), containerID, containerTypes.LogsOptions{
		ShowStdout: true,
		ShowStderr: true,
		Follow:     follow,
		Tail:       tail,
	})
	if err != nil {
		ServerError(c, "获取容器日志失败: "+err.Error())
		return
	}
	defer reader.Close()

	// 读取日志（剥离 Docker 流的 8 字节帧头）
	logs, err := io.ReadAll(docker.DemuxLogs(reader))
	if err != nil {
		ServerError(c, "读取日志失败: "+err.Error())
		return
	}

	Success(c, gin.H{
		"logs": string(logs),
	})
}

// GetContainerStats 获取容器资源统计
func GetContainerStats(c *gin.Context) {
	containerID := c.Param("id")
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

	svc := docker.NewContainerService(cli)
	stats, err := svc.Stats(c.Request.Context(), containerID)
	if err != nil {
		ServerError(c, "获取容器统计失败: "+err.Error())
		return
	}

	Success(c, stats)
}

// ExecContainer 在容器中执行命令
func ExecContainer(c *gin.Context) {
	containerID := c.Param("id")
	hostID := c.Query("host_id")

	var req struct {
		Cmd     []string `json:"cmd" binding:"required"`
		User    string   `json:"user"`
		WorkDir string   `json:"work_dir"`
		Tty     bool     `json:"tty"`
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

	svc := docker.NewContainerService(cli)
	resp, err := svc.ExecCreate(c.Request.Context(), containerID, req.Cmd, req.User)
	if err != nil {
		ServerError(c, "创建执行命令失败: "+err.Error())
		return
	}

	Success(c, gin.H{
		"id": resp.ID,
	})
}

// getHost 获取主机配置
func getHost(hostID string) (*model.Host, error) {
	if hostID == "" {
		return repository.GetDefaultHost()
	}
	return repository.GetHostByID(hostID)
}

// getClient 获取 Docker 客户端
func getClient(ctx context.Context, host *model.Host) (*client.Client, error) {
	conn, err := docker.GetManager().GetClient(ctx, host)
	if err != nil {
		return nil, err
	}

	// 通过 Connection 接口的 Connect 方法获取客户端
	return conn.Connect(ctx)
}

// PauseContainer 暂停容器
func PauseContainer(c *gin.Context) {
	containerID := c.Param("id")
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

	svc := docker.NewContainerService(cli)
	if err := svc.Pause(c.Request.Context(), containerID); err != nil {
		ServerError(c, err.Error())
		return
	}

	SuccessWithMessage(c, "容器已暂停", nil)
}

// UnpauseContainer 恢复容器
func UnpauseContainer(c *gin.Context) {
	containerID := c.Param("id")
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

	svc := docker.NewContainerService(cli)
	if err := svc.Unpause(c.Request.Context(), containerID); err != nil {
		ServerError(c, err.Error())
		return
	}

	SuccessWithMessage(c, "容器已恢复", nil)
}

// RenameContainer 重命名容器
func RenameContainer(c *gin.Context) {
	containerID := c.Param("id")
	hostID := c.Query("host_id")

	var req struct {
		Name string `json:"name" binding:"required"`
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

	svc := docker.NewContainerService(cli)
	if err := svc.Rename(c.Request.Context(), containerID, req.Name); err != nil {
		ServerError(c, err.Error())
		return
	}

	SuccessWithMessage(c, "容器重命名成功", nil)
}

// UpdateContainer 更新容器配置（重启策略、资源限制，无需重建）
func UpdateContainer(c *gin.Context) {
	containerID := c.Param("id")
	hostID := c.Query("host_id")

	var req docker.UpdateOptions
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

	svc := docker.NewContainerService(cli)
	if _, err := svc.Update(c.Request.Context(), containerID, req); err != nil {
		ServerError(c, err.Error())
		return
	}

	SuccessWithMessage(c, "容器配置已更新", nil)
}

// RecreateContainer 重建容器（修改环境变量、端口映射等不可热更新配置）
func RecreateContainer(c *gin.Context) {
	containerID := c.Param("id")
	hostID := c.Query("host_id")

	var req docker.RecreateOptions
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

	svc := docker.NewContainerService(cli)
	newID, err := svc.Recreate(c.Request.Context(), containerID, req)
	if err != nil {
		ServerError(c, err.Error())
		return
	}

	SuccessWithMessage(c, "容器已重建", gin.H{
		"id": newID,
	})
}

// BatchContainerOps 批量操作容器
func BatchContainerOps(c *gin.Context) {
	hostID := c.Query("host_id")

	var req struct {
		Action string   `json:"action" binding:"required"` // start, stop, restart, remove, pause, unpause
		IDs    []string `json:"ids" binding:"required"`
		Force  bool     `json:"force"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, "无效的请求参数: "+err.Error())
		return
	}

	switch req.Action {
	case "start", "stop", "restart", "remove", "pause", "unpause":
	default:
		BadRequest(c, "不支持的操作: "+req.Action)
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

	svc := docker.NewContainerService(cli)

	results := make([]gin.H, 0, len(req.IDs))
	for _, id := range req.IDs {
		var opErr error
		switch req.Action {
		case "start":
			opErr = svc.Start(c.Request.Context(), id)
		case "stop":
			t := 10
			opErr = svc.Stop(c.Request.Context(), id, &t)
		case "restart":
			t := 10
			opErr = svc.Restart(c.Request.Context(), id, &t)
		case "remove":
			opErr = svc.Remove(c.Request.Context(), id, req.Force, false)
		case "pause":
			opErr = svc.Pause(c.Request.Context(), id)
		case "unpause":
			opErr = svc.Unpause(c.Request.Context(), id)
		}

		result := gin.H{"id": id, "success": opErr == nil}
		if opErr != nil {
			result["error"] = opErr.Error()
		}
		results = append(results, result)
	}

	SuccessWithMessage(c, "批量操作完成", results)
}

// ListContainerFiles 列出容器内目录
func ListContainerFiles(c *gin.Context) {
	containerID := c.Param("id")
	hostID := c.Query("host_id")
	path := c.Query("path")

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

	svc := docker.NewContainerService(cli)
	files, err := svc.ListFiles(c.Request.Context(), containerID, path)
	if err != nil {
		ServerError(c, err.Error())
		return
	}

	Success(c, gin.H{
		"path":  path,
		"files": files,
	})
}

// DownloadContainerFile 下载容器内文件/目录
func DownloadContainerFile(c *gin.Context) {
	containerID := c.Param("id")
	hostID := c.Query("host_id")
	path := c.Query("path")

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

	svc := docker.NewContainerService(cli)
	dl, err := svc.Download(c.Request.Context(), containerID, path)
	if err != nil {
		ServerError(c, err.Error())
		return
	}

	contentType := "application/octet-stream"
	if dl.IsDir {
		contentType = "application/x-tar"
	}

	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%q", dl.Filename))
	c.Header("Content-Type", contentType)
	c.Data(200, contentType, dl.Content)
}

// UploadContainerFiles 上传文件到容器目录（docker cp 进）
func UploadContainerFiles(c *gin.Context) {
	containerID := c.Param("id")
	hostID := c.PostForm("host_id")
	targetPath := c.PostForm("target_path")

	if targetPath == "" {
		BadRequest(c, "target_path 参数不能为空")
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

	form, err := c.MultipartForm()
	if err != nil {
		BadRequest(c, "解析表单失败: "+err.Error())
		return
	}

	files := form.File["files"]
	if len(files) == 0 {
		BadRequest(c, "没有上传文件")
		return
	}

	// 将上传文件构建为 tar
	items := make([]docker.UploadFileItem, 0, len(files))
	for _, f := range files {
		src, err := f.Open()
		if err != nil {
			ServerError(c, "打开上传文件失败: "+err.Error())
			return
		}
		content, err := io.ReadAll(src)
		src.Close()
		if err != nil {
			ServerError(c, "读取上传文件失败: "+err.Error())
			return
		}
		items = append(items, docker.UploadFileItem{
			Name:    f.Filename,
			Content: content,
		})
	}

	tarReader, err := docker.BuildUploadTar(items)
	if err != nil {
		ServerError(c, "构建上传包失败: "+err.Error())
		return
	}

	svc := docker.NewContainerService(cli)
	if err := svc.CopyTo(c.Request.Context(), containerID, targetPath, tarReader); err != nil {
		ServerError(c, err.Error())
		return
	}

	uploaded := make([]string, 0, len(items))
	for _, item := range items {
		uploaded = append(uploaded, item.Name)
	}

	SuccessWithMessage(c, "文件上传成功", gin.H{
		"path":     targetPath,
		"uploaded": uploaded,
		"count":    len(uploaded),
	})
}
