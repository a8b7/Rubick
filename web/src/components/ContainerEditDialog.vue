<template>
  <Dialog :open="open" @update:open="emit('update:open', $event)">
    <DialogContent class="sm:max-w-2xl [&>*]:min-w-0">
      <DialogHeader>
        <DialogTitle>编辑容器配置</DialogTitle>
        <DialogDescription>{{ container?.name }}（{{ container?.state }}）</DialogDescription>
      </DialogHeader>

      <div v-if="loading" class="flex justify-center py-8">
        <Spinner class="size-5" />
      </div>

      <template v-else>
        <Alert class="border-blue-500/30 bg-blue-500/10 text-blue-700 dark:text-blue-300">
          <Icon icon="mdi:information-outline" class="size-4" />
          <AlertTitle>两种修改方式</AlertTitle>
          <AlertDescription>
            <b>即时更新</b>：重启策略、资源限制无需重建，立即生效。<br />
            <b>重建容器</b>：环境变量、端口映射需要重建（会停止并删除当前容器，以相同名称创建）。
          </AlertDescription>
        </Alert>

        <!-- 即时更新区 -->
        <div class="mt-4 rounded-lg border p-4">
          <h3 class="mb-3 flex items-center gap-2 text-sm font-medium">
            <Icon icon="mdi:flash" class="size-4 text-amber-500" />
            即时更新（无需重建）
          </h3>
          <div class="grid grid-cols-2 gap-3">
            <div class="flex flex-col gap-1.5">
              <Label>重启策略</Label>
              <Select v-model="restartPolicy">
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="no">no（不自动重启）</SelectItem>
                  <SelectItem value="always">always（总是重启）</SelectItem>
                  <SelectItem value="on-failure">on-failure（失败时重启）</SelectItem>
                  <SelectItem value="unless-stopped">unless-stopped</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <div class="flex flex-col gap-1.5">
              <Label>内存限制（MB，0 表示不限制）</Label>
              <Input v-model.number="memoryMB" type="number" min="0" />
            </div>
            <div class="flex flex-col gap-1.5">
              <Label>CPU 限制（核数，0 表示不限制）</Label>
              <Input v-model.number="cpuCores" type="number" min="0" step="0.1" />
            </div>
            <div class="flex items-end">
              <Button size="sm" :disabled="updating" @click="applyUpdate">
                <Spinner v-if="updating" class="size-3.5" />
                应用即时更新
              </Button>
            </div>
          </div>
        </div>

        <!-- 重建区 -->
        <div class="mt-3 rounded-lg border p-4">
          <h3 class="mb-3 flex items-center gap-2 text-sm font-medium">
            <Icon icon="mdi:refresh" class="size-4 text-primary" />
            重建容器（修改环境变量、端口映射）
          </h3>
          <div class="flex flex-col gap-1.5">
            <Label>环境变量（每行一个 KEY=VALUE）</Label>
            <Textarea v-model="envInput" class="w-full h-24 font-mono text-xs" placeholder="NODE_ENV=production" />
          </div>

          <Label class="mt-3">端口映射（容器端口如 80/tcp → 主机端口）</Label>
          <div class="mt-1.5 flex flex-col gap-2">
            <div v-for="(row, i) in portRows" :key="i" class="flex flex-wrap items-center gap-2">
              <Input v-model="row.containerPort" class="min-w-0 flex-1 font-mono" placeholder="80/tcp" />
              <span class="shrink-0 text-muted-foreground">→</span>
              <Input v-model="row.hostPort" class="min-w-0 flex-1 font-mono" placeholder="8080（留空仅暴露）" />
              <Button size="sm" variant="ghost" class="shrink-0" @click="portRows.splice(i, 1)">
                <Icon icon="mdi:close" class="size-4" />
              </Button>
            </div>
            <Button size="sm" variant="outline" class="w-fit" @click="addPortRow">
              <Icon icon="mdi:plus" class="size-4" />
              添加端口
            </Button>
          </div>

          <div class="mt-3 flex items-center gap-2">
            <Switch id="start-after" :checked="startAfter" @update:checked="(v: boolean) => startAfter = v" />
            <Label for="start-after">重建后自动启动</Label>
          </div>

          <div class="mt-3 flex justify-end">
            <Button variant="destructive" :disabled="recreating" @click="applyRecreate">
              <Spinner v-if="recreating" class="size-3.5" />
              {{ recreating ? '重建中...' : '确认重建' }}
            </Button>
          </div>
        </div>
      </template>

      <DialogFooter>
        <Button variant="ghost" @click="emit('update:open', false)">关闭</Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { Icon } from '@iconify/vue'
import { useHostStore } from '@/stores'
import { containerApi, type Container } from '@/api'
import { showToast } from '@/utils/toast'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { Switch } from '@/components/ui/switch'
import { Spinner } from '@/components/ui/spinner'
import { Alert, AlertTitle, AlertDescription } from '@/components/ui/alert'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogDescription, DialogFooter } from '@/components/ui/dialog'

const props = defineProps<{ open: boolean; containerId: string }>()
const emit = defineEmits<{
  'update:open': [value: boolean]
  updated: []
}>()

const hostStore = useHostStore()

const container = ref<Container | null>(null)
const loading = ref(false)
const updating = ref(false)
const recreating = ref(false)

const restartPolicy = ref('no')
const memoryMB = ref(0)
const cpuCores = ref(0)
const envInput = ref('')
const portRows = ref<{ containerPort: string; hostPort: string }[]>([])
const startAfter = ref(true)

async function loadContainer() {
  if (!hostStore.currentHostId || !props.containerId) return
  loading.value = true
  try {
    const res = await containerApi.get(hostStore.currentHostId, props.containerId)
    container.value = res.data.data
    const c = res.data.data
    restartPolicy.value = c.restart_policy?.name || 'no'
    memoryMB.value = c.memory ? Math.round(c.memory / 1024 / 1024) : 0
    cpuCores.value = c.nano_cpus ? c.nano_cpus / 1e9 : 0
    envInput.value = (c.env || []).join('\n')
    portRows.value = Object.entries(c.port_bindings || {}).map(([containerPort, hostPort]) => ({
      containerPort,
      hostPort: hostPort || '',
    }))
    startAfter.value = c.state === 'running'
  } catch {
    // 错误已由拦截器提示
  } finally {
    loading.value = false
  }
}

function addPortRow() {
  portRows.value.push({ containerPort: '', hostPort: '' })
}

async function applyUpdate() {
  if (!hostStore.currentHostId || !container.value) return
  updating.value = true
  try {
    await containerApi.update(hostStore.currentHostId, container.value.id, {
      restart_policy: restartPolicy.value,
      memory: Math.round(memoryMB.value * 1024 * 1024),
      nano_cpus: Math.round(cpuCores.value * 1e9),
    })
    showToast('容器配置已更新', 'success')
    emit('updated')
  } catch {
    // 错误已由拦截器提示
  } finally {
    updating.value = false
  }
}

async function applyRecreate() {
  if (!hostStore.currentHostId || !container.value) return
  const env = envInput.value
    .split('\n')
    .map((l) => l.trim())
    .filter((l) => l !== '')

  const ports: Record<string, string> = {}
  for (const row of portRows.value) {
    const cp = row.containerPort.trim()
    if (!cp) continue
    ports[cp] = row.hostPort.trim()
  }

  recreating.value = true
  try {
    await containerApi.recreate(hostStore.currentHostId, container.value.id, {
      env: env.length ? env : undefined,
      ports: Object.keys(ports).length ? ports : undefined,
      restart: restartPolicy.value,
      memory: Math.round(memoryMB.value * 1024 * 1024),
      nano_cpus: Math.round(cpuCores.value * 1e9),
      start_after: startAfter.value,
    })
    showToast('容器已重建', 'success')
    emit('updated')
    emit('update:open', false)
  } catch {
    // 错误已由拦截器提示
  } finally {
    recreating.value = false
  }
}

watch(() => props.open, (v) => {
  if (v) {
    loadContainer()
  }
})
</script>
