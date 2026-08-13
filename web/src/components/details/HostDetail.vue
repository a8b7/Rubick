<template>
  <div class="host-detail">
    <div v-if="loading" class="flex justify-center py-8">
      <Spinner class="size-6" />
    </div>

    <template v-else-if="host">
      <!-- 操作按钮 -->
      <div class="mb-4 flex items-center gap-2">
        <Button size="sm" :disabled="testing" @click="handleTest">
          <Spinner v-if="testing" class="size-4" />
          <Icon v-else icon="mdi:connection" class="size-5" />
          测试连接
        </Button>
        <Button size="sm" variant="outline" @click="$emit('edit', host)">
          <Icon icon="mdi:pencil" class="size-5" />
          编辑
        </Button>
        <Button
          size="sm"
          variant="destructive"
          :disabled="deleting"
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
                <TableCell class="font-mono text-sm">{{ host.id }}</TableCell>
              </TableRow>
              <TableRow>
                <TableCell class="font-medium">名称</TableCell>
                <TableCell>{{ host.name }}</TableCell>
              </TableRow>
              <TableRow>
                <TableCell class="font-medium">类型</TableCell>
                <TableCell>
                  <Badge variant="outline" :class="getHostTypeBadge()">
                    {{ getHostTypeLabel() }}
                  </Badge>
                </TableCell>
              </TableRow>
              <TableRow>
                <TableCell class="font-medium">地址</TableCell>
                <TableCell>{{ host.host || '本地' }}</TableCell>
              </TableRow>
              <TableRow>
                <TableCell class="font-medium">状态</TableCell>
                <TableCell>
                  <Badge
                    :variant="host.is_active ? 'outline' : 'destructive'"
                    :class="host.is_active ? 'border-emerald-500/20 bg-emerald-500/10 text-emerald-600' : ''"
                  >
                    {{ host.is_active ? '活跃' : '离线' }}
                  </Badge>
                </TableCell>
              </TableRow>
              <TableRow>
                <TableCell class="font-medium">默认主机</TableCell>
                <TableCell>
                  <Badge :variant="host.is_default ? 'default' : 'secondary'">
                    {{ host.is_default ? '是' : '否' }}
                  </Badge>
                </TableCell>
              </TableRow>
              <TableRow v-if="host.docker_port">
                <TableCell class="font-medium">Docker 端口</TableCell>
                <TableCell>{{ host.docker_port }}</TableCell>
              </TableRow>
              <TableRow v-if="host.ssh_user">
                <TableCell class="font-medium">SSH 用户</TableCell>
                <TableCell>{{ host.ssh_user }}</TableCell>
              </TableRow>
              <TableRow v-if="host.ssh_port">
                <TableCell class="font-medium">SSH 端口</TableCell>
                <TableCell>{{ host.ssh_port }}</TableCell>
              </TableRow>
              <TableRow>
                <TableCell class="font-medium">创建时间</TableCell>
                <TableCell>{{ formatDate(host.created_at) }}</TableCell>
              </TableRow>
              <TableRow v-if="host.description">
                <TableCell class="font-medium">描述</TableCell>
                <TableCell>{{ host.description }}</TableCell>
              </TableRow>
            </TableBody>
          </Table>
        </CardContent>
      </Card>

      <!-- Docker 信息 -->
      <Card v-if="dockerInfo" class="mt-4 shadow-sm">
        <CardContent>
          <CardTitle class="mb-4">Docker 信息</CardTitle>
          <Table>
            <TableBody>
              <TableRow>
                <TableCell class="w-32 font-medium">版本</TableCell>
                <TableCell>{{ dockerInfo.Version }}</TableCell>
              </TableRow>
              <TableRow>
                <TableCell class="font-medium">API 版本</TableCell>
                <TableCell>{{ dockerInfo.ApiVersion }}</TableCell>
              </TableRow>
              <TableRow>
                <TableCell class="font-medium">操作系统</TableCell>
                <TableCell>{{ dockerInfo.Os }} {{ dockerInfo.Arch }}</TableCell>
              </TableRow>
              <TableRow>
                <TableCell class="font-medium">内核版本</TableCell>
                <TableCell>{{ dockerInfo.KernelVersion }}</TableCell>
              </TableRow>
            </TableBody>
          </Table>
        </CardContent>
      </Card>
    </template>

    <div v-else class="py-8 text-center text-muted-foreground/50">
      <Icon icon="mdi:server-off" class="mb-2 size-9" />
      <p>无法加载主机信息</p>
    </div>

    <Confirm ref="confirmRef" />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, watch } from 'vue'
import { Icon } from '@iconify/vue'
import { hostApi, type Host } from '@/api'
import { showToast } from '@/utils/toast'
import { useHostStore } from '@/stores'
import Confirm from '@/components/Confirm.vue'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardTitle } from '@/components/ui/card'
import { Table, TableBody, TableRow, TableCell } from '@/components/ui/table'
import { Badge } from '@/components/ui/badge'
import { Spinner } from '@/components/ui/spinner'

const props = defineProps<{
  hostId: string
}>()

const emit = defineEmits<{
  (e: 'edit', host: Host): void
}>()

const hostStore = useHostStore()

const host = ref<Host | null>(null)
const loading = ref(false)
const testing = ref(false)
const deleting = ref(false)
const confirmRef = ref<InstanceType<typeof Confirm> | null>(null)

// Docker 信息（如果后端有提供）
const dockerInfo = ref<{
  Version?: string
  ApiVersion?: string
  Os?: string
  Arch?: string
  KernelVersion?: string
} | null>(null)

async function loadHost() {
  loading.value = true
  try {
    const res = await hostApi.get(props.hostId)
    host.value = res.data.data
  } catch {
    host.value = null
  } finally {
    loading.value = false
  }
}

async function handleTest() {
  if (!host.value) return

  testing.value = true
  try {
    const res = await hostApi.test(host.value.id)
    if (res.data.data.success) {
      showToast('连接成功', 'success')
    } else {
      showToast(res.data.data.message || '连接失败', 'error')
    }
  } finally {
    testing.value = false
  }
}

async function handleDelete() {
  if (!host.value) return

  const result = await confirmRef.value?.confirm({
    title: '删除确认',
    message: `确定删除主机 "${host.value.name}"?`,
    type: 'danger'
  })
  if (result && result.confirmed) {
    deleting.value = true
    try {
      await hostApi.delete(host.value.id)
      showToast('主机已删除', 'success')
      hostStore.loadHosts()
    } finally {
      deleting.value = false
    }
  }
}

function getHostTypeLabel(): string {
  switch (host.value?.type) {
    case 'local':
      return '本地'
    case 'tcp':
      return 'TCP'
    case 'ssh':
      return 'SSH'
    default:
      return host.value?.type || 'Unknown'
  }
}

// 返回主机类型对应的徽章配色类（迁移后使用 shadcn 语义色令牌）
function getHostTypeBadge(): string {
  switch (host.value?.type) {
    case 'local':
      return 'border-emerald-500/20 bg-emerald-500/10 text-emerald-600'
    case 'tcp':
      return 'border-blue-500/20 bg-blue-500/10 text-blue-600'
    case 'ssh':
      return 'border-amber-500/20 bg-amber-500/10 text-amber-600'
    default:
      return 'border-border bg-muted text-muted-foreground'
  }
}

function formatDate(dateStr: string): string {
  if (!dateStr) return '-'
  return new Date(dateStr).toLocaleString()
}

watch(() => props.hostId, loadHost)
onMounted(loadHost)
</script>
