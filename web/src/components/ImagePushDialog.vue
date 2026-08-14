<template>
  <Dialog :open="open" @update:open="onOpenChange">
    <DialogContent class="sm:max-w-xl [&>*]:min-w-0">
      <DialogHeader>
        <DialogTitle>推送镜像</DialogTitle>
        <DialogDescription>将镜像推送到 Docker Hub 或私有 Registry</DialogDescription>
      </DialogHeader>

      <div class="flex flex-col gap-1.5">
        <Label>完整镜像引用</Label>
        <Input v-model="imageRef" placeholder="ghcr.io/org/app:v1" />
        <p class="text-xs text-muted-foreground">
          推送到 Docker Hub 使用 <span class="font-mono">username/image:tag</span>，推送到私有仓库需包含域名前缀
        </p>
      </div>

      <div class="flex flex-col gap-1.5">
        <Label>Registry 凭据（可选）</Label>
        <Select v-model="registryId">
          <SelectTrigger>
            <SelectValue placeholder="选择已保存的 Registry" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="">不使用凭据</SelectItem>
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
          <Input v-model="registryAddr" placeholder="如 https://index.docker.io/v1/" />
        </div>
      </template>

      <div class="flex items-center gap-2">
        <Switch id="push-all" :checked="pushAll" @update:checked="(v: boolean) => pushAll = v" />
        <Label for="push-all">推送多平台清单（all tags）</Label>
      </div>

      <StreamLog v-if="running || lines.length" :lines="lines" />

      <DialogFooter>
        <Button variant="ghost" :disabled="running" @click="close">关闭</Button>
        <Button :disabled="running || !imageRef.trim()" @click="startPush">
          <Spinner v-if="running" class="size-3.5" />
          {{ running ? '推送中...' : '推送' }}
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
import { Switch } from '@/components/ui/switch'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogDescription, DialogFooter } from '@/components/ui/dialog'
import { Spinner } from '@/components/ui/spinner'

const props = defineProps<{ open: boolean; imageId?: string }>()
const emit = defineEmits<{
  'update:open': [value: boolean]
  pushed: []
}>()

const hostStore = useHostStore()

const imageRef = ref('')
const registryId = ref('')
const username = ref('')
const password = ref('')
const registryAddr = ref('')
const pushAll = ref(false)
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

async function startPush() {
  if (!hostStore.currentHostId) {
    showToast('请先选择主机', 'warning')
    return
  }
  lines.value = []
  running.value = true
  abortController.value = new AbortController()
  try {
    await imageApi.push({
      host_id: hostStore.currentHostId,
      image_ref: imageRef.value.trim(),
      registry_id: registryId.value || undefined,
      registry: registryAddr.value || undefined,
      username: username.value || undefined,
      password: password.value || undefined,
      all: pushAll.value,
    }, (line) => {
      lines.value.push(line)
    }, abortController.value.signal)
    lines.value.push('==> 推送完成')
    showToast('镜像推送完成', 'success')
    emit('pushed')
  } catch (err: unknown) {
    const e = err as Error
    if (e.name === 'AbortError') {
      lines.value.push('==> 已取消')
    } else {
      lines.value.push('ERROR: ' + e.message)
      showToast('推送失败', 'error')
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
    imageRef.value = props.imageId || ''
    registryId.value = ''
    username.value = ''
    password.value = ''
    registryAddr.value = ''
    pushAll.value = false
    lines.value = []
    running.value = false
    loadRegistries()
  }
})
</script>
