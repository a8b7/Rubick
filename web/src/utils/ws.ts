// WebSocket 连接适配模块
//
// 背景：macOS App 模式下后端在 127.0.0.1:<随机端口> 监听真实 HTTP，
// 前端约定（见 @/api/request 的 getAppEnv）：
//   1. 原生 fetch 探测 GET /api/v1/app-info 获取 { apiBase, wsBase }
//   2. WS 改用 @mygo-plugins/websocket 插件包建连（由 Go 侧发起真实连接，
//      自定义 scheme 不支持长连接）
//   3. 探测失败（浏览器模式）→ 完全回退现有行为（原生 WebSocket）
// 详见 docs/plans/2026-10-11-macos-app-mygo-migration.md §7「Spike 结论（修订）」。
import { getAppEnv } from '@/api/request'

// 构造后端 WebSocket 地址（跟随页面协议自动选择 ws/wss）
//
// 注意：App 模式下本函数的产物是「逻辑地址」（页面 host 不可用于 WS），
// 统一由 createWebSocket 改写为真实监听地址，调用方无需关心环境差异。
export function buildWsUrl(path: string, params: Record<string, string> = {}): string {
  const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
  const query = Object.entries(params)
    .map(([k, v]) => `${encodeURIComponent(k)}=${encodeURIComponent(v)}`)
    .join('&')
  return `${protocol}//${window.location.host}/api/v1${path}${query ? `?${query}` : ''}`
}

/**
 * 创建 WebSocket 连接（替代调用方的 `new WebSocket(url)`）。
 *
 * - 浏览器模式：原生 WebSocket，URL 原样使用，行为与历史版本完全一致
 * - App 模式：将「逻辑地址」归一化为 `wsBase + 路径 + 查询串`（如
 *   ws://127.0.0.1:PORT/api/v1/ws/...），并改用 @mygo-plugins/websocket
 *   插件包建连（Go 侧发起真实连接，绕过自定义 scheme 不支持长连接的限制）
 *
 * 插件包采用动态 import：浏览器模式永远不会加载该 chunk，保证零影响。
 */
export async function createWebSocket(url: string): Promise<WebSocket> {
  const env = await getAppEnv()
  if (!env) {
    // 浏览器模式：回退现有行为
    return new WebSocket(url)
  }

  // 归一化 URL：保留原路径（含 /api/v1 前缀）与查询参数，仅替换 origin 部分
  const parsed = new URL(url)
  const target = `${env.wsBase}${parsed.pathname}${parsed.search}`

  const { WebSocket: PluginWebSocket } = await import('@mygo-plugins/websocket')
  // 插件 WebSocket 与浏览器 API 兼容（onopen/onmessage/send/close/readyState 等），
  // 但类型声明不与 DOM WebSocket 结构等同，此处收敛为 DOM 类型，
  // 使调用方（let ws: WebSocket | null）零改动
  return new PluginWebSocket(target) as unknown as WebSocket
}
