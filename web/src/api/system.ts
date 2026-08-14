import request, { type ApiResponse } from './request'

// 单类资源的磁盘占用汇总
export interface ObjectUsage {
  count: number
  active: number
  size: number
  reclaimable: number
}

// 镜像占用明细
export interface ImageUsageItem {
  id: string
  repo_tags: string[] | null
  created: number
  size: number
  shared_size: number
  in_use: boolean
}

// 容器占用明细（可写层）
export interface ContainerUsageItem {
  id: string
  name: string
  image: string
  running: boolean
  size_rw: number
  size_root_fs: number
}

// 卷占用明细
export interface VolumeUsageItem {
  name: string
  driver: string
  size: number
  in_use: boolean
}

// 构建缓存占用明细
export interface BuildCacheUsageItem {
  id: string
  type: string
  description: string
  size: number
  in_use: boolean
  last_used_at: number
}

// docker system df 聚合结果（明细已按占用降序）
export interface DiskUsage {
  images: ObjectUsage
  containers: ObjectUsage
  volumes: ObjectUsage
  build_cache: ObjectUsage
  total_size: number
  image_items: ImageUsageItem[]
  container_items: ContainerUsageItem[]
  volume_items: VolumeUsageItem[]
  build_cache_items: BuildCacheUsageItem[]
}

// Docker 引擎信息摘要
export interface DockerEngineInfo {
  version: string
  api_version: string
  os: string
  arch: string
  kernel_version: string
  docker_root_dir: string
  driver: string
  ncpu: number
  mem_total: number
  containers: number
  containers_running: number
  containers_paused: number
  containers_stopped: number
  images: number
}

// 系统 API
export const systemApi = {
  // Docker 引擎信息
  info: (hostId: string) =>
    request.get<ApiResponse<DockerEngineInfo>>('/system/info', {
      params: { host_id: hostId },
    }),

  // 磁盘用量（docker system df）
  diskUsage: (hostId: string) =>
    request.get<ApiResponse<DiskUsage>>('/system/df', {
      params: { host_id: hostId },
    }),
}
