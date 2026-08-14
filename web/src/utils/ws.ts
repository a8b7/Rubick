// 构造后端 WebSocket 地址（跟随页面协议自动选择 ws/wss）
export function buildWsUrl(path: string, params: Record<string, string> = {}): string {
  const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
  const query = Object.entries(params)
    .map(([k, v]) => `${encodeURIComponent(k)}=${encodeURIComponent(v)}`)
    .join('&')
  return `${protocol}//${window.location.host}/api/v1${path}${query ? `?${query}` : ''}`
}
