<template>
  <div class="page-container">
    <Card class="shadow-xl py-0">
      <CardContent class="p-6">
        <div class="mb-4 flex items-center gap-4">
          <Button variant="ghost" @click="$router.back()">
            <Icon icon="mdi:arrow-left" class="size-5" />
            返回
          </Button>
          <CardTitle>容器详情: {{ container?.name }}</CardTitle>
          <div class="ml-auto flex gap-2">
            <Button size="sm" variant="outline" @click="showEditDialog = true">
              <Icon icon="mdi:tune-variant" class="size-4" />
              编辑配置
            </Button>
            <Button size="sm" variant="outline" @click="showFilesDialog = true">
              <Icon icon="mdi:folder-open" class="size-4" />
              文件
            </Button>
          </div>
        </div>

        <div v-if="container">
          <Table>
            <TableBody>
              <TableRow>
                <TableCell class="w-32 font-medium">ID</TableCell>
                <TableCell>{{ container.id }}</TableCell>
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
                  <Badge :class="container.state === 'running' ? 'border-emerald-500/20 bg-emerald-500/10 text-emerald-600' : container.state === 'paused' ? 'border-amber-500/20 bg-amber-500/10 text-amber-600' : 'border-destructive/20 bg-destructive/10 text-destructive'">
                    {{ container.state }}
                  </Badge>
                </TableCell>
              </TableRow>
              <TableRow>
                <TableCell class="font-medium">创建时间</TableCell>
                <TableCell>{{ new Date(container.created * 1000).toLocaleString() }}</TableCell>
              </TableRow>
              <TableRow>
                <TableCell class="font-medium">状态信息</TableCell>
                <TableCell>{{ container.status }}</TableCell>
              </TableRow>
            </TableBody>
          </Table>
        </div>
      </CardContent>
    </Card>

    <!-- 端口映射 -->
    <Card class="mt-4 shadow-xl py-0">
      <CardContent class="p-6">
        <CardTitle class="mb-4 flex items-center gap-2">
          <Icon icon="mdi:link-variant" class="size-5" />
          端口映射
        </CardTitle>
        <div v-if="container?.ports && container.ports.length > 0">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>主机地址</TableHead>
                <TableHead>主机端口</TableHead>
                <TableHead>容器端口</TableHead>
                <TableHead>协议</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow v-for="(p, i) in container.ports" :key="i">
                <TableCell class="font-mono text-sm">{{ p.ip || '0.0.0.0' }}</TableCell>
                <TableCell class="font-mono text-sm">{{ p.public_port || '-' }}</TableCell>
                <TableCell class="font-mono text-sm">{{ p.private_port }}</TableCell>
                <TableCell>
                  <Badge variant="outline">{{ p.type }}</Badge>
                </TableCell>
              </TableRow>
            </TableBody>
          </Table>
        </div>
        <div v-else class="py-8 text-center text-muted-foreground">
          <Icon icon="mdi:link-variant-off" class="mx-auto mb-2 size-9" />
          <p>未发布端口（修改端口映射需重建容器，点击右上角"编辑配置"）</p>
        </div>
      </CardContent>
    </Card>

    <!-- 挂载卷信息 -->
    <Card class="mt-4 shadow-xl py-0">
      <CardContent class="p-6">
        <CardTitle class="mb-4 flex items-center gap-2">
          <Icon icon="mdi:folder-outline" class="size-5" />
          挂载卷
        </CardTitle>
        <div v-if="container?.mounts && container.mounts.length > 0">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>类型</TableHead>
                <TableHead>源路径</TableHead>
                <TableHead>目标路径</TableHead>
                <TableHead>模式</TableHead>
                <TableHead>读写</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow v-for="mount in container.mounts" :key="mount.destination">
                <TableCell>
                  <Badge variant="outline">{{ mount.type }}</Badge>
                </TableCell>
                <TableCell class="font-mono text-sm">{{ mount.source }}</TableCell>
                <TableCell class="font-mono text-sm">{{ mount.destination }}</TableCell>
                <TableCell>{{ mount.mode || '-' }}</TableCell>
                <TableCell>
                  <Badge :class="mount.rw ? 'border-emerald-500/20 bg-emerald-500/10 text-emerald-600' : 'border-amber-500/20 bg-amber-500/10 text-amber-600'">
                    {{ mount.rw ? 'RW' : 'RO' }}
                  </Badge>
                </TableCell>
              </TableRow>
            </TableBody>
          </Table>
        </div>
        <div v-else class="py-8 text-center text-muted-foreground">
          <Icon icon="mdi:folder-off-outline" class="mx-auto mb-2 size-9" />
          <p>无挂载卷</p>
        </div>
      </CardContent>
    </Card>

    <!-- 网络信息 -->
    <Card class="mt-4 shadow-xl py-0">
      <CardContent class="p-6">
        <CardTitle class="mb-4 flex items-center gap-2">
          <Icon icon="mdi:network-outline" class="size-5" />
          网络
        </CardTitle>
        <div v-if="container?.networks && container.networks.length > 0">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>网络名称</TableHead>
                <TableHead>IP 地址</TableHead>
                <TableHead>MAC 地址</TableHead>
                <TableHead>网关</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow v-for="network in container.networks" :key="network.network_id">
                <TableCell>
                  <Badge variant="outline" class="border-primary/30 text-primary">{{ network.name }}</Badge>
                </TableCell>
                <TableCell class="font-mono text-sm">{{ network.ip_address || '-' }}</TableCell>
                <TableCell class="font-mono text-sm">{{ network.mac_address || '-' }}</TableCell>
                <TableCell class="font-mono text-sm">{{ network.gateway || '-' }}</TableCell>
              </TableRow>
            </TableBody>
          </Table>
        </div>
        <div v-else class="py-8 text-center text-muted-foreground">
          <Icon icon="mdi:network-off-outline" class="mx-auto mb-2 size-9" />
          <p>无网络连接</p>
        </div>
      </CardContent>
    </Card>

    <Card class="mt-4 shadow-xl py-0">
      <CardContent class="p-6">
        <div class="mb-4 flex items-center justify-between">
          <CardTitle>实时日志</CardTitle>
          <Badge v-if="!isRunning" class="border-blue-500/20 bg-blue-500/10 text-blue-600">容器未运行</Badge>
        </div>
        <LogViewer
          v-if="isRunning && wsUrl"
          :ws-url="wsUrl"
          :auto-scroll="true"
        />
        <div v-else class="min-h-[300px] rounded-lg bg-muted">
          <div class="py-16 text-center">
            <Icon icon="mdi:text-box-outline" class="mx-auto mb-4 size-12 text-muted-foreground/40" />
            <p class="mb-4 text-muted-foreground">容器未运行，无法查看实时日志</p>
            <Button @click="handleStart">启动容器</Button>
          </div>
        </div>
      </CardContent>
    </Card>

    <!-- 编辑配置 -->
    <ContainerEditDialog
      :open="showEditDialog"
      :host-id="hostStore.currentHostId"
      :container-id="route.params.id as string"
      @update:open="(o) => showEditDialog = o"
      @updated="loadContainer"
    />

    <!-- 容器文件 -->
    <ContainerFilesDialog
      :open="showFilesDialog"
      :host-id="hostStore.currentHostId"
      :container-id="route.params.id as string"
      :container-name="container?.name || ''"
      @update:open="(o) => showFilesDialog = o"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import { Icon } from '@iconify/vue'
import { useHostStore } from '@/stores'
import { containerApi, type Container } from '@/api'
import LogViewer from '@/components/LogViewer.vue'
import ContainerEditDialog from '@/components/ContainerEditDialog.vue'
import ContainerFilesDialog from '@/components/ContainerFilesDialog.vue'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardTitle } from '@/components/ui/card'
import { Table, TableBody, TableRow, TableCell, TableHeader, TableHead } from '@/components/ui/table'
import { Badge } from '@/components/ui/badge'

const route = useRoute()
const hostStore = useHostStore()
const container = ref<Container | null>(null)

const showEditDialog = ref(false)
const showFilesDialog = ref(false)

const isRunning = computed(() => container.value?.state === 'running')

const wsUrl = computed(() => {
  if (!hostStore.currentHostId || !container.value || !isRunning.value) {
    return ''
  }
  const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
  const host = window.location.host
  const containerId = route.params.id as string
  return `${protocol}//${host}/api/v1/ws/containers/${containerId}/logs?host_id=${hostStore.currentHostId}`
})

async function loadContainer() {
  if (!hostStore.currentHostId) return
  try {
    const res = await containerApi.get(hostStore.currentHostId, route.params.id as string)
    container.value = res.data.data
  } catch {
    // Handle error silently
  }
}

async function handleStart() {
  if (!hostStore.currentHostId || !container.value) return
  try {
    await containerApi.start(hostStore.currentHostId, container.value.id)
    await loadContainer()
  } catch {
    // Handle error silently
  }
}

// Watch for host changes
watch(() => hostStore.currentHostId, (newId) => {
  if (newId) {
    loadContainer()
  }
})

onMounted(() => {
  if (hostStore.currentHostId) {
    loadContainer()
  }
})
</script>
