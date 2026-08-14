// SSE 流式读取工具
// 后端以 text/event-stream 输出 "data: <文本>\n\n"，这里通过 fetch + ReadableStream 逐行消费

export async function streamSSE(
  url: string,
  options: RequestInit,
  onLine: (line: string) => void,
  signal?: AbortSignal
): Promise<void> {
  const res = await fetch(url, { ...options, signal })

  if (!res.ok || !res.body) {
    let message = `请求失败: ${res.status}`
    try {
      const text = await res.text()
      if (text) message = text
    } catch {
      // ignore
    }
    throw new Error(message)
  }

  const reader = res.body.getReader()
  const decoder = new TextDecoder()
  let buffer = ''

  while (true) {
    const { done, value } = await reader.read()
    if (done) break
    buffer += decoder.decode(value, { stream: true })

    let idx: number
    while ((idx = buffer.indexOf('\n')) >= 0) {
      const line = buffer.slice(0, idx).trim()
      buffer = buffer.slice(idx + 1)
      if (line.startsWith('data: ')) {
        onLine(line.slice(6).replace(/\\n/g, '\n'))
      }
    }
  }
}
