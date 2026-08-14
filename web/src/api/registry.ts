import request, { type ApiResponse } from './request'

// Registry 类型
export interface Registry {
  id: string
  name: string
  server_address: string
  username: string
  email?: string
  description?: string
  created_at: string
  updated_at: string
}

// 创建/更新 Registry 请求
export interface RegistryRequest {
  name: string
  server_address: string
  username?: string
  password?: string
  email?: string
  description?: string
}

// Registry 测试结果
export interface RegistryTestResult {
  success: boolean
  message: string
}

// Registry API
export const registryApi = {
  // 获取列表
  list: () =>
    request.get<ApiResponse<Registry[]>>('/registries'),

  // 获取详情
  get: (id: string) =>
    request.get<ApiResponse<Registry>>(`/registries/${id}`),

  // 创建
  create: (data: RegistryRequest) =>
    request.post<ApiResponse<Registry>>('/registries', data),

  // 更新
  update: (id: string, data: Partial<RegistryRequest>) =>
    request.put<ApiResponse<Registry>>(`/registries/${id}`, data),

  // 删除
  remove: (id: string) =>
    request.delete<ApiResponse<void>>(`/registries/${id}`),

  // 测试登录
  test: (id: string, hostId?: string) =>
    request.post<ApiResponse<RegistryTestResult>>(`/registries/${id}/test`, null, {
      params: { host_id: hostId },
    }),
}
