<template>
  <div class="flex h-screen">
    <!-- 左侧栏 -->
    <SidebarLeft
      @add-host="showHostDialog = true"
      @select="handleSelect"
      @create-compose="handleCreateCompose"
      @pull-image="(hostId) => openDialog('pull', hostId)"
      @build-image="(hostId) => openDialog('build', hostId)"
      @manage-registry="(hostId) => openDialog('registry', hostId)"
      @batch-containers="(hostId) => openDialog('batch', hostId)"
    />

    <!-- 右侧主面板 -->
    <MainPanel />

    <!-- 主机表单对话框 -->
    <HostFormDialog
      v-model:visible="showHostDialog"
      :host="editingHost"
      @saved="handleHostSaved"
    />

    <!-- Compose 项目表单对话框 -->
    <ComposeFormDialog
      v-model:visible="showComposeDialog"
      :host-id="creatingComposeHostId"
      @saved="handleComposeSaved"
    />

    <!-- 模块级操作对话框（镜像：拉取/构建/Registry；容器：批量操作） -->
    <ImagePullDialog
      :open="dialog === 'pull'"
      @update:open="(o) => !o && (dialog = '')"
      @pulled="refreshAfterDialog"
    />
    <ImageBuildDialog
      :open="dialog === 'build'"
      @update:open="(o) => !o && (dialog = '')"
      @built="refreshAfterDialog"
    />
    <RegistryManageDialog
      :open="dialog === 'registry'"
      @update:open="(o) => !o && (dialog = '')"
    />
    <ContainerBatchDialog
      :open="dialog === 'batch'"
      :host-id="dialogHostId"
      @update:open="(o) => !o && (dialog = '')"
    />

    <!-- Toast 组件 -->
    <Toast />

    <!-- 确认对话框 -->
    <Confirm />

    <!-- Docker 服务不可用引导层（仅 App 模式且检测失败时渲染） -->
    <DockerStatusOverlay />
  </div>
</template>

<script setup lang="ts">
import { ref, watch, onMounted, onBeforeUnmount } from 'vue'
import { useHostStore, useResourceStore, useEventsStore, type ResourceType, type ResourceKind, type DockerEvent } from '@/stores'
import Toast from '@/components/Toast.vue'
import Confirm from '@/components/Confirm.vue'
import DockerStatusOverlay from '@/components/DockerStatusOverlay.vue'
import HostFormDialog from '@/components/HostFormDialog.vue'
import ComposeFormDialog from '@/components/ComposeFormDialog.vue'
import ImagePullDialog from '@/components/ImagePullDialog.vue'
import ImageBuildDialog from '@/components/ImageBuildDialog.vue'
import RegistryManageDialog from '@/components/RegistryManageDialog.vue'
import ContainerBatchDialog from '@/components/ContainerBatchDialog.vue'
import SidebarLeft from '@/components/layout/SidebarLeft.vue'
import MainPanel from '@/components/layout/MainPanel.vue'
import { buildWsUrl, createWebSocket } from '@/utils/ws'
import type { Host } from '@/api'

const hostStore = useHostStore()
const resourceStore = useResourceStore()
const eventsStore = useEventsStore()

const showHostDialog = ref(false)
const editingHost = ref<Host | null>(null)
const showComposeDialog = ref(false)
const creatingComposeHostId = ref<string>('')

// 模块级操作对话框状态
const dialog = ref<'pull' | 'build' | 'registry' | 'batch' | ''>('')
const dialogHostId = ref<string>('')

function openDialog(type: 'pull' | 'build' | 'registry' | 'batch', hostId: string) {
  dialogHostId.value = hostId
  dialog.value = type
}

function refreshAfterDialog() {
  if (dialogHostId.value) {
    resourceStore.refreshHostResources(dialogHostId.value)
  }
}

function handleSelect(selection: { hostId: string; type: string; id: string; name: string }) {
  resourceStore.setSelection({
    ...selection,
    type: selection.type as ResourceType,
  })
}

function handleHostSaved() {
  editingHost.value = null
}

function handleCreateCompose(hostId: string) {
  creatingComposeHostId.value = hostId
  showComposeDialog.value = true
}

function handleComposeSaved() {
  creatingComposeHostId.value = ''
  // 刷新资源
  const hostId = resourceStore.selectedHostId
  if (hostId) {
    resourceStore.refreshHostResources(hostId)
  }
}

// ===== Docker 事件流：为已展开的主机维护 WebSocket 连接，事件驱动列表自动刷新 =====

interface EventConn {
  ws: WebSocket | null
  reconnectTimer: number | null
  retries: number
  stopped: boolean
}

const eventConns = new Map<string, EventConn>()

function syncEventConnections() {
  const wanted = new Set(resourceStore.expandedHosts)

  // 关闭不再需要的主机连接
  for (const [hostId, conn] of eventConns) {
    if (!wanted.has(hostId)) {
      conn.stopped = true
      if (conn.reconnectTimer !== null) clearTimeout(conn.reconnectTimer)
      conn.ws?.close()
      eventConns.delete(hostId)
    }
  }

  // 为新增的已展开主机建立连接
  for (const hostId of wanted) {
    if (!eventConns.has(hostId)) {
      const conn: EventConn = { ws: null, reconnectTimer: null, retries: 0, stopped: false }
      eventConns.set(hostId, conn)
      openEventSocket(hostId, conn)
    }
  }
}

async function openEventSocket(hostId: string, conn: EventConn) {
  if (conn.stopped) return
  const ws = await createWebSocket(buildWsUrl('/ws/events', { host_id: hostId }))
  // 建连期间该主机连接已被要求停止：丢弃本次连接，避免旧 socket 悬挂
  if (conn.stopped) {
    ws.close()
    return
  }
  conn.ws = ws

  ws.onopen = () => {
    conn.retries = 0
    hostStore.setHostActive(hostId, true)
  }
  ws.onmessage = (e) => {
    try {
      const msg = JSON.parse(e.data)
      if (msg.type === 'event' && msg.event) {
        const ev: DockerEvent = { hostId, ...msg.event }
        eventsStore.push(ev)
        scheduleEventRefresh(hostId, ev.type)
      } else if (msg.type === 'error') {
        hostStore.setHostActive(hostId, false)
      }
    } catch {
      // 忽略无法解析的消息
    }
  }
  ws.onclose = () => {
    if (conn.stopped) return
    // 退避重连（3s 起步，上限 15s）
    const delay = Math.min(3000 * (conn.retries + 1), 15000)
    conn.retries++
    conn.reconnectTimer = window.setTimeout(() => {
      conn.reconnectTimer = null
      openEventSocket(hostId, conn)
    }, delay)
  }
}

// 事件驱动的资源刷新：按 host+类型 去抖，短时间内的连续事件合并为一次刷新
const refreshTimers = new Map<string, number>()
const eventKindMap: Record<string, ResourceKind> = {
  container: 'containers',
  image: 'images',
  volume: 'volumes',
  network: 'networks',
}

function scheduleEventRefresh(hostId: string, eventType: string) {
  const kind = eventKindMap[eventType]
  if (!kind) return
  const key = `${hostId}:${kind}`
  const existing = refreshTimers.get(key)
  if (existing !== undefined) clearTimeout(existing)
  refreshTimers.set(key, window.setTimeout(async () => {
    refreshTimers.delete(key)
    await resourceStore.refreshResources(hostId, [kind])
  }, 800))
}

function stopEventConnections() {
  for (const [, conn] of eventConns) {
    conn.stopped = true
    if (conn.reconnectTimer !== null) clearTimeout(conn.reconnectTimer)
    conn.ws?.close()
  }
  eventConns.clear()
  for (const [, timer] of refreshTimers) clearTimeout(timer)
  refreshTimers.clear()
}

watch(() => [...resourceStore.expandedHosts], () => syncEventConnections())

onMounted(() => {
  hostStore.init()
  syncEventConnections()
})

onBeforeUnmount(stopEventConnections)
</script>

<style>
/* 全局过渡动画 */
.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.2s ease;
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}
</style>
