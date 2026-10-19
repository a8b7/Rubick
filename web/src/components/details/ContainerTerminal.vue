<template>
  <div class="container-terminal flex flex-col h-full">
    <!-- 终端配置 -->
    <div v-if="!connected" class="mb-4">
      <Card>
        <CardContent class="p-6">
          <CardTitle class="mb-4 text-base">终端配置</CardTitle>

          <div class="grid grid-cols-2 gap-4">
            <div class="flex flex-col gap-1.5">
              <Label>命令</Label>
              <Select v-model="config.command">
                <SelectTrigger class="h-8 w-full">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="/bin/sh">/bin/sh</SelectItem>
                  <SelectItem value="/bin/bash">/bin/bash</SelectItem>
                  <SelectItem value="/bin/ash">/bin/ash</SelectItem>
                </SelectContent>
              </Select>
            </div>

            <div class="flex flex-col gap-1.5">
              <Label>用户</Label>
              <Input
                v-model="config.user"
                type="text"
                placeholder="root"
              />
            </div>
          </div>

          <div class="mt-4">
            <Button
              size="sm"
              :disabled="connecting"
              @click="connectTerminal"
            >
              <Spinner v-if="connecting" class="size-4" />
              <Icon v-else icon="mdi:console" />
              连接终端
            </Button>
          </div>
        </CardContent>
      </Card>
    </div>

    <!-- 终端区域 -->
    <div v-show="connected" class="terminal-wrapper flex-1 flex flex-col">
      <div class="terminal-toolbar flex items-center justify-between rounded-t-lg border border-border border-b-0 bg-card px-3 py-2 shrink-0">
        <div class="flex items-center gap-2 text-sm">
          <Icon icon="mdi:console" class="size-5 text-primary" />
          <span>{{ config.command }}</span>
        </div>
        <Button variant="ghost" size="xs" @click="disconnect">
          <Icon icon="mdi:close" />
          断开
        </Button>
      </div>
      <div ref="terminalContainer" class="terminal-container flex-1"></div>
    </div>

    <!-- 容器未运行提示 -->
    <div v-if="!isRunning && !connected" class="flex-1 flex flex-col items-center justify-center text-muted-foreground/60">
      <Icon icon="mdi:cube-off-outline" class="mb-2 size-10" />
      <p>容器未运行，无法打开终端</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted, onUnmounted, watch, nextTick } from 'vue'
import { Icon } from '@iconify/vue'
import { containerApi, type Container } from '@/api'
import { showToast } from '@/utils/toast'
import { createWebSocket } from '@/utils/ws'
import { Terminal } from '@xterm/xterm'
import { FitAddon } from '@xterm/addon-fit'
import '@xterm/xterm/css/xterm.css'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardTitle } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Select, SelectTrigger, SelectValue, SelectContent, SelectItem } from '@/components/ui/select'
import { Spinner } from '@/components/ui/spinner'

const props = defineProps<{
  hostId: string
  containerId: string
}>()

const container = ref<Container | null>(null)
const loading = ref(true)
const connecting = ref(false)
const connected = ref(false)

const config = reactive({
  command: '/bin/sh',
  user: '',
})

const terminalContainer = ref<HTMLElement | null>(null)
let terminal: Terminal | null = null
let fitAddon: FitAddon | null = null
let ws: WebSocket | null = null

const isRunning = computed(() => container.value?.state === 'running')

async function loadContainer() {
  loading.value = true
  try {
    const res = await containerApi.get(props.hostId, props.containerId)
    container.value = res.data.data
  } catch {
    container.value = null
  } finally {
    loading.value = false
  }
}

async function connectTerminal() {
  if (!isRunning.value) {
    showToast('容器未运行', 'warning')
    return
  }

  connecting.value = true

  try {
    // 创建 exec 实例
    const execRes = await containerApi.createExec(props.hostId, props.containerId, {
      cmd: [config.command],
      user: config.user || undefined,
      tty: true,
      stdin: true,
      stdout: true,
      stderr: true,
    })

    const execId = execRes.data.data.id

    // 初始化终端
    await nextTick()

    terminal = new Terminal({
      cursorBlink: true,
      fontSize: 14,
      fontFamily: 'Monaco, Menlo, "Courier New", monospace',
      theme: {
        background: '#1e1e1e',
      },
    })

    fitAddon = new FitAddon()
    terminal.loadAddon(fitAddon)

    if (terminalContainer.value) {
      terminal.open(terminalContainer.value)
      fitAddon.fit()
    }

    // 连接 WebSocket
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    const host = window.location.host
    const wsUrl = `${protocol}//${host}/api/v1/ws/containers/${props.containerId}/exec?host_id=${props.hostId}&exec_id=${execId}`

    // 连接 WebSocket（createWebSocket 内部处理 App 模式适配，见 utils/ws.ts）
    ws = await createWebSocket(wsUrl)
    // 建连期间组件已销毁（disconnect 已清理终端）：丢弃本次连接
    if (!terminal) {
      ws.close()
      ws = null
      return
    }

    ws.onopen = () => {
      connected.value = true
      connecting.value = false

      // 发送初始大小
      if (terminal) {
        ws?.send(JSON.stringify({
          type: 'resize',
          cols: terminal.cols,
          rows: terminal.rows,
        }))
      }
    }

    ws.onmessage = (event) => {
      try {
        const data = JSON.parse(event.data)
        if (data.type === 'data') {
          terminal?.write(data.content)
        }
      } catch {
        terminal?.write(event.data)
      }
    }

    ws.onerror = () => {
      showToast('终端连接失败', 'error')
      disconnect()
    }

    ws.onclose = () => {
      connected.value = false
    }

    // 监听终端输入
    terminal.onData((data) => {
      if (ws && ws.readyState === WebSocket.OPEN) {
        ws.send(JSON.stringify({
          type: 'input',
          content: data,
        }))
      }
    })

    // 监听终端大小变化
    terminal.onResize(({ cols, rows }) => {
      if (ws && ws.readyState === WebSocket.OPEN) {
        ws.send(JSON.stringify({
          type: 'resize',
          cols,
          rows,
        }))
      }
    })

    // 监听窗口大小变化
    window.addEventListener('resize', handleResize)

  } catch (error) {
    showToast('创建终端失败', 'error')
    connecting.value = false
  }
}

function handleResize() {
  if (fitAddon && terminal) {
    fitAddon.fit()
  }
}

function disconnect() {
  if (ws) {
    ws.close()
    ws = null
  }
  if (terminal) {
    terminal.dispose()
    terminal = null
  }
  connected.value = false
  window.removeEventListener('resize', handleResize)
}

// 当容器 ID 变化时断开连接
watch(() => props.containerId, () => {
  disconnect()
  loadContainer()
})

onMounted(loadContainer)

onUnmounted(() => {
  disconnect()
})
</script>

<style scoped>
.container-terminal {
  height: 100%;
}

.terminal-container {
  background: #1e1e1e;
  border: 1px solid var(--border);
  border-radius: 0 0 0.5rem 0.5rem;
  padding: 8px;
}
</style>
