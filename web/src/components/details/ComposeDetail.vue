<template>
  <div class="compose-detail">
    <div v-if="loading" class="flex justify-center py-8">
      <Spinner class="size-6" />
    </div>

    <template v-else-if="project">
      <!-- 操作按钮 -->
      <div class="mb-4 flex items-center gap-2">
        <Button
          size="sm"
          class="bg-emerald-500 text-white hover:bg-emerald-500/90"
          :disabled="operating || project.status === 'running'"
          @click="handleUp"
        >
          <Icon icon="mdi:play" />
          启动
        </Button>
        <Button
          size="sm"
          class="bg-amber-500 text-white hover:bg-amber-500/90"
          :disabled="operating || project.status !== 'running'"
          @click="handleDown"
        >
          <Icon icon="mdi:stop" />
          停止
        </Button>
        <Button
          size="sm"
          class="bg-blue-500 text-white hover:bg-blue-500/90"
          :disabled="operating || project.status !== 'running'"
          @click="handleRestart"
        >
          <Icon icon="mdi:restart" />
          重启
        </Button>
        <Button
          variant="destructive"
          size="sm"
          :disabled="operating"
          @click="handleDelete"
        >
          <Icon icon="mdi:delete" />
          删除
        </Button>
      </div>

      <!-- 基本信息 -->
      <Card>
        <CardContent class="p-6">
          <CardTitle class="mb-4 text-base">基本信息</CardTitle>
          <div class="overflow-x-auto">
            <Table>
              <TableBody>
                <TableRow>
                  <TableCell class="w-32 font-medium">项目名称</TableCell>
                  <TableCell>{{ project.name }}</TableCell>
                </TableRow>
                <TableRow>
                  <TableCell class="font-medium">源类型</TableCell>
                  <TableCell>
                    <!-- 目录模式→警告色，内容模式→主色 -->
                    <Badge
                      :variant="project.source_type === 'directory' ? 'default' : 'default'"
                      :class="project.source_type === 'directory' ? 'border-amber-500/20 bg-amber-500/10 text-amber-600' : ''"
                    >
                      {{ project.source_type === 'directory' ? '目录模式' : '内容模式' }}
                    </Badge>
                  </TableCell>
                </TableRow>
                <TableRow>
                  <TableCell class="font-medium">状态</TableCell>
                  <TableCell>
                    <!-- running→成功色，其它→信息色 -->
                    <Badge
                      variant="default"
                      :class="project.status === 'running'
                        ? 'border-emerald-500/20 bg-emerald-500/10 text-emerald-600'
                        : 'border-blue-500/20 bg-blue-500/10 text-blue-600'"
                    >
                      {{ project.status }}
                    </Badge>
                  </TableCell>
                </TableRow>
                <TableRow>
                  <TableCell class="font-medium">创建时间</TableCell>
                  <TableCell>{{ formatDate(project.created_at) }}</TableCell>
                </TableRow>
              </TableBody>
            </Table>
          </div>
        </CardContent>
      </Card>

      <!-- 服务状态 -->
      <Card class="mt-4">
        <CardContent class="p-6">
          <div class="mb-4 flex items-center justify-between">
            <CardTitle class="text-base">服务状态</CardTitle>
            <Button variant="ghost" size="icon-xs" :disabled="loadingServices" @click="loadServices">
              <Icon icon="mdi:refresh" :class="{ 'animate-spin': loadingServices }" />
            </Button>
          </div>

          <div v-if="loadingServices" class="flex justify-center py-4">
            <Spinner class="size-5" />
          </div>
          <div v-else-if="services.length === 0" class="py-4 text-center text-muted-foreground/60">
            <Icon icon="mdi:cube-off-outline" class="mb-2 size-8" />
            <p class="text-sm">暂无服务</p>
          </div>
          <div v-else class="overflow-x-auto">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>服务名称</TableHead>
                  <TableHead>状态</TableHead>
                  <TableHead>详情</TableHead>
                  <TableHead>端口</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                <TableRow v-for="service in services" :key="service.name">
                  <TableCell>{{ service.name }}</TableCell>
                  <TableCell>
                    <!-- running→成功色，其它→错误色 -->
                    <Badge
                      variant="default"
                      :class="service.state === 'running'
                        ? 'border-emerald-500/20 bg-emerald-500/10 text-emerald-600'
                        : 'border-destructive/20 bg-destructive/10 text-destructive'"
                    >
                      {{ service.state }}
                    </Badge>
                  </TableCell>
                  <TableCell class="text-sm text-muted-foreground">{{ service.status }}</TableCell>
                  <TableCell class="text-sm">
                    <span v-for="(p, i) in service.publishers" :key="i" class="mr-2">
                      {{ p.published_port }}:{{ p.target_port }}/{{ p.protocol }}
                    </span>
                    <span v-if="!service.publishers?.length">-</span>
                  </TableCell>
                </TableRow>
              </TableBody>
            </Table>
          </div>
        </CardContent>
      </Card>

      <!-- Compose 配置 -->
      <Card class="mt-4">
        <CardContent class="p-6">
          <CardTitle class="mb-4 text-base">Compose 配置</CardTitle>

          <!-- 目录模式 -->
          <template v-if="project.source_type === 'directory'">
            <div class="overflow-x-auto">
              <Table>
                <TableBody>
                  <TableRow>
                    <TableCell class="w-32 font-medium">工作目录</TableCell>
                    <TableCell><code class="rounded bg-muted px-2 py-1 text-sm">{{ project.work_dir }}</code></TableCell>
                  </TableRow>
                  <TableRow>
                    <TableCell class="font-medium">Compose 文件</TableCell>
                    <TableCell><code class="rounded bg-muted px-2 py-1 text-sm">{{ project.compose_file || 'docker-compose.yml' }}</code></TableCell>
                  </TableRow>
                  <TableRow v-if="project.env_file">
                    <TableCell class="font-medium">环境变量文件</TableCell>
                    <TableCell><code class="rounded bg-muted px-2 py-1 text-sm">{{ project.env_file }}</code></TableCell>
                  </TableRow>
                </TableBody>
              </Table>
            </div>
            <Alert class="mt-4 border-amber-500/30 bg-amber-500/10 text-amber-600">
              <Icon icon="mdi:information" />
              <AlertDescription class="text-sm">
                此项目使用服务器上的目录，compose 文件位于 {{ project.work_dir }}/{{ project.compose_file || 'docker-compose.yml' }}
              </AlertDescription>
            </Alert>
          </template>

          <!-- 内容模式 -->
          <template v-else>
            <div class="yaml-container">
              <pre>{{ project.content }}</pre>
            </div>
          </template>
        </CardContent>
      </Card>
    </template>

    <div v-else class="py-8 text-center text-muted-foreground/60">
      <Icon icon="mdi:file-document-remove-outline" class="mb-2 size-10" />
      <p>无法加载项目信息</p>
    </div>

    <Confirm ref="confirmRef" />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, watch } from 'vue'
import { Icon } from '@iconify/vue'
import { composeApi, type ComposeProject, type ServiceStatus } from '@/api'
import { showToast } from '@/utils/toast'
import { useResourceStore } from '@/stores'
import Confirm from '@/components/Confirm.vue'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardTitle } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { Table, TableBody, TableRow, TableCell, TableHeader, TableHead } from '@/components/ui/table'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Spinner } from '@/components/ui/spinner'

const props = defineProps<{
  hostId: string
  projectId: string
}>()

const emit = defineEmits<{
  (e: 'refresh'): void
}>()

const resourceStore = useResourceStore()

const project = ref<ComposeProject | null>(null)
const services = ref<ServiceStatus[]>([])
const loading = ref(false)
const loadingServices = ref(false)
const operating = ref(false)
const confirmRef = ref<InstanceType<typeof Confirm> | null>(null)

async function loadProject() {
  loading.value = true
  try {
    const res = await composeApi.get(props.projectId)
    project.value = res.data.data
  } catch {
    project.value = null
  } finally {
    loading.value = false
  }
}

async function loadServices() {
  loadingServices.value = true
  try {
    const res = await composeApi.ps(props.projectId)
    services.value = res.data.data
  } catch {
    services.value = []
  } finally {
    loadingServices.value = false
  }
}

async function handleUp() {
  operating.value = true
  try {
    await composeApi.up(props.projectId, { detach: true })
    showToast('项目已启动', 'success')
    await loadProject()
    await loadServices()
    resourceStore.refreshHostResources(props.hostId)
  } finally {
    operating.value = false
  }
}

async function handleDown() {
  operating.value = true
  try {
    await composeApi.down(props.projectId)
    showToast('项目已停止', 'success')
    await loadProject()
    await loadServices()
    resourceStore.refreshHostResources(props.hostId)
  } finally {
    operating.value = false
  }
}

async function handleRestart() {
  operating.value = true
  try {
    await composeApi.restart(props.projectId)
    showToast('项目已重启', 'success')
    await loadProject()
    await loadServices()
    resourceStore.refreshHostResources(props.hostId)
  } finally {
    operating.value = false
  }
}

async function handleDelete() {
  const result = await confirmRef.value?.confirm({
    title: '删除确认',
    message: `确定删除项目 "${project.value?.name}"?`,
    type: 'danger',
    options: [
      { key: 'downFirst', label: '先停止项目', default: true }
    ]
  })
  if (result && result.confirmed) {
    operating.value = true
    try {
      if (result.options?.downFirst && project.value?.status === 'running') {
        await composeApi.down(props.projectId)
      }
      await composeApi.delete(props.projectId)
      showToast('项目已删除', 'success')
      resourceStore.refreshHostResources(props.hostId)
      emit('refresh')
    } finally {
      operating.value = false
    }
  }
}

function formatDate(timestamp: string): string {
  return new Date(timestamp).toLocaleString()
}

watch(() => props.projectId, () => {
  loadProject()
  loadServices()
})

onMounted(() => {
  loadProject()
  loadServices()
})
</script>

<style scoped>
.yaml-container {
  background: #1e1e1e;
  color: #d4d4d4;
  padding: 12px;
  border-radius: 0.5rem;
  max-height: 300px;
  overflow: auto;
  font-size: 12px;
}
.yaml-container pre {
  margin: 0;
  white-space: pre-wrap;
  font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', 'Consolas', monospace;
}
</style>
