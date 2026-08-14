package handler

import (
	"rubick/internal/docker"

	"github.com/gin-gonic/gin"
)

// GetSystemInfo 获取 Docker 引擎信息（版本/系统/资源）
func GetSystemInfo(c *gin.Context) {
	host, err := getHost(c.Query("host_id"))
	if err != nil {
		ServerError(c, "获取主机失败: "+err.Error())
		return
	}

	cli, err := getClient(c.Request.Context(), host)
	if err != nil {
		ServerError(c, "获取 Docker 客户端失败: "+err.Error())
		return
	}

	svc := docker.NewSystemService(cli)
	info, err := svc.Info(c.Request.Context())
	if err != nil {
		ServerError(c, "获取 Docker 信息失败: "+err.Error())
		return
	}

	Success(c, info)
}

// GetSystemDiskUsage 获取 Docker 磁盘用量（docker system df）
func GetSystemDiskUsage(c *gin.Context) {
	host, err := getHost(c.Query("host_id"))
	if err != nil {
		ServerError(c, "获取主机失败: "+err.Error())
		return
	}

	cli, err := getClient(c.Request.Context(), host)
	if err != nil {
		ServerError(c, "获取 Docker 客户端失败: "+err.Error())
		return
	}

	svc := docker.NewSystemService(cli)
	usage, err := svc.DiskUsage(c.Request.Context())
	if err != nil {
		ServerError(c, "获取磁盘用量失败: "+err.Error())
		return
	}

	Success(c, usage)
}
