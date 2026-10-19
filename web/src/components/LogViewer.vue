<template>
  <div class="log-viewer">
    <div class="log-toolbar">
      <div class="log-status flex items-center gap-2">
        <Badge
          variant="outline"
          :class="{
            'border-emerald-500/20 bg-emerald-500/10 text-emerald-600': connectionStatus === 'connected',
            'border-amber-500/20 bg-amber-500/10 text-amber-600': connectionStatus === 'connecting',
            'border-blue-500/20 bg-blue-500/10 text-blue-600': connectionStatus === 'disconnected',
          }"
        >
          {{ connectionStatusText }}
        </Badge>
        <span v-if="lineCount > 0" class="text-xs text-muted-foreground">
          {{ lineCount }}/{{ maxLines }} 行
        </span>
      </div>
      <div class="log-actions flex items-center gap-2">
        <div class="flex items-center gap-1">
          <Button variant="outline" size="sm" @click="togglePause">
            <Icon :icon="paused ? 'mdi:play' : 'mdi:pause'" class="size-4" />
            {{ paused ? '恢复' : '暂停' }}
          </Button>
          <Button variant="outline" size="icon-sm" @click="scrollToTop">
            <Icon icon="mdi:arrow-up" class="size-4" />
          </Button>
          <Button variant="outline" size="icon-sm" @click="scrollToBottom">
            <Icon icon="mdi:arrow-down" class="size-4" />
          </Button>
          <Button variant="outline" size="icon-sm" @click="clearLogs">
            <Icon icon="mdi:delete" class="size-4" />
          </Button>
        </div>
        <Select v-model="tailLines" @update:model-value="reconnect">
          <SelectTrigger class="h-7 w-28">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="100">最新100行</SelectItem>
            <SelectItem value="500">最新500行</SelectItem>
            <SelectItem value="1000">最新1000行</SelectItem>
            <SelectItem value="all">全部</SelectItem>
          </SelectContent>
        </Select>
      </div>
    </div>
    <div ref="logContainer" class="log-container">
      <div v-if="logs.length === 0 && connectionStatus !== 'connecting'" class="log-empty">
        暂无日志
      </div>
      <div v-else class="log-content">
        <div
          v-for="(line, index) in logs"
          :key="index"
          :class="['log-line', line.type]"
        >
          {{ line.content }}
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, nextTick, watch } from 'vue'
import { Icon } from '@iconify/vue'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import { Select, SelectTrigger, SelectValue, SelectContent, SelectItem } from '@/components/ui/select'
import { createWebSocket } from '@/utils/ws'

interface LogLine {
  content: string
  type: 'stdout' | 'stderr' | 'system'
}

const props = defineProps<{
  wsUrl: string
  autoScroll?: boolean
  maxLines?: number
}>()

const emit = defineEmits<{
  (e: 'status-change', status: string): void
}>()

const logContainer = ref<HTMLElement | null>(null)
const logs = ref<LogLine[]>([])
const paused = ref(false)
const autoScroll = ref(props.autoScroll ?? true)
const connectionStatus = ref<'disconnected' | 'connecting' | 'connected'>('disconnected')
const tailLines = ref('100')
const maxLines = computed(() => {
  // 根据 tailLines 设置最大行数，防止内存溢出
  if (tailLines.value === 'all') {
    return props.maxLines ?? 5000 // 全部模式下默认最大5000行
  }
  return Math.max(parseInt(tailLines.value) * 2, 200) // 至少保留 tail 行数的2倍
})
const lineCount = computed(() => logs.value.length)

let ws: WebSocket | null = null
let reconnectTimer: ReturnType<typeof setTimeout> | null = null
let pendingLogs: LogLine[] = []
// 连接代数：createWebSocket 为异步，重连/销毁时递增以丢弃滞留的旧连接
let connectGen = 0

const connectionStatusText = computed(() => {
  switch (connectionStatus.value) {
    case 'connected':
      return '已连接'
    case 'connecting':
      return '连接中...'
    default:
      return '已断开'
  }
})

async function connect() {
  if (!props.wsUrl) return
  const gen = ++connectGen

  connectionStatus.value = 'connecting'
  emit('status-change', 'connecting')

  // 构建 WebSocket URL，添加 tail 参数
  let wsUrl = props.wsUrl
  const separator = wsUrl.includes('?') ? '&' : '?'
  wsUrl = `${wsUrl}${separator}tail=${tailLines.value}`

  try {
    ws = await createWebSocket(wsUrl)
    // 建连期间发生重连/断开：丢弃本次连接，避免旧 socket 悬挂
    if (gen !== connectGen) {
      ws.close()
      ws = null
      return
    }

    ws.onopen = () => {
      connectionStatus.value = 'connected'
      emit('status-change', 'connected')
      if (pendingLogs.length > 0 && !paused.value) {
        logs.value.push(...pendingLogs)
        pendingLogs = []
        if (autoScroll.value) {
          scrollToBottom()
        }
      }
    }

    ws.onmessage = (event) => {
      try {
        const data = JSON.parse(event.data)
        if (data.type === 'log') {
          const logLine: LogLine = {
            content: data.content,
            type: data.stream === 'stderr' ? 'stderr' : 'stdout'
          }
          if (paused.value) {
            pendingLogs.push(logLine)
          } else {
            logs.value.push(logLine)
            trimLogs()
            if (autoScroll.value) {
              nextTick(() => scrollToBottom())
            }
          }
        } else if (data.type === 'ping') {
          // Heartbeat, ignore
        } else if (data.type === 'end') {
          connectionStatus.value = 'disconnected'
          emit('status-change', 'disconnected')
        } else if (data.type === 'error') {
          logs.value.push({
            content: `[错误] ${data.content}`,
            type: 'system'
          })
        }
      } catch {
        // Plain text message
        if (!paused.value) {
          logs.value.push({
            content: event.data,
            type: 'stdout'
          })
          trimLogs()
          if (autoScroll.value) {
            nextTick(() => scrollToBottom())
          }
        }
      }
    }

    ws.onerror = () => {
      connectionStatus.value = 'disconnected'
      emit('status-change', 'disconnected')
      logs.value.push({
        content: '[系统] WebSocket 连接错误',
        type: 'system'
      })
    }

    ws.onclose = () => {
      connectionStatus.value = 'disconnected'
      emit('status-change', 'disconnected')
    }
  } catch (error) {
    connectionStatus.value = 'disconnected'
    emit('status-change', 'disconnected')
    logs.value.push({
      content: `[系统] 无法连接到日志服务: ${error}`,
      type: 'system'
    })
  }
}

function disconnect() {
  connectGen++ // 使在途建连失效
  if (ws) {
    ws.close()
    ws = null
  }
  if (reconnectTimer) {
    clearTimeout(reconnectTimer)
    reconnectTimer = null
  }
}

function reconnect() {
  disconnect()
  logs.value = []
  pendingLogs = []
  connect()
}

function togglePause() {
  paused.value = !paused.value
  if (!paused.value && pendingLogs.length > 0) {
    logs.value.push(...pendingLogs)
    trimLogs()
    pendingLogs = []
    if (autoScroll.value) {
      nextTick(() => scrollToBottom())
    }
  }
}

function scrollToTop() {
  if (logContainer.value) {
    logContainer.value.scrollTop = 0
    autoScroll.value = false
  }
}

function scrollToBottom() {
  if (logContainer.value) {
    logContainer.value.scrollTop = logContainer.value.scrollHeight
  }
}

function clearLogs() {
  logs.value = []
  pendingLogs = []
}

// 修剪日志，保持在最大行数限制内
function trimLogs() {
  if (logs.value.length > maxLines.value) {
    // 删除旧的日志行，保留最新的
    logs.value = logs.value.slice(-maxLines.value)
  }
}

// Watch for URL changes
watch(() => props.wsUrl, (newUrl, oldUrl) => {
  if (newUrl && newUrl !== oldUrl) {
    reconnect()
  }
})

onMounted(() => {
  if (props.wsUrl) {
    connect()
  }
})

onUnmounted(() => {
  disconnect()
})

// Expose methods for parent component
defineExpose({
  reconnect,
  clearLogs,
  scrollToTop,
  scrollToBottom
})
</script>

<style scoped>
.log-viewer {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-height: 300px;
}

.log-toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 8px 12px;
  background: var(--muted);
  border-bottom: 1px solid var(--border);
  border-radius: 0.5rem 0.5rem 0 0;
}

.log-container {
  flex: 1;
  background: #1e1e1e;
  border-radius: 0 0 0.5rem 0.5rem;
  overflow: auto;
}

.log-empty {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 100%;
  min-height: 200px;
  color: #909399;
  font-size: 14px;
}

.log-content {
  padding: 12px 16px;
  font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', 'Consolas', monospace;
  font-size: 12px;
  line-height: 1.6;
}

.log-line {
  white-space: pre-wrap;
  word-break: break-all;
  color: #d4d4d4;
}

.log-line.stderr {
  color: #f48771;
}

.log-line.system {
  color: #569cd6;
  font-style: italic;
}
</style>
