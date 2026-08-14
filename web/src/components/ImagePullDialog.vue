<template>
  <Dialog :open="open" @update:open="onOpenChange">
    <DialogContent class="sm:max-w-xl [&>*]:min-w-0">
      <DialogHeader>
        <DialogTitle>拉取镜像</DialogTitle>
        <DialogDescription>从 Docker Hub 或私有 Registry 拉取镜像</DialogDescription>
      </DialogHeader>

      <div class="flex flex-col gap-1.5">
        <Label>镜像名称</Label>
        <Input v-model="image" type="text" placeholder="nginx:latest 或 ghcr.io/org/app:v1" />
      </div>

      <div class="flex flex-col gap-1.5">
        <Label>Registry 凭据（可选）</Label>
        <Select v-model="registryId">
          <SelectTrigger>
            <SelectValue placeholder="选择已保存的 Registry" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="">不使用凭据（公共镜像）</SelectItem>
            <SelectItem v-for="r in registries" :key="r.id" :value="r.id">
              {{ r.name }} ({{ r.server_address }})
            </SelectItem>
          </SelectContent>
        </Select>
      </div>

      <template v-if="!registryId">
        <div class="grid grid-cols-2 gap-3">
          <div class="flex flex-col gap-1.5">
            <Label>用户名</Label>
            <Input v-model="username" placeholder="可选" />
          </div>
          <div class="flex flex-col gap-1.5">
            <Label>密码</Label>
            <Input v-model="password" type="password" placeholder="可选" />
          </div>
        </div>
        <div class="flex flex-col gap-1.5">
          <Label>Registry 地址</Label>
          <Input v-model="registryAddr" placeholder="如 https://index.docker.io/v1/（留空则按镜像名推断）" />
        </div>
      </template>

      <div class="flex flex-col gap-1.5">
        <Label>平台（可选）</Label>
        <Input v-model="platform" placeholder="如 linux/amd64" />
      </div>

      <StreamLog v-if="running || lines.length" :lines="lines" />

      <DialogFooter>
        <Button variant="ghost" :disabled="running" @click="close">关闭</Button>
        <Button :disabled="running || !image.trim()" @click="startPull">
          <Spinner v-if="running" class="size-3.5" />
          {{ running ? '拉取中...' : '拉取' }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { useHostStore } from '@/stores'
import { imageApi, registryApi, type Registry } from '@/api'
import { showToast } from '@/utils/toast'
import StreamLog from '@/components/StreamLog.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogDescription, DialogFooter } from '@/components/ui/dialog'
import { Spinner } from '@/components/ui/spinner'

const props = defineProps<{ open: boolean }>()
const emit = defineEmits<{
  'update:open': [value: boolean]
  pulled: []
}>()

const hostStore = useHostStore()

const image = ref('')
const registryId = ref('')
const username = ref('')
const password = ref('')
const registryAddr = ref('')
const platform = ref('')
const registries = ref<Registry[]>([])

const lines = ref<string[]>([])
const running = ref(false)
const abortController = ref<AbortController | null>(null)

async function loadRegistries() {
  try {
    const res = await registryApi.list()
    registries.value = res.data.data
  } catch {
    registries.value = []
  }
}

function onOpenChange(v: boolean) {
  if (!v && running.value) {
    abortController.value?.abort()
  }
  emit('update:open', v)
}

async function startPull() {
  if (!hostStore.currentHostId) {
    showToast('请先选择主机', 'warning')
    return
  }
  lines.value = []
  running.value = true
  abortController.value = new AbortController()
  try {
    await imageApi.pull({
      host_id: hostStore.currentHostId,
      image: image.value.trim(),
      registry_id: registryId.value || undefined,
      registry: registryAddr.value || undefined,
      username: username.value || undefined,
      password: password.value || undefined,
      platform: platform.value || undefined,
    }, (line) => {
      lines.value.push(line)
    }, abortController.value.signal)
    lines.value.push('==> 拉取完成')
    showToast('镜像拉取完成', 'success')
    emit('pulled')
  } catch (err: unknown) {
    const e = err as Error
    if (e.name === 'AbortError') {
      lines.value.push('==> 已取消')
    } else {
      lines.value.push('ERROR: ' + e.message)
      showToast('拉取失败', 'error')
    }
  } finally {
    running.value = false
    abortController.value = null
  }
}

function close() {
  emit('update:open', false)
}

watch(() => props.open, (v) => {
  if (v) {
    image.value = ''
    registryId.value = ''
    username.value = ''
    password.value = ''
    registryAddr.value = ''
    platform.value = ''
    lines.value = []
    running.value = false
    loadRegistries()
  }
})
</script>
