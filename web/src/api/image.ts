import request, { type ApiResponse } from './request'
import { streamSSE } from '@/utils/stream'

// 镜像类型
export interface Image {
  id: string
  repo_tags: string[]
  size: number
  created: number
  labels: Record<string, string>
}

// 镜像搜索结果
export interface SearchResult {
  name: string
  description: string
  is_official: boolean
  stars: number
}

// 镜像历史条目
export interface ImageHistoryItem {
  Id: string
  Created: number
  CreatedBy: string
  Size: number
  Comment: string
  Tags: string[]
}

// 镜像分层
export interface ImageLayer {
  id: string
  size: number // -1 表示未知
  created_by: string
  created: number
  comment: string
}

// 拉取镜像请求
export interface PullImageRequest {
  host_id: string
  image: string
  registry_id?: string
  registry?: string
  username?: string
  password?: string
  platform?: string
}

// 推送镜像请求
export interface PushImageRequest {
  host_id: string
  image_ref: string
  registry_id?: string
  registry?: string
  username?: string
  password?: string
  all?: boolean
}

// 构建镜像选项
export interface BuildImageOptions {
  tags?: string[]
  dockerfile?: string
  build_args?: Record<string, string>
  no_cache?: boolean
  pull?: boolean
  target?: string
  platform?: string
  labels?: Record<string, string>
}

// 镜像 API
export const imageApi = {
  // 获取镜像列表
  list: (hostId: string) =>
    request.get<ApiResponse<Image[]>>('/images', {
      params: { host_id: hostId },
    }),

  // 获取镜像详情
  get: (hostId: string, id: string) =>
    request.get<ApiResponse<Image>>(`/images/${id}`, {
      params: { host_id: hostId },
    }),

  // 拉取镜像（SSE 流式输出进度）
  pull: (data: PullImageRequest, onLine: (line: string) => void, signal?: AbortSignal) =>
    streamSSE(
      '/api/v1/images/pull',
      {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(data),
      },
      onLine,
      signal
    ),

  // 构建镜像（SSE 流式输出进度）
  // formData: host_id, options(JSON), dockerfile_content 或 context 文件
  build: (formData: FormData, onLine: (line: string) => void, signal?: AbortSignal) =>
    streamSSE('/api/v1/images/build', { method: 'POST', body: formData }, onLine, signal),

  // 推送镜像（SSE 流式输出进度）
  push: (data: PushImageRequest, onLine: (line: string) => void, signal?: AbortSignal) =>
    streamSSE(
      '/api/v1/images/push',
      {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(data),
      },
      onLine,
      signal
    ),

  // 搜索镜像
  search: (hostId: string, term: string, limit = 25) =>
    request.get<ApiResponse<SearchResult[]>>('/images/search', {
      params: { host_id: hostId, term, limit },
    }),

  // 删除镜像
  remove: (hostId: string, id: string, force = false) =>
    request.delete<ApiResponse<void>>(`/images/${id}`, {
      params: { host_id: hostId, force },
    }),

  // 标记镜像
  tag: (hostId: string, id: string, repo: string, tag?: string) =>
    request.post<ApiResponse<void>>(`/images/${id}/tag`, {
      host_id: hostId,
      repo,
      tag,
    }),

  // 获取镜像历史
  history: (hostId: string, id: string) =>
    request.get<ApiResponse<ImageHistoryItem[]>>(`/images/${id}/history`, {
      params: { host_id: hostId },
    }),

  // 获取镜像分层
  layers: (hostId: string, id: string) =>
    request.get<ApiResponse<ImageLayer[]>>(`/images/${id}/layers`, {
      params: { host_id: hostId },
    }),
}
