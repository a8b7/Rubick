package handler

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
	"rubick/internal/docker"
)

// GetDockerStatus 探测本地 Docker daemon 可用性（App 模式兜底引导用）。
//
// 轻量端点：走一次性临时 client 探测（ProbeLocalDaemon），不读写 ClientManager
// 连接缓存，探测失败不影响现有连接状态；超时 2s。探测失败属正常业务结果，
// 以 HTTP 200 + available:false 返回，并附带中文引导提示。
func GetDockerStatus(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	socket, err := docker.ProbeLocalDaemon(ctx)
	if err != nil {
		Success(c, gin.H{
			"available": false,
			"socket":    socket,
			"hint":      "未检测到 Docker 服务，请启动 Docker Desktop 或 OrbStack",
		})
		return
	}

	Success(c, gin.H{
		"available": true,
		"socket":    socket,
		"hint":      "",
	})
}
