<template>
  <div class="page-container">
    <Card class="shadow-xl py-0">
      <CardContent class="p-6">
        <div class="mb-4 flex items-center justify-between">
          <CardTitle>容器列表</CardTitle>
          <Button @click="refresh">刷新</Button>
        </div>

        <div v-if="loading" class="flex justify-center py-8">
          <Spinner class="size-6" />
        </div>

        <template v-else-if="groupedContainers.length > 0">
          <div v-for="group in groupedContainers" :key="group.name" class="mb-4">
            <Collapsible
              :open="activeGroups.includes(group.name)"
              class="rounded-xl bg-muted"
              @update:open="toggleGroup(group.name)"
            >
              <CollapsibleTrigger class="flex w-full items-center gap-2 p-4 font-medium">
                <Icon
                  icon="mdi:chevron-down"
                  class="size-4 transition-transform"
                  :class="{ 'rotate-180': activeGroups.includes(group.name) }"
                />
                <span>{{ group.name }}</span>
                <Badge variant="secondary">{{ group.containers.length }}</Badge>
              </CollapsibleTrigger>
              <CollapsibleContent>
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>名称</TableHead>
                      <TableHead>镜像</TableHead>
                      <TableHead>状态</TableHead>
                      <TableHead>端口</TableHead>
                      <TableHead>操作</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    <TableRow v-for="container in group.containers" :key="container.id">
                      <TableCell>
                        <a class="cursor-pointer text-primary hover:underline" @click="viewDetail(container)">{{ container.name }}</a>
                      </TableCell>
                      <TableCell>{{ container.image }}</TableCell>
                      <TableCell>
                        <Badge :class="getStateBadgeClass(container.state)">
                          {{ container.state }}
                        </Badge>
                      </TableCell>
                      <TableCell>
                        <div v-for="(p, i) in container.ports" :key="i" class="text-sm">
                          {{ p.ip ? p.ip + ':' : '' }}{{ p.public_port }}->{{ p.private_port }}/{{ p.type }}
                        </div>
                      </TableCell>
                      <TableCell>
                        <div class="flex gap-2">
                          <Button
                            size="sm"
                            :disabled="!canStart(container.state)"
                            @click="startContainer(container)"
                          >启动</Button>
                          <Button
                            size="sm"
                            variant="destructive"
                            :disabled="!canStop(container.state)"
                            @click="stopContainer(container)"
                          >停止</Button>
                          <Button
                            size="sm"
                            variant="outline"
                            :disabled="!canRestart(container.state)"
                            @click="restartContainer(container)"
                          >重启</Button>
                          <Button
                            size="sm"
                            variant="destructive"
                            @click="removeContainer(container)"
                          >删除</Button>
                        </div>
                      </TableCell>
                    </TableRow>
                  </TableBody>
                </Table>
              </CollapsibleContent>
            </Collapsible>
          </div>
        </template>

        <div v-else class="py-8 text-center text-muted-foreground">
          <Icon icon="mdi:cube-outline" class="mx-auto mb-2 size-12" />
          <p>暂无容器</p>
        </div>
      </CardContent>
    </Card>

    <Confirm ref="confirmRef" />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRouter } from 'vue-router'
import { Icon } from '@iconify/vue'
import { useHostStore } from '@/stores'
import { containerApi, type Container } from '@/api'
import { showToast } from '@/utils/toast'
import Confirm from '@/components/Confirm.vue'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardTitle } from '@/components/ui/card'
import { Table, TableHeader, TableBody, TableRow, TableHead, TableCell } from '@/components/ui/table'
import { Badge } from '@/components/ui/badge'
import { Collapsible, CollapsibleTrigger, CollapsibleContent } from '@/components/ui/collapsible'
import { Spinner } from '@/components/ui/spinner'

interface ContainerGroup {
  name: string
  containers: Container[]
}

const hostStore = useHostStore()
const router = useRouter()
const containers = ref<Container[]>([])
const loading = ref(false)
const activeGroups = ref<string[]>([])
const confirmRef = ref<InstanceType<typeof Confirm> | null>(null)

// 按Compose项目分组容器
const groupedContainers = computed<ContainerGroup[]>(() => {
  const groups = new Map<string, Container[]>()
  const standalone: Container[] = []

  for (const c of containers.value) {
    const project = c.labels?.['com.docker.compose.project']
    if (project) {
      if (!groups.has(project)) {
        groups.set(project, [])
      }
      groups.get(project)!.push(c)
    } else {
      standalone.push(c)
    }
  }

  const result: ContainerGroup[] = Array.from(groups.entries())
    .sort((a, b) => a[0].localeCompare(b[0]))
    .map(([name, containers]) => ({ name, containers }))

  if (standalone.length > 0) {
    result.push({ name: '独立容器', containers: standalone })
  }

  return result
})

// 获取状态 badge 颜色类名（映射到 shadcn 语义色）
function getStateBadgeClass(state: string): string {
  switch (state) {
    case 'running':
      return 'border-emerald-500/20 bg-emerald-500/10 text-emerald-600'
    case 'exited':
    case 'dead':
      return 'border-destructive/20 bg-destructive/10 text-destructive'
    case 'paused':
      return 'border-amber-500/20 bg-amber-500/10 text-amber-600'
    default:
      return 'border-blue-500/20 bg-blue-500/10 text-blue-600'
  }
}

// 判断是否可以启动
function canStart(state: string): boolean {
  return state !== 'running' && state !== 'restarting'
}

// 判断是否可以停止
function canStop(state: string): boolean {
  return state === 'running'
}

// 判断是否可以重启
function canRestart(state: string): boolean {
  return state === 'running'
}

function toggleGroup(name: string) {
  const index = activeGroups.value.indexOf(name)
  if (index > -1) {
    activeGroups.value.splice(index, 1)
  } else {
    activeGroups.value.push(name)
  }
}

async function loadContainers() {
  if (!hostStore.currentHostId) return
  loading.value = true
  try {
    const res = await containerApi.list(hostStore.currentHostId)
    containers.value = res.data.data
    // 默认展开所有分组
    activeGroups.value = groupedContainers.value.map(g => g.name)
  } finally {
    loading.value = false
  }
}

function refresh() {
  loadContainers()
}

function viewDetail(container: Container) {
  router.push(`/containers/${container.id}`)
}

async function startContainer(container: Container) {
  try {
    await containerApi.start(hostStore.currentHostId, container.id)
    showToast('容器已启动', 'success')
    loadContainers()
  } catch {}
}

async function stopContainer(container: Container) {
  try {
    await containerApi.stop(hostStore.currentHostId, container.id)
    showToast('容器已停止', 'success')
    loadContainers()
  } catch {}
}

async function restartContainer(container: Container) {
  try {
    await containerApi.restart(hostStore.currentHostId, container.id)
    showToast('容器已重启', 'success')
    loadContainers()
  } catch {}
}

async function removeContainer(container: Container) {
  const result = await confirmRef.value?.confirm({
    title: '删除确认',
    message: `确定删除容器 "${container.name}"?`,
    type: 'danger',
    options: [
      { key: 'removeImage', label: '同时删除关联镜像', default: false }
    ]
  })
  if (result && result.confirmed) {
    const removeImage = result.options?.removeImage || false
    await containerApi.remove(hostStore.currentHostId, container.id, true, false, removeImage)
    showToast(removeImage ? '容器和镜像已删除' : '容器已删除', 'success')
    loadContainers()
  }
}

watch(() => hostStore.currentHostId, loadContainers)
onMounted(loadContainers)
</script>
