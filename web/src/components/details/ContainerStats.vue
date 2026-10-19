<template>
  <div class="container-stats h-full overflow-auto">
    <div v-if="loading" class="flex justify-center py-8">
      <Spinner class="size-6" />
    </div>

    <template v-else>
      <!-- 容器未运行提示 -->
      <div v-if="!isRunning" class="flex h-full flex-col items-center justify-center text-muted-foreground/40">
        <Icon icon="mdi:chart-line" class="mb-4 size-16" />
        <p class="text-muted-foreground/60">容器未运行，暂无资源统计数据</p>
      </div>

      <template v-else>
        <!-- 标题与连接状态 -->
        <div class="mb-3 flex items-center justify-between">
          <span class="text-sm text-muted-foreground">实时资源使用</span>
          <Badge
            variant="outline"
            :class="connected
              ? 'border-emerald-500/20 bg-emerald-500/10 text-emerald-600'
              : 'border-border text-muted-foreground'"
          >
            <span
              class="mr-1 size-1.5 rounded-full"
              :class="connected ? 'animate-pulse bg-emerald-500' : 'bg-muted-foreground/40'"
            />
            {{ connected ? '实时' : '已断开' }}
          </Badge>
        </div>

        <!-- 尚无数据 -->
        <div v-if="!latest" class="flex flex-col items-center justify-center py-16 text-muted-foreground/40">
          <Spinner class="mb-3 size-6" />
          <p class="text-sm text-muted-foreground/60">正在获取统计数据…</p>
        </div>

        <div v-else class="grid gap-4 lg:grid-cols-2">
          <!-- CPU -->
          <Card class="shadow-sm">
            <CardContent>
              <div class="mb-1 flex items-center justify-between">
                <CardTitle class="text-sm">CPU</CardTitle>
                <span class="text-xs text-muted-foreground">{{ latest.online_cpus || '-' }} 核</span>
              </div>
              <div class="mb-3 text-2xl font-semibold tabular-nums">
                {{ latest.cpu_percent.toFixed(2) }}%
              </div>
              <div class="h-12 text-blue-500">
                <SparkLine :data="cpuHistory" color="#3b82f6" />
              </div>
            </CardContent>
          </Card>

          <!-- 内存 -->
          <Card class="shadow-sm">
            <CardContent>
              <div class="mb-1 flex items-center justify-between">
                <CardTitle class="text-sm">内存</CardTitle>
                <span
                  class="text-xs tabular-nums"
                  :class="latest.memory_percent > 90 ? 'font-medium text-red-500' : 'text-muted-foreground'"
                >
                  {{ latest.memory_percent.toFixed(1) }}%
                </span>
              </div>
              <div class="mb-3 text-2xl font-semibold tabular-nums">
                {{ formatBytes(latest.memory_usage) }}
                <span class="text-sm font-normal text-muted-foreground">/ {{ formatBytes(latest.memory_limit) }}</span>
              </div>
              <Progress :model-value="Math.min(latest.memory_percent, 100)" class="mb-3" />
              <div class="h-12 text-emerald-500">
                <SparkLine :data="memHistory" :max="100" color="#10b981" />
              </div>
            </CardContent>
          </Card>

          <!-- 网络 -->
          <Card class="shadow-sm">
            <CardContent>
              <div class="mb-3 flex items-center justify-between">
                <CardTitle class="text-sm">网络</CardTitle>
                <span class="text-xs text-muted-foreground">累计 ↓{{ formatBytes(latest.network_rx) }} ↑{{ formatBytes(latest.network_tx) }}</span>
              </div>
              <div class="mb-3 grid grid-cols-2 gap-2">
                <div>
                  <div class="mb-1 flex items-center gap-1 text-xs text-muted-foreground">
                    <Icon icon="mdi:arrow-down-bold" class="size-3.5 text-blue-500" />
                    接收
                  </div>
                  <div class="text-lg font-semibold tabular-nums">{{ formatBytes(rates.rx) }}/s</div>
                </div>
                <div>
                  <div class="mb-1 flex items-center gap-1 text-xs text-muted-foreground">
                    <Icon icon="mdi:arrow-up-bold" class="size-3.5 text-violet-500" />
                    发送
                  </div>
                  <div class="text-lg font-semibold tabular-nums">{{ formatBytes(rates.tx) }}/s</div>
                </div>
              </div>
              <div class="grid grid-cols-2 gap-2">
                <div class="h-8 text-blue-500">
                  <SparkLine :data="netRxHistory" color="#3b82f6" />
                </div>
                <div class="h-8 text-violet-500">
                  <SparkLine :data="netTxHistory" color="#8b5cf6" />
                </div>
              </div>
            </CardContent>
          </Card>

          <!-- 块 IO / 进程 -->
          <Card class="shadow-sm">
            <CardContent>
              <div class="mb-3 flex items-center justify-between">
                <CardTitle class="text-sm">块设备 IO</CardTitle>
                <span class="text-xs text-muted-foreground">
                  进程 {{ latest.pids }}<template v-if="latest.online_cpus"> / {{ latest.online_cpus }} 核</template>
                </span>
              </div>
              <div class="mb-3 grid grid-cols-2 gap-2">
                <div>
                  <div class="mb-1 text-xs text-muted-foreground">读取</div>
                  <div class="text-lg font-semibold tabular-nums">{{ formatBytes(rates.read) }}/s</div>
                </div>
                <div>
                  <div class="mb-1 text-xs text-muted-foreground">写入</div>
                  <div class="text-lg font-semibold tabular-nums">{{ formatBytes(rates.write) }}/s</div>
                </div>
              </div>
              <div class="flex items-center justify-between text-xs text-muted-foreground">
                <span>累计读 {{ formatBytes(latest.block_read) }}</span>
                <span>累计写 {{ formatBytes(latest.block_write) }}</span>
              </div>
            </CardContent>
          </Card>
        </div>
      </template>
    </template>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount, watch } from 'vue'
import { Icon } from '@iconify/vue'
import { containerApi, type Container, type ContainerStats as Stats } from '@/api'
import { useEventsStore } from '@/stores'
import SparkLine from '@/components/SparkLine.vue'
import { buildWsUrl, createWebSocket } from '@/utils/ws'
import { Card, CardContent, CardTitle } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { Progress } from '@/components/ui/progress'
import { Spinner } from '@/components/ui/spinner'

const props = defineProps<{
  hostId: string
  containerId: string
}>()

const eventsStore = useEventsStore()

const container = ref<Container | null>(null)
const loading = ref(true)
const connected = ref(false)

const HISTORY_LIMIT = 60

const latest = ref<Stats | null>(null)
const cpuHistory = ref<number[]>([])
const memHistory = ref<number[]>([])
const netRxHistory = ref<number[]>([])
const netTxHistory = ref<number[]>([])

// 网络与块 IO 速率（由累计值按时间差分得出）
const rates = ref({ rx: 0, tx: 0, read: 0, write: 0 })

// 上一帧累计值，用于差分
let prevCounters: { t: number; rx: number; tx: number; read: number; write: number } | null = null

let ws: WebSocket | null = null
// 连接代数：createWebSocket 为异步，重连/关闭时递增以丢弃滞留的旧连接
let connectSeq = 0
let reconnectTimer: number | null = null
let eventDebounce: number | null = null

const isRunning = computed(() =>
  container.value?.state === 'running' || container.value?.state === 'paused'
)

async function loadContainer() {
  try {
    const res = await containerApi.get(props.hostId, props.containerId)
    container.value = res.data.data
  } catch {
    container.value = null
  } finally {
    loading.value = false
  }
}

function onStats(stats: Stats) {
  latest.value = stats
  const now = Date.now()
  if (prevCounters) {
    const dt = (now - prevCounters.t) / 1000
    if (dt > 0) {
      rates.value = {
        rx: diffRate(stats.network_rx, prevCounters.rx, dt),
        tx: diffRate(stats.network_tx, prevCounters.tx, dt),
        read: diffRate(stats.block_read, prevCounters.read, dt),
        write: diffRate(stats.block_write, prevCounters.write, dt),
      }
    }
  }
  prevCounters = {
    t: now,
    rx: stats.network_rx,
    tx: stats.network_tx,
    read: stats.block_read,
    write: stats.block_write,
  }

  pushHistory(cpuHistory, stats.cpu_percent)
  pushHistory(memHistory, stats.memory_percent)
  pushHistory(netRxHistory, rates.value.rx)
  pushHistory(netTxHistory, rates.value.tx)
}

// 容器重启会使累计计数器清零，差分为负时按 0 处理
function diffRate(cur: number, prev: number, dt: number): number {
  const d = cur - prev
  return d > 0 ? d / dt : 0
}

function pushHistory(history: typeof cpuHistory, value: number) {
  history.value.push(value)
  if (history.value.length > HISTORY_LIMIT) {
    history.value.shift()
  }
}

function resetStats() {
  latest.value = null
  prevCounters = null
  rates.value = { rx: 0, tx: 0, read: 0, write: 0 }
  cpuHistory.value = []
  memHistory.value = []
  netRxHistory.value = []
  netTxHistory.value = []
}

async function connect() {
  if (!isRunning.value) return
  closeSocket()
  const seq = ++connectSeq

  const url = buildWsUrl(`/ws/containers/${props.containerId}/stats`, { host_id: props.hostId })
  const socket = await createWebSocket(url)
  // 建连期间已重连/关闭：丢弃本次连接，避免旧 socket 悬挂
  if (seq !== connectSeq) {
    socket.close()
    return
  }
  ws = socket
  ws.onopen = () => {
    connected.value = true
  }
  ws.onmessage = (e) => {
    try {
      const msg = JSON.parse(e.data)
      if (msg.type === 'stats' && msg.data) {
        onStats(msg.data)
      }
    } catch {
      // 忽略无法解析的消息
    }
  }
  ws.onclose = () => {
    connected.value = false
    scheduleReconnect()
  }
}

function scheduleReconnect() {
  if (reconnectTimer !== null) return
  reconnectTimer = window.setTimeout(async () => {
    reconnectTimer = null
    // 重连前重新确认容器状态，避免对已停止的容器反复重连
    await loadContainer()
    if (isRunning.value) {
      resetStats()
      connect()
    }
  }, 3000)
}

function closeSocket() {
  connectSeq++ // 使在途建连失效
  if (ws) {
    ws.onclose = null
    ws.onmessage = null
    ws.onopen = null
    ws.close()
    ws = null
  }
  connected.value = false
}

// 监听 Docker 事件：本容器状态变化时刷新（保持运行状态与统计流的实时性）
watch(() => eventsStore.seq, () => {
  const ev = eventsStore.lastEvent
  if (!ev || ev.hostId !== props.hostId) return
  if (ev.type !== 'container' || ev.actorId !== props.containerId) return

  if (eventDebounce !== null) clearTimeout(eventDebounce)
  eventDebounce = window.setTimeout(async () => {
    eventDebounce = null
    const wasRunning = isRunning.value
    await loadContainer()
    if (wasRunning !== isRunning.value) {
      resetStats()
      connect()
    }
  }, 800)
})

watch(() => [props.hostId, props.containerId], async () => {
  resetStats()
  loading.value = true
  await loadContainer()
  connect()
})

onMounted(async () => {
  await loadContainer()
  connect()
})

onBeforeUnmount(() => {
  closeSocket()
  if (reconnectTimer !== null) clearTimeout(reconnectTimer)
  if (eventDebounce !== null) clearTimeout(eventDebounce)
})

function formatBytes(bytes: number): string {
  if (!Number.isFinite(bytes) || bytes < 0) return '-'
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 ** 2) return `${(bytes / 1024).toFixed(1)} KB`
  if (bytes < 1024 ** 3) return `${(bytes / 1024 ** 2).toFixed(1)} MB`
  if (bytes < 1024 ** 4) return `${(bytes / 1024 ** 3).toFixed(2)} GB`
  return `${(bytes / 1024 ** 4).toFixed(2)} TB`
}
</script>
