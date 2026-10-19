import request, { type ApiResponse } from './request'

// docker-status 响应中的 data 结构（后端契约，见 internal/handler/docker_status_handler.go）
export interface DockerStatus {
  available: boolean
  socket: string
  hint: string
}

// Docker 服务状态 API（App 模式兑底引导）
export const dockerApi = {
  // 探测本地 Docker daemon 可用性（服务端 2s 超时，失败以 available:false 返回）
  status: () => request.get<ApiResponse<DockerStatus>>('/docker-status'),
}
