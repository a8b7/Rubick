<template>
  <div class="page-container">
    <Card class="shadow-xl">
      <CardContent class="p-6">
        <div class="mb-4 flex items-center justify-between">
          <div class="flex items-center gap-2">
            <Button variant="ghost" size="icon-sm" @click="$router.back()">
              <Icon icon="mdi:arrow-left" class="size-5" />
            </Button>
            <Button size="sm" @click="$router.push(`/compose/${project?.id}/edit`)">
              编辑
            </Button>
          </div>
          <div class="flex gap-2">
            <Button
              size="sm"
              :disabled="upping || project?.status === 'running'"
              @click="composeUp"
            >
              <Spinner v-if="upping" class="size-4" />
              启动
            </Button>
            <Button
              variant="destructive"
              size="sm"
              :disabled="downing || project?.status !== 'running'"
              @click="composeDown"
            >
              <Spinner v-if="downing" class="size-4" />
              停止
            </Button>
            <Button variant="outline" size="sm" @click="loadServices">刷新状态</Button>
          </div>
        </div>

        <div v-if="project">
          <Table>
            <TableBody>
              <TableRow>
                <TableCell class="w-32 font-medium">项目名称</TableCell>
                <TableCell>{{ project.name }}</TableCell>
              </TableRow>
              <TableRow>
                <TableCell class="font-medium">主机</TableCell>
                <TableCell>{{ project.host?.name }}</TableCell>
              </TableRow>
              <TableRow>
                <TableCell class="font-medium">源类型</TableCell>
                <TableCell>
                  <Badge
                    :class="project.source_type === 'directory'
                      ? 'border-amber-500/20 bg-amber-500/10 text-amber-600'
                      : ''"
                  >
                    {{ project.source_type === 'directory' ? '目录模式' : '内容模式' }}
                  </Badge>
                </TableCell>
              </TableRow>
              <TableRow>
                <TableCell class="font-medium">状态</TableCell>
                <TableCell>
                  <Badge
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
                <TableCell>{{ new Date(project.created_at).toLocaleString() }}</TableCell>
              </TableRow>
            </TableBody>
          </Table>
        </div>
      </CardContent>
    </Card>

    <Card class="mt-4 shadow-xl">
      <CardContent class="p-6">
        <div class="mb-4 flex items-center justify-between">
          <h3 class="text-lg font-semibold">实时日志</h3>
          <Badge v-if="!isRunning" class="border-blue-500/20 bg-blue-500/10 text-blue-600">项目未运行</Badge>
        </div>
        <LogViewer
          v-if="isRunning && wsUrl"
          :ws-url="wsUrl"
          :auto-scroll="true"
        />
        <div v-else class="log-disabled flex items-center justify-center rounded-lg">
          <div class="py-16 text-center">
            <Icon icon="mdi:text-box-outline" class="mb-4 size-16 text-muted-foreground/40" />
            <p class="mb-4 text-muted-foreground">项目未运行，无法查看实时日志</p>
            <Button :disabled="upping" @click="composeUp">
              <Spinner v-if="upping" class="size-4" />
              启动项目
            </Button>
          </div>
        </div>
      </CardContent>
    </Card>

    <Card class="mt-4 shadow-xl">
      <CardContent class="p-6">
        <h3 class="mb-4 text-lg font-semibold">服务状态</h3>

        <div v-if="loadingServices" class="flex justify-center py-8">
          <Spinner class="size-6" />
        </div>
        <Table v-else>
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
                <Badge
                  :variant="service.state === 'running' ? undefined : 'destructive'"
                  :class="service.state === 'running'
                    ? 'border-emerald-500/20 bg-emerald-500/10 text-emerald-600'
                    : ''"
                >
                  {{ service.state }}
                </Badge>
              </TableCell>
              <TableCell>{{ service.status }}</TableCell>
              <TableCell>
                <span v-for="(p, i) in service.publishers" :key="i" class="mr-2">
                  {{ p.published_port }}:{{ p.target_port }}/{{ p.protocol }}
                </span>
              </TableCell>
            </TableRow>
          </TableBody>
        </Table>
      </CardContent>
    </Card>

    <Card class="mt-4 shadow-xl">
      <CardContent class="p-6">
        <h3 class="mb-4 text-lg font-semibold">Compose 配置</h3>

        <!-- 目录模式 -->
        <template v-if="project?.source_type === 'directory'">
          <Table>
            <TableBody>
              <TableRow>
                <TableCell class="w-32 font-medium">工作目录</TableCell>
                <TableCell><code class="rounded bg-muted px-2 py-1">{{ project.work_dir }}</code></TableCell>
              </TableRow>
              <TableRow>
                <TableCell class="font-medium">Compose 文件</TableCell>
                <TableCell><code class="rounded bg-muted px-2 py-1">{{ project.compose_file || 'docker-compose.yml' }}</code></TableCell>
              </TableRow>
              <TableRow v-if="project.env_file">
                <TableCell class="font-medium">环境变量文件</TableCell>
                <TableCell><code class="rounded bg-muted px-2 py-1">{{ project.env_file }}</code></TableCell>
              </TableRow>
            </TableBody>
          </Table>
          <Alert class="mt-4 border-amber-500/30 bg-amber-500/10 text-amber-700 dark:text-amber-500">
            <Icon icon="mdi:information" class="size-5" />
            <span>此项目使用服务器上的目录，compose 文件位于 {{ project.work_dir }}/{{ project.compose_file || 'docker-compose.yml' }}</span>
          </Alert>
        </template>

        <!-- 内容模式 -->
        <template v-else>
          <div class="yaml-container">
            <pre>{{ project?.content }}</pre>
          </div>
        </template>
      </CardContent>
    </Card>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Icon } from '@iconify/vue'
import { composeApi, type ComposeProject, type ServiceStatus } from '@/api'
import { showToast } from '@/utils/toast'
import LogViewer from '@/components/LogViewer.vue'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Table, TableHeader, TableBody, TableRow, TableHead, TableCell } from '@/components/ui/table'
import { Badge } from '@/components/ui/badge'
import { Alert } from '@/components/ui/alert'
import { Spinner } from '@/components/ui/spinner'

const route = useRoute()
const router = useRouter()

const project = ref<ComposeProject | null>(null)
const services = ref<ServiceStatus[]>([])
const loadingServices = ref(false)
const upping = ref(false)
const downing = ref(false)

const isRunning = computed(() => project.value?.status === 'running')

const wsUrl = computed(() => {
  if (!project.value || !isRunning.value) {
    return ''
  }
  const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
  const host = window.location.host
  const projectId = route.params.id as string
  return `${protocol}//${host}/api/v1/ws/compose/${projectId}/logs`
})

async function loadProject() {
  try {
    const res = await composeApi.get(route.params.id as string)
    project.value = res.data.data
  } catch {
    router.back()
  }
}

async function loadServices() {
  loadingServices.value = true
  try {
    const res = await composeApi.ps(route.params.id as string)
    services.value = res.data.data
  } finally {
    loadingServices.value = false
  }
}

async function composeUp() {
  upping.value = true
  try {
    await composeApi.up(route.params.id as string, { detach: true })
    showToast('项目已启动', 'success')
    await loadProject()
    await loadServices()
  } finally {
    upping.value = false
  }
}

async function composeDown() {
  downing.value = true
  try {
    await composeApi.down(route.params.id as string)
    showToast('项目已停止', 'success')
    await loadProject()
    await loadServices()
  } finally {
    downing.value = false
  }
}

onMounted(() => {
  loadProject()
  loadServices()
})
</script>

<style scoped>
.yaml-container {
  background: #1e1e1e;
  color: #d4d4d4;
  padding: 16px;
  border-radius: 0.5rem;
  max-height: 400px;
  overflow: auto;
}
.yaml-container pre {
  margin: 0;
  white-space: pre-wrap;
}
.log-disabled {
  min-height: 300px;
  background: var(--muted);
}
</style>
