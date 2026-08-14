package docker

import (
	"context"
	"fmt"
	"sort"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/client"
)

// SystemService 系统信息服务（docker info / docker system df）
type SystemService struct {
	client *client.Client
}

// NewSystemService 创建系统信息服务
func NewSystemService(cli *client.Client) *SystemService {
	return &SystemService{client: cli}
}

// ObjectUsage 单类资源的磁盘占用汇总
type ObjectUsage struct {
	Count       int   `json:"count"`       // 对象总数
	Active      int   `json:"active"`      // 使用中（被引用的镜像/运行中的容器/被挂载的卷等）
	Size        int64 `json:"size"`        // 占用字节数
	Reclaimable int64 `json:"reclaimable"` // 可回收字节数（未使用对象）
}

// ImageUsageItem 镜像占用明细
type ImageUsageItem struct {
	ID         string   `json:"id"`
	RepoTags   []string `json:"repo_tags"`
	Created    int64    `json:"created"`
	Size       int64    `json:"size"`
	SharedSize int64    `json:"shared_size"`
	InUse      bool     `json:"in_use"`
}

// ContainerUsageItem 容器占用明细（可写层）
type ContainerUsageItem struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Image      string `json:"image"`
	Running    bool   `json:"running"`
	SizeRw     int64  `json:"size_rw"`
	SizeRootFs int64  `json:"size_root_fs"`
}

// VolumeUsageItem 卷占用明细
type VolumeUsageItem struct {
	Name   string `json:"name"`
	Driver string `json:"driver"`
	Size   int64  `json:"size"`
	InUse  bool   `json:"in_use"`
}

// BuildCacheUsageItem 构建缓存占用明细
type BuildCacheUsageItem struct {
	ID          string `json:"id"`
	Type        string `json:"type"`
	Description string `json:"description"`
	Size        int64  `json:"size"`
	InUse       bool   `json:"in_use"`
	LastUsedAt  int64  `json:"last_used_at"` // Unix 毫秒，0 表示未知
}

// DiskUsageInfo docker system df 聚合结果
type DiskUsageInfo struct {
	Images     ObjectUsage `json:"images"`
	Containers ObjectUsage `json:"containers"`
	Volumes    ObjectUsage `json:"volumes"`
	BuildCache ObjectUsage `json:"build_cache"`
	TotalSize  int64       `json:"total_size"`

	// 按对象明细（已按占用从大到小排序）
	ImageItems      []ImageUsageItem      `json:"image_items"`
	ContainerItems  []ContainerUsageItem  `json:"container_items"`
	VolumeItems     []VolumeUsageItem     `json:"volume_items"`
	BuildCacheItems []BuildCacheUsageItem `json:"build_cache_items"`
}

// DiskUsage 获取 Docker 磁盘用量（docker system df）
func (s *SystemService) DiskUsage(ctx context.Context) (*DiskUsageInfo, error) {
	du, err := s.client.DiskUsage(ctx, types.DiskUsageOptions{})
	if err != nil {
		return nil, fmt.Errorf("获取磁盘用量失败: %w", err)
	}

	info := &DiskUsageInfo{
		ImageItems:      make([]ImageUsageItem, 0, len(du.Images)),
		ContainerItems:  make([]ContainerUsageItem, 0, len(du.Containers)),
		VolumeItems:     make([]VolumeUsageItem, 0, len(du.Volumes)),
		BuildCacheItems: make([]BuildCacheUsageItem, 0, len(du.BuildCache)),
	}

	// 镜像：Containers > 0 表示被至少一个容器引用
	for _, img := range du.Images {
		inUse := img.Containers > 0
		info.ImageItems = append(info.ImageItems, ImageUsageItem{
			ID:         img.ID,
			RepoTags:   img.RepoTags,
			Created:    img.Created,
			Size:       img.Size,
			SharedSize: img.SharedSize,
			InUse:      inUse,
		})
		info.Images.Count++
		info.Images.Size += img.Size
		if inUse {
			info.Images.Active++
		} else {
			info.Images.Reclaimable += img.Size
		}
	}

	// 容器：占用为可写层大小，已停止的容器可回收
	for _, c := range du.Containers {
		sizeRw := c.SizeRw
		sizeRootFs := c.SizeRootFs
		running := c.State == "running"
		info.ContainerItems = append(info.ContainerItems, ContainerUsageItem{
			ID:         c.ID,
			Name:       getContainerName(c.Names),
			Image:      c.Image,
			Running:    running,
			SizeRw:     sizeRw,
			SizeRootFs: sizeRootFs,
		})
		info.Containers.Count++
		info.Containers.Size += sizeRw
		if running {
			info.Containers.Active++
		} else {
			info.Containers.Reclaimable += sizeRw
		}
	}

	// 卷：RefCount > 0 表示被容器挂载
	for _, v := range du.Volumes {
		var size int64
		inUse := false
		if v.UsageData != nil {
			size = v.UsageData.Size
			inUse = v.UsageData.RefCount > 0
		}
		info.VolumeItems = append(info.VolumeItems, VolumeUsageItem{
			Name:   v.Name,
			Driver: v.Driver,
			Size:   size,
			InUse:  inUse,
		})
		info.Volumes.Count++
		info.Volumes.Size += size
		if inUse {
			info.Volumes.Active++
		} else {
			info.Volumes.Reclaimable += size
		}
	}

	// 构建缓存：未被引用的记录可回收
	for _, b := range du.BuildCache {
		var lastUsed int64
		if b.LastUsedAt != nil {
			lastUsed = b.LastUsedAt.UnixMilli()
		}
		info.BuildCacheItems = append(info.BuildCacheItems, BuildCacheUsageItem{
			ID:          b.ID,
			Type:        b.Type,
			Description: b.Description,
			Size:        b.Size,
			InUse:       b.InUse,
			LastUsedAt:  lastUsed,
		})
		info.BuildCache.Count++
		info.BuildCache.Size += b.Size
		if b.InUse {
			info.BuildCache.Active++
		} else {
			info.BuildCache.Reclaimable += b.Size
		}
	}

	// 明细按占用从大到小排序，方便前端直接展示占用大户
	sort.Slice(info.ImageItems, func(i, j int) bool { return info.ImageItems[i].Size > info.ImageItems[j].Size })
	sort.Slice(info.ContainerItems, func(i, j int) bool { return info.ContainerItems[i].SizeRw > info.ContainerItems[j].SizeRw })
	sort.Slice(info.VolumeItems, func(i, j int) bool { return info.VolumeItems[i].Size > info.VolumeItems[j].Size })
	sort.Slice(info.BuildCacheItems, func(i, j int) bool { return info.BuildCacheItems[i].Size > info.BuildCacheItems[j].Size })

	info.TotalSize = info.Images.Size + info.Containers.Size + info.Volumes.Size + info.BuildCache.Size
	return info, nil
}

// DockerEngineInfo Docker 引擎信息摘要（docker info + docker version）
type DockerEngineInfo struct {
	Version           string `json:"version"`
	APIVersion        string `json:"api_version"`
	Os                string `json:"os"`
	Arch              string `json:"arch"`
	KernelVersion     string `json:"kernel_version"`
	DockerRootDir     string `json:"docker_root_dir"`
	Driver            string `json:"driver"`
	NCPU              int    `json:"ncpu"`
	MemTotal          int64  `json:"mem_total"`
	Containers        int    `json:"containers"`
	ContainersRunning int    `json:"containers_running"`
	ContainersPaused  int    `json:"containers_paused"`
	ContainersStopped int    `json:"containers_stopped"`
	Images            int    `json:"images"`
}

// Info 获取 Docker 引擎信息（/info 与 /version 合并）
func (s *SystemService) Info(ctx context.Context) (*DockerEngineInfo, error) {
	i, err := s.client.Info(ctx)
	if err != nil {
		return nil, fmt.Errorf("获取 Docker 信息失败: %w", err)
	}

	info := &DockerEngineInfo{
		Os:                i.OperatingSystem,
		Arch:              i.Architecture,
		KernelVersion:     i.KernelVersion,
		DockerRootDir:     i.DockerRootDir,
		Driver:            i.Driver,
		NCPU:              i.NCPU,
		MemTotal:          i.MemTotal,
		Containers:        i.Containers,
		ContainersRunning: i.ContainersRunning,
		ContainersPaused:  i.ContainersPaused,
		ContainersStopped: i.ContainersStopped,
		Images:            i.Images,
		Version:           i.ServerVersion,
	}

	// API 版本来自 /version（/info 不提供）
	if v, err := s.client.ServerVersion(ctx); err == nil {
		info.APIVersion = v.APIVersion
	}

	return info, nil
}
