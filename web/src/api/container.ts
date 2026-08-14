import request, { type ApiResponse } from './request'

// 容器类型
export interface Container {
  id: string
  name: string
  image: string
  state: string
  status: string
  created: number
  ports: PortMapping[]
  labels: Record<string, string>
  mounts: MountInfo[]
  networks: NetworkInfo[]
  env?: string[]
  restart_policy?: { name: string; maximum_retry_count: number }
  memory?: number
  nano_cpus?: number
  port_bindings?: Record<string, string>
}

// 挂载信息
export interface MountInfo {
  type: string
  source: string
  destination: string
  mode: string
  rw: boolean
}

// 网络信息
export interface NetworkInfo {
  name: string
  network_id: string
  ip_address: string
  mac_address: string
  gateway: string
}

// 端口映射
export interface PortMapping {
  ip: string
  private_port: number
  public_port: number
  type: string
}

// 创建容器请求
export interface CreateContainerRequest {
  name: string
  image: string
  host_id: string
  ports?: PortMapping[]
  env?: string[]
  volumes?: VolumeBinding[]
  command?: string[]
  labels?: Record<string, string>
}

// 卷绑定
export interface VolumeBinding {
  source: string
  target: string
  mode: string
}

// 容器内文件
export interface ContainerFile {
  name: string
  path: string
  is_dir: boolean
  is_symlink?: boolean
  size: number
  mode: string
  mod_time: number
  link_target?: string
}

// 更新容器配置（无需重建）
export interface UpdateContainerRequest {
  memory?: number
  memory_swap?: number
  cpu_shares?: number
  cpu_period?: number
  cpu_quota?: number
  cpuset_cpus?: string
  cpuset_mems?: string
  nano_cpus?: number
  blkio_weight?: number
  restart_policy?: string
  restart_max_count?: number
}

// 重建容器请求
export interface RecreateContainerRequest {
  env?: string[]
  ports?: Record<string, string>
  restart?: string
  memory?: number
  nano_cpus?: number
  start_after?: boolean
}

// 批量操作结果
export interface BatchResult {
  id: string
  success: boolean
  error?: string
}

// 容器 API
export const containerApi = {
  // 获取容器列表
  list: (hostId: string, all = true) =>
    request.get<ApiResponse<Container[]>>('/containers', {
      params: { host_id: hostId, all },
    }),

  // 获取容器详情
  get: (hostId: string, id: string) =>
    request.get<ApiResponse<Container>>(`/containers/${id}`, {
      params: { host_id: hostId },
    }),

  // 创建容器
  create: (data: CreateContainerRequest) =>
    request.post<ApiResponse<{ id: string; warnings: string[] }>>('/containers', data),

  // 启动容器
  start: (hostId: string, id: string) =>
    request.post<ApiResponse<void>>(`/containers/${id}/start`, null, {
      params: { host_id: hostId },
    }),

  // 停止容器
  stop: (hostId: string, id: string, timeout?: number) =>
    request.post<ApiResponse<void>>(`/containers/${id}/stop`, { timeout }, {
      params: { host_id: hostId },
    }),

  // 重启容器
  restart: (hostId: string, id: string, timeout?: number) =>
    request.post<ApiResponse<void>>(`/containers/${id}/restart`, { timeout }, {
      params: { host_id: hostId },
    }),

  // 暂停容器
  pause: (hostId: string, id: string) =>
    request.post<ApiResponse<void>>(`/containers/${id}/pause`, null, {
      params: { host_id: hostId },
    }),

  // 恢复容器
  unpause: (hostId: string, id: string) =>
    request.post<ApiResponse<void>>(`/containers/${id}/unpause`, null, {
      params: { host_id: hostId },
    }),

  // 重命名容器
  rename: (hostId: string, id: string, name: string) =>
    request.post<ApiResponse<void>>(`/containers/${id}/rename`, { name }, {
      params: { host_id: hostId },
    }),

  // 更新容器配置（重启策略、资源限制）
  update: (hostId: string, id: string, data: UpdateContainerRequest) =>
    request.post<ApiResponse<void>>(`/containers/${id}/update`, data, {
      params: { host_id: hostId },
    }),

  // 重建容器（修改环境变量、端口映射等）
  recreate: (hostId: string, id: string, data: RecreateContainerRequest) =>
    request.post<ApiResponse<{ id: string }>>(`/containers/${id}/recreate`, data, {
      params: { host_id: hostId },
    }),

  // 批量操作
  batch: (hostId: string, action: string, ids: string[], force = false) =>
    request.post<ApiResponse<BatchResult[]>>('/containers/batch', {
      host_id: hostId,
      action,
      ids,
      force,
    }),

  // 删除容器
  remove: (hostId: string, id: string, force = false, removeVolumes = false, removeImage = false) =>
    request.delete<ApiResponse<void>>(`/containers/${id}`, {
      params: { host_id: hostId, force, remove_volumes: removeVolumes, remove_image: removeImage },
    }),

  // 获取容器日志
  logs: (hostId: string, id: string, params: { tail?: number; follow?: boolean }) =>
    request.get<string>(`/containers/${id}/logs`, {
      params: { host_id: hostId, ...params },
    }),

  // 获取容器统计
  stats: (hostId: string, id: string) =>
    request.get<ApiResponse<ContainerStats>>(`/containers/${id}/stats`, {
      params: { host_id: hostId },
    }),

  // 创建 exec 实例
  createExec: (hostId: string, id: string, data: ExecCreateRequest) =>
    request.post<ApiResponse<{ id: string }>>(`/containers/${id}/exec`, data, {
      params: { host_id: hostId },
    }),

  // 列出容器内目录
  listFiles: (hostId: string, id: string, path: string = '/') =>
    request.get<ApiResponse<{ path: string; files: ContainerFile[] }>>(`/containers/${id}/files`, {
      params: { host_id: hostId, path },
    }),

  // 下载容器内文件/目录（返回 blob）
  downloadFile: async (hostId: string, id: string, path: string) => {
    const res = await request.get<Blob>(`/containers/${id}/files/download`, {
      params: { host_id: hostId, path },
      responseType: 'blob',
    })
    return res.data
  },

  // 上传文件到容器目录
  uploadFiles: (hostId: string, id: string, targetPath: string, files: FileList) => {
    const formData = new FormData()
    formData.append('host_id', hostId)
    formData.append('target_path', targetPath)
    for (let i = 0; i < files.length; i++) {
      const file = files[i]
      if (file) {
        formData.append('files', file)
      }
    }
    return request.post<ApiResponse<{ path: string; uploaded: string[]; count: number }>>(
      `/containers/${id}/files/upload`,
      formData,
      { headers: { 'Content-Type': 'multipart/form-data' } }
    )
  },
}

// Exec 创建请求
export interface ExecCreateRequest {
  cmd?: string[]
  user?: string
  tty?: boolean
  stdin?: boolean
  stdout?: boolean
  stderr?: boolean
}

// 容器统计（CPU/内存为瞬时值，网络/块IO为累计值）
export interface ContainerStats {
  cpu_percent: number
  memory_usage: number
  memory_limit: number
  memory_percent: number
  network_rx: number
  network_tx: number
  block_read: number
  block_write: number
  pids: number
  online_cpus: number
}
