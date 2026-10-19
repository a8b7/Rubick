import axios, { type AxiosInstance, type AxiosResponse } from 'axios'
import { showToast } from '@/utils/toast'

/**
 * API 基础地址（浏览器模式默认值，跟随页面 origin）。
 *
 * MyGo App 模式的地址在运行时探测获得（见 getAppEnv）：后端在
 * 127.0.0.1:<随机端口> 监听真实 HTTP，前端请求全部改写到该地址。
 * 之所以不用自定义 scheme（api://localhost）作为 axios 的 base：
 * axios 的 fetch adapter 只放行 http(s) 协议，会抛「Unsupported protocol api:」。
 * 详见 docs/plans/2026-10-11-macos-app-mygo-migration.md §7「Spike 结论（修订）」。
 */
export const API_BASE_URL = '/api/v1'

// 自定义 scheme 上的探测端点：仅用原生 fetch 访问（axios 同样不认 api:）
const APP_INFO_URL = 'api://localhost/api/v1/app-info'

/** App 模式运行时注入的地址 */
export interface AppEnv {
  /** axios 用的 HTTP base，如 http://127.0.0.1:52931/api/v1 */
  apiBase: string
  /** WebSocket base，如 ws://127.0.0.1:52931 */
  wsBase: string
}

let appEnvPromise: Promise<AppEnv | null> | null = null

/**
 * 探测是否运行在 MyGo App 环境，并获取后端运行时地址。
 *
 * - 用原生 fetch 访问自定义 scheme（WKWebView 内可用，axios 不行）
 * - 成功 → App 模式，结果永久缓存（端口在 App 生命周期内不变）
 * - 失败（浏览器模式 scheme 未注册 / mygo dev 未起后端）→ null，负缓存
 *   （null 也缓存：浏览器模式下每次请求重试探测会拖慢且无意义）
 *
 * 注意：不能用 location.protocol 判断——mygo dev 模式页面 origin 是
 * http://localhost:3000（Vite dev server），同样是 App 环境但 protocol 是 http。
 */
export function getAppEnv(): Promise<AppEnv | null> {
  if (!appEnvPromise) {
    appEnvPromise = (async () => {
      try {
        const ctrl = new AbortController()
        const timer = setTimeout(() => ctrl.abort(), 1500)
        const res = await fetch(APP_INFO_URL, { signal: ctrl.signal })
        clearTimeout(timer)
        if (!res.ok) return null
        const body = (await res.json()) as { code?: number; data?: AppEnv }
        if (body.code !== 0 && body.code !== 200) return null
        if (!body.data?.apiBase || !body.data?.wsBase) return null
        return body.data
      } catch {
        return null // 浏览器模式：scheme 未注册，fetch 直接抛错
      }
    })()
  }
  return appEnvPromise
}

// API 响应结构
export interface ApiResponse<T = unknown> {
  code: number
  message: string
  data: T
}

// 分页响应
export interface PageResponse<T> {
  items: T[]
  total: number
  page: number
  page_size: number
}

// 创建 axios 实例（App 模式下的真实地址由请求拦截器动态注入，见 getAppEnv）
const request: AxiosInstance = axios.create({
  baseURL: API_BASE_URL,
  timeout: 30000,
  headers: {
    'Content-Type': 'application/json',
  },
})

// 请求拦截器：App 模式下把 baseURL 改写为运行时探测到的 loopback 地址。
// 浏览器模式 getAppEnv() 返回 null（已负缓存），开销趋近于零，baseURL 保持相对路径。
request.interceptors.request.use(async (config) => {
  const env = await getAppEnv()
  if (env) config.baseURL = env.apiBase
  return config
})

// 响应拦截器
request.interceptors.response.use(
  (response: AxiosResponse<ApiResponse>) => {
    const res = response.data
    if (res.code !== 0 && res.code !== 200) {
      showToast(res.message || '请求失败', 'error')
      return Promise.reject(new Error(res.message || '请求失败'))
    }
    return response
  },
  (error) => {
    const message = error.response?.data?.message || error.message || '网络错误'
    showToast(message, 'error')
    return Promise.reject(error)
  }
)

export default request
