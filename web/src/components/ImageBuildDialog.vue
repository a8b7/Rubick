<template>
  <Dialog :open="open" @update:open="onOpenChange">
    <DialogContent class="sm:max-w-2xl [&>*]:min-w-0">
      <DialogHeader>
        <DialogTitle>构建镜像</DialogTitle>
        <DialogDescription>通过 Dockerfile 内容或上传构建上下文构建镜像</DialogDescription>
      </DialogHeader>

      <Tabs v-model="tab" class="w-full">
        <TabsList class="grid w-full grid-cols-2">
          <TabsTrigger value="dockerfile">Dockerfile 内容</TabsTrigger>
          <TabsTrigger value="context">上传上下文</TabsTrigger>
        </TabsList>

        <TabsContent value="dockerfile" class="flex flex-col gap-2">
          <Label>Dockerfile</Label>
          <Textarea
            v-model="dockerfileContent"
            class="w-full h-40 font-mono text-xs"
            placeholder="FROM alpine:latest&#10;RUN apk add --no-cache curl&#10;CMD [&#34;sh&#34;]"
          />
        </TabsContent>

        <TabsContent value="context" class="flex flex-col gap-2">
          <Label>构建上下文（.tar / .tar.gz / .zip）</Label>
          <Input type="file" accept=".tar,.tar.gz,.tgz,.zip" @change="onContextFile" />
          <p class="text-xs text-muted-foreground">上传包含 Dockerfile 的上下文包</p>
        </TabsContent>
      </Tabs>

      <div class="grid grid-cols-2 gap-3">
        <div class="flex flex-col gap-1.5">
          <Label>镜像标签</Label>
          <Input v-model="tagsInput" class="min-w-0" placeholder="myapp:v1, myapp:latest" />
          <p class="text-xs text-muted-foreground">多个标签用逗号分隔</p>
        </div>
        <div class="flex flex-col gap-1.5">
          <Label>Dockerfile 文件名</Label>
          <Input v-model="dockerfileName" class="min-w-0" placeholder="Dockerfile" />
        </div>
        <div class="flex flex-col gap-1.5">
          <Label>构建目标（target）</Label>
          <Input v-model="target" class="min-w-0" placeholder="可选" />
        </div>
        <div class="flex flex-col gap-1.5">
          <Label>平台（platform）</Label>
          <Input v-model="platform" class="min-w-0" placeholder="如 linux/amd64" />
        </div>
      </div>

      <div class="flex items-center gap-4">
        <div class="flex items-center gap-2">
          <Switch id="no-cache" :checked="noCache" @update:checked="(v: boolean) => noCache = v" />
          <Label for="no-cache">不使用缓存</Label>
        </div>
        <div class="flex items-center gap-2">
          <Switch id="pull" :checked="pullParent" @update:checked="(v: boolean) => pullParent = v" />
          <Label for="pull">总是拉取基础镜像</Label>
        </div>
      </div>

      <div class="flex flex-col gap-1.5">
        <Label>构建参数（每行一个，KEY=VALUE）</Label>
        <Textarea v-model="buildArgsInput" class="w-full h-16 font-mono text-xs" placeholder="VERSION=1.0.0" />
      </div>

      <StreamLog v-if="running || lines.length" :lines="lines" />

      <DialogFooter>
        <Button variant="ghost" :disabled="running" @click="close">关闭</Button>
        <Button :disabled="running || !canBuild" @click="startBuild">
          <Spinner v-if="running" class="size-3.5" />
          {{ running ? '构建中...' : '开始构建' }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useHostStore } from '@/stores'
import { imageApi } from '@/api'
import { showToast } from '@/utils/toast'
import StreamLog from '@/components/StreamLog.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { Switch } from '@/components/ui/switch'
import { Tabs, TabsList, TabsTrigger, TabsContent } from '@/components/ui/tabs'
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogDescription, DialogFooter } from '@/components/ui/dialog'
import { Spinner } from '@/components/ui/spinner'

const props = defineProps<{ open: boolean }>()
const emit = defineEmits<{
  'update:open': [value: boolean]
  built: []
}>()

const hostStore = useHostStore()

const tab = ref<'dockerfile' | 'context'>('dockerfile')
const dockerfileContent = ref('')
const contextFile = ref<File | null>(null)
const tagsInput = ref('')
const dockerfileName = ref('Dockerfile')
const target = ref('')
const platform = ref('')
const noCache = ref(false)
const pullParent = ref(false)
const buildArgsInput = ref('')

const lines = ref<string[]>([])
const running = ref(false)
const abortController = ref<AbortController | null>(null)

const canBuild = computed(() => {
  if (tab.value === 'dockerfile') return dockerfileContent.value.trim() !== ''
  return contextFile.value !== null
})

function onOpenChange(v: boolean) {
  if (!v && running.value) {
    abortController.value?.abort()
  }
  emit('update:open', v)
}

function onContextFile(e: Event) {
  const input = e.target as HTMLInputElement
  contextFile.value = input.files?.[0] || null
}

function parseTags(): string[] {
  return tagsInput.value
    .split(',')
    .map((t) => t.trim())
    .filter((t) => t !== '')
}

function parseBuildArgs(): Record<string, string> {
  const args: Record<string, string> = {}
  for (const line of buildArgsInput.value.split('\n')) {
    const trimmed = line.trim()
    if (!trimmed) continue
    const idx = trimmed.indexOf('=')
    if (idx > 0) {
      args[trimmed.slice(0, idx).trim()] = trimmed.slice(idx + 1).trim()
    }
  }
  return args
}

async function startBuild() {
  if (!hostStore.currentHostId) {
    showToast('请先选择主机', 'warning')
    return
  }

  const options = {
    tags: parseTags(),
    dockerfile: dockerfileName.value || 'Dockerfile',
    build_args: parseBuildArgs(),
    no_cache: noCache.value,
    pull: pullParent.value,
    target: target.value || undefined,
    platform: platform.value || undefined,
  }

  const formData = new FormData()
  formData.append('host_id', hostStore.currentHostId)
  formData.append('options', JSON.stringify(options))

  if (tab.value === 'dockerfile') {
    formData.append('dockerfile_content', dockerfileContent.value)
  } else if (contextFile.value) {
    formData.append('context', contextFile.value)
  } else {
    showToast('请提供 Dockerfile 内容或上传上下文', 'warning')
    return
  }

  lines.value = []
  running.value = true
  abortController.value = new AbortController()

  try {
    await imageApi.build(formData, (line) => {
      lines.value.push(line)
    }, abortController.value.signal)
    lines.value.push('==> 构建完成')
    showToast('镜像构建完成', 'success')
    emit('built')
  } catch (err: unknown) {
    const e = err as Error
    if (e.name === 'AbortError') {
      lines.value.push('==> 已取消')
    } else {
      lines.value.push('ERROR: ' + e.message)
      showToast('构建失败', 'error')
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
    tab.value = 'dockerfile'
    dockerfileContent.value = ''
    contextFile.value = null
    tagsInput.value = ''
    dockerfileName.value = 'Dockerfile'
    target.value = ''
    platform.value = ''
    noCache.value = false
    pullParent.value = false
    buildArgsInput.value = ''
    lines.value = []
    running.value = false
  }
})
</script>
