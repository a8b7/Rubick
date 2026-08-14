<template>
  <div class="container-detail">
    <div v-if="loading" class="flex justify-center py-8">
      <Spinner class="size-6" />
    </div>

    <template v-else-if="container">
      <!-- 操作按钮 -->
      <div class="mb-4 flex items-center gap-2">
        <Button
          v-if="container.state !== 'running'"
          size="sm"
          class="bg-emerald-500 text-white hover:bg-emerald-500/90"
          :disabled="operating"
          @click="handleStart"
        >
          <Icon icon="mdi:play" class="size-5" />
          启动
        </Button>
        <Button
          v-if="container.state === 'running'"
          size="sm"
          variant="destructive"
          :disabled="operating"
          @click="handleStop"
        >
          <Icon icon="mdi:stop" class="size-5" />
          停止
        </Button>
        <Button
          v-if="container.state === 'running'"
          size="sm"
          class="bg-blue-500 text-white hover:bg-blue-500/90"
          :disabled="operating"
          @click="handleRestart"
        >
          <Icon icon="mdi:restart" class="size-5" />
          重启
        </Button>
        <Button
          v-if="container.state === 'running'"
          size="sm"
          variant="outline"
          :disabled="operating"
          @click="handlePause"
        >
          <Icon icon="mdi:pause" class="size-5" />
          暂停
        </Button>
        <Button
          v-else-if="container.state === 'paused'"
          size="sm"
          variant="outline"
          :disabled="operating"
          @click="handleUnpause"
        >
          <Icon icon="mdi:play" class="size-5" />
          恢复
        </Button>
        <Button
          size="sm"
          variant="outline"
          :disabled="operating"
          @click="openRename"
        >
          <Icon icon="mdi:pencil-outline" class="size-5" />
          重命名
        </Button>
        <Button
          size="sm"
          variant="outline"
          @click="showEditDialog = true"
        >
          <Icon icon="mdi:tune-variant" class="size-5" />
          编辑配置
        </Button>
        <Button
          size="sm"
          variant="outline"
          @click="showFilesDialog = true"
        >
          <Icon icon="mdi:folder-open-outline" class="size-5" />
          文件
        </Button>
        <Button
          size="sm"
          variant="destructive"
          :disabled="operating"
          @click="handleDelete"
        >
          <Icon icon="mdi:delete" class="size-5" />
          删除
        </Button>
      </div>

      <!-- 基本信息 -->
      <Card class="shadow-sm">
        <CardContent>
          <CardTitle class="mb-4">基本信息</CardTitle>
          <Table>
            <TableBody>
              <TableRow>
                <TableCell class="w-32 font-medium">ID</TableCell>
                <TableCell class="font-mono text-sm">{{ container.id }}</TableCell>
              </TableRow>
              <TableRow>
                <TableCell class="font-medium">名称</TableCell>
                <TableCell>{{ container.name }}</TableCell>
              </TableRow>
              <TableRow>
                <TableCell class="font-medium">镜像</TableCell>
                <TableCell>{{ container.image }}</TableCell>
              </TableRow>
              <TableRow>
                <TableCell class="font-medium">状态</TableCell>
                <TableCell>
                  <Badge
                    :variant="container.state === 'running' ? 'outline' : 'destructive'"
                    :class="container.state === 'running' ? 'border-emerald-500/20 bg-emerald-500/10 text-emerald-600' : ''"
                  >
                    {{ container.state }}
                  </Badge>
                  <span v-if="container.status" class="ml-2 text-sm text-muted-foreground/60">
                    {{ container.status }}
                  </span>
                </TableCell>
              </TableRow>
              <TableRow>
                <TableCell class="font-medium">创建时间</TableCell>
                <TableCell>{{ formatDate(container.created) }}</TableCell>
              </TableRow>
            </TableBody>
          </Table>
        </CardContent>
      </Card>

      <!-- 端口映射 -->
      <Card v-if="container.ports?.length" class="mt-4 shadow-sm">
        <CardContent>
          <CardTitle class="mb-4">端口映射</CardTitle>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>容器端口</TableHead>
                <TableHead>主机端口</TableHead>
                <TableHead>协议</TableHead>
                <TableHead />
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow v-for="(port, index) in container.ports" :key="index">
                <TableCell>{{ port.private_port }}</TableCell>
                <TableCell>{{ port.public_port || '-' }} ({{ port.ip || '0.0.0.0' }})</TableCell>
                <TableCell>{{ port.type }}</TableCell>
                <TableCell>
                  <Button
                    v-if="portUrl(port)"
                    variant="ghost"
                    size="xs"
                    title="打开网页"
                    @click="openPort(port)"
                  >
                    <Icon icon="mdi:open-in-new" class="size-4" />
                  </Button>
                  <Button
                    v-if="port.public_port"
                    variant="ghost"
                    size="xs"
                    title="复制端口地址"
                    @click="copyPort(port.ip || '0.0.0.0', port.public_port)"
                  >
                    <Icon icon="mdi:content-copy" class="size-4" />
                  </Button>
                </TableCell>
              </TableRow>
            </TableBody>
          </Table>
        </CardContent>
      </Card>

      <!-- 标签 -->
      <Card v-if="Object.keys(container.labels || {}).length" class="mt-4 shadow-sm">
        <CardContent>
          <CardTitle class="mb-4">标签</CardTitle>
          <div class="flex flex-wrap gap-2">
            <Badge
              v-for="(value, key) in container.labels"
              :key="key"
              variant="outline"
              class="max-w-[300px]"
            >
              <span class="truncate">{{ key }}={{ value }}</span>
            </Badge>
          </div>
        </CardContent>
      </Card>
    </template>

    <div v-else class="py-8 text-center text-muted-foreground/50">
      <Icon icon="mdi:cube-off-outline" class="mb-2 size-9" />
      <p>无法加载容器信息</p>
    </div>

    <!-- 编辑配置 -->
    <ContainerEditDialog
      :open="showEditDialog"
      :host-id="props.hostId"
      :container-id="props.containerId"
      @update:open="(o) => showEditDialog = o"
      @updated="loadContainer"
    />

    <!-- 容器文件 -->
    <ContainerFilesDialog
      :open="showFilesDialog"
      :host-id="props.hostId"
      :container-id="props.containerId"
      :container-name="container?.name || ''"
      @update:open="(o) => showFilesDialog = o"
    />

    <!-- 重命名 -->
    <Dialog :open="showRenameDialog" @update:open="(o) => showRenameDialog = o">
      <DialogContent>
        <DialogHeader>
          <DialogTitle>重命名容器</DialogTitle>
        </DialogHeader>
        <div class="flex flex-col gap-1.5">
          <Label>新名称</Label>
          <Input v-model="renameName" @keyup.enter="handleRename" />
        </div>
        <DialogFooter>
          <Button variant="ghost" @click="showRenameDialog = false">取消</Button>
          <Button :disabled="!renameName.trim()" @click="handleRename">确定</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <Confirm ref="confirmRef" />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onBeforeUnmount, watch } from 'vue'
import { Icon } from '@iconify/vue'
import { containerApi, type Container, type PortMapping } from '@/api'
import { showToast } from '@/utils/toast'
import { useResourceStore, useHostStore, useEventsStore } from '@/stores'
import Confirm from '@/components/Confirm.vue'
import ContainerEditDialog from '@/components/ContainerEditDialog.vue'
import ContainerFilesDialog from '@/components/ContainerFilesDialog.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Card, CardContent, CardTitle } from '@/components/ui/card'
import { Table, TableHeader, TableBody, TableRow, TableHead, TableCell } from '@/components/ui/table'
import { Badge } from '@/components/ui/badge'
import { Spinner } from '@/components/ui/spinner'
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogFooter } from '@/components/ui/dialog'

const props = defineProps<{
  hostId: string
  containerId: string
}>()

const emit = defineEmits<{
  (e: 'refresh'): void
}>()

const resourceStore = useResourceStore()
const hostStore = useHostStore()
const eventsStore = useEventsStore()

const container = ref<Container | null>(null)
const loading = ref(false)
const operating = ref(false)
const confirmRef = ref<InstanceType<typeof Confirm> | null>(null)

const showEditDialog = ref(false)
const showFilesDialog = ref(false)
const showRenameDialog = ref(false)
const renameName = ref('')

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

async function handleStart() {
  operating.value = true
  try {
    await containerApi.start(props.hostId, props.containerId)
    showToast('容器已启动', 'success')
    await loadContainer()
    resourceStore.refreshHostResources(props.hostId)
  } finally {
    operating.value = false
  }
}

async function handleStop() {
  operating.value = true
  try {
    await containerApi.stop(props.hostId, props.containerId)
    showToast('容器已停止', 'success')
    await loadContainer()
    resourceStore.refreshHostResources(props.hostId)
  } finally {
    operating.value = false
  }
}

async function handleRestart() {
  operating.value = true
  try {
    await containerApi.restart(props.hostId, props.containerId)
    showToast('容器已重启', 'success')
    await loadContainer()
    resourceStore.refreshHostResources(props.hostId)
  } finally {
    operating.value = false
  }
}

async function handlePause() {
  operating.value = true
  try {
    await containerApi.pause(props.hostId, props.containerId)
    showToast('容器已暂停', 'success')
    await loadContainer()
    resourceStore.refreshHostResources(props.hostId)
  } finally {
    operating.value = false
  }
}

async function handleUnpause() {
  operating.value = true
  try {
    await containerApi.unpause(props.hostId, props.containerId)
    showToast('容器已恢复', 'success')
    await loadContainer()
    resourceStore.refreshHostResources(props.hostId)
  } finally {
    operating.value = false
  }
}

function openRename() {
  renameName.value = container.value?.name || ''
  showRenameDialog.value = true
}

async function handleRename() {
  if (!renameName.value.trim()) return
  operating.value = true
  try {
    await containerApi.rename(props.hostId, props.containerId, renameName.value.trim())
    showToast('容器重命名成功', 'success')
    showRenameDialog.value = false
    await loadContainer()
    resourceStore.refreshHostResources(props.hostId)
  } finally {
    operating.value = false
  }
}

async function handleDelete() {
  const result = await confirmRef.value?.confirm({
    title: '删除确认',
    message: `确定删除容器 "${container.value?.name}"?`,
    type: 'danger',
    options: [
      { key: 'removeImage', label: '同时删除关联镜像', default: false }
    ]
  })
  if (result && result.confirmed) {
    operating.value = true
    try {
      const removeImage = result.options?.removeImage || false
      await containerApi.remove(props.hostId, props.containerId, true, false, removeImage)
      showToast(removeImage ? '容器和镜像已删除' : '容器已删除', 'success')
      resourceStore.refreshHostResources(props.hostId)
      emit('refresh')
    } finally {
      operating.value = false
    }
  }
}

function formatDate(timestamp: number): string {
  return new Date(timestamp * 1000).toLocaleString()
}

function copyPort(ip: string, port: number) {
  const address = `${ip}:${port}`
  navigator.clipboard.writeText(address).then(() => {
    showToast(`已复制: ${address}`, 'success')
  }).catch(() => {
    showToast('复制失败', 'error')
  })
}

// 生成端口的网页地址：端口发布在 Docker 宿主机上——
// 绑定了具体 IP 用该 IP；本地主机用当前访问地址；远程主机用其配置地址
function portUrl(port: PortMapping): string {
  if (!port.public_port || port.type !== 'tcp') return ''

  let host = ''
  if (port.ip && port.ip !== '0.0.0.0' && port.ip !== '::') {
    host = port.ip.includes(':') ? `[${port.ip}]` : port.ip
  } else {
    const dockerHost = hostStore.hosts.find(h => h.id === props.hostId)
    if (dockerHost && dockerHost.type !== 'local' && dockerHost.host) {
      host = dockerHost.host
    } else {
      host = window.location.hostname
    }
  }
  return `http://${host}:${port.public_port}`
}

function openPort(port: PortMapping) {
  const url = portUrl(port)
  if (url) window.open(url, '_blank', 'noopener')
}

// 监听 Docker 事件：本容器状态变化时自动刷新详情（与列表刷新去抖一致）
let eventRefreshTimer: number | null = null
watch(() => eventsStore.seq, () => {
  const ev = eventsStore.lastEvent
  if (!ev || ev.hostId !== props.hostId) return
  if (ev.type !== 'container' || ev.actorId !== props.containerId) return

  if (eventRefreshTimer !== null) clearTimeout(eventRefreshTimer)
  eventRefreshTimer = window.setTimeout(() => {
    eventRefreshTimer = null
    loadContainer()
  }, 800)
})

watch(() => props.containerId, loadContainer)
onMounted(loadContainer)
onBeforeUnmount(() => {
  if (eventRefreshTimer !== null) clearTimeout(eventRefreshTimer)
})
</script>
