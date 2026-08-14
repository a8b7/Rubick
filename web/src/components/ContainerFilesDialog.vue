<template>
  <Dialog :open="open" @update:open="emit('update:open', $event)">
    <DialogContent class="sm:max-w-2xl [&>*]:min-w-0">
      <DialogHeader>
        <DialogTitle>容器文件</DialogTitle>
        <DialogDescription>{{ containerName }} · 浏览 / 下载 / 上传容器内文件（docker cp）</DialogDescription>
      </DialogHeader>

      <!-- 路径栏 -->
      <div class="flex items-center gap-2">
        <Button size="sm" variant="outline" @click="goUp">
          <Icon icon="mdi:arrow-up" class="size-4" />
        </Button>
        <Input v-model="pathInput" class="min-w-0 flex-1 font-mono" @keyup.enter="navigate" />
        <Button size="sm" @click="navigate">
          <Icon icon="mdi:folder-open" class="size-4" />
        </Button>
        <label class="shrink-0">
          <Button size="sm" variant="outline" as-child>
            <span class="flex items-center gap-1">
              <Icon icon="mdi:upload" class="size-4" />
              上传
            </span>
          </Button>
          <input ref="fileInput" type="file" multiple class="hidden" @change="uploadFiles" />
        </label>
        <Button size="sm" variant="outline" @click="refresh">
          <Icon icon="mdi:refresh" class="size-4" />
        </Button>
      </div>

      <div v-if="loading" class="flex justify-center py-8">
        <Spinner class="size-5" />
      </div>

      <ScrollArea v-else class="h-80 rounded-md border">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>名称</TableHead>
              <TableHead class="w-24">大小</TableHead>
              <TableHead class="w-28">修改时间</TableHead>
              <TableHead class="w-24">操作</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-for="file in files" :key="file.path + '/' + file.name">
              <TableCell>
                <button class="flex items-center gap-2 text-left hover:underline" :disabled="!file.is_dir" @click="file.is_dir && enterDir(file)">
                  <Icon
                    :icon="file.is_symlink ? 'mdi:link-variant' : file.is_dir ? 'mdi:folder' : 'mdi:file-document-outline'"
                    class="size-4 shrink-0"
                    :class="file.is_dir ? 'text-amber-500' : file.is_symlink ? 'text-sky-500' : 'text-muted-foreground'"
                  />
                  <span class="truncate font-mono text-sm">{{ file.name }}</span>
                  <span v-if="file.is_symlink && file.link_target" class="text-xs text-muted-foreground">→ {{ file.link_target }}</span>
                </button>
              </TableCell>
              <TableCell class="text-xs text-muted-foreground">{{ file.is_dir ? '-' : formatSize(file.size) }}</TableCell>
              <TableCell class="text-xs text-muted-foreground">
                {{ file.mod_time ? new Date(file.mod_time * 1000).toLocaleString() : '-' }}
              </TableCell>
              <TableCell>
                <Button size="sm" variant="outline" @click="download(file)">
                  <Icon icon="mdi:download" class="size-4" />
                </Button>
              </TableCell>
            </TableRow>
          </TableBody>
        </Table>
        <div v-if="!loading && !files.length" class="py-8 text-center text-muted-foreground">
          <Icon icon="mdi:folder-open-outline" class="mx-auto mb-2 size-9" />
          <p>空目录</p>
        </div>
      </ScrollArea>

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
import { containerApi, type ContainerFile } from '@/api'
import { showToast } from '@/utils/toast'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Spinner } from '@/components/ui/spinner'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Table, TableHeader, TableBody, TableRow, TableHead, TableCell } from '@/components/ui/table'
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogDescription, DialogFooter } from '@/components/ui/dialog'

const props = defineProps<{ open: boolean; containerId: string; containerName: string }>()
const emit = defineEmits<{ 'update:open': [value: boolean] }>()

const hostStore = useHostStore()

const path = ref('/')
const pathInput = ref('/')
const files = ref<ContainerFile[]>([])
const loading = ref(false)
const fileInput = ref<HTMLInputElement | null>(null)

function formatSize(size: number): string {
  if (size < 1024) return size + ' B'
  if (size < 1024 * 1024) return (size / 1024).toFixed(1) + ' KB'
  if (size < 1024 * 1024 * 1024) return (size / 1024 / 1024).toFixed(1) + ' MB'
  return (size / 1024 / 1024 / 1024).toFixed(2) + ' GB'
}

function normalizePath(p: string): string {
  if (!p || p === '/') return '/'
  return '/' + p.replace(/^\/+|\/+$/g, '').split('/').filter(Boolean).join('/')
}

async function loadFiles() {
  if (!hostStore.currentHostId || !props.containerId) return
  loading.value = true
  try {
    const res = await containerApi.listFiles(hostStore.currentHostId, props.containerId, path.value)
    files.value = res.data.data.files
  } catch {
    // 错误已由拦截器提示
  } finally {
    loading.value = false
  }
}

function navigate() {
  path.value = normalizePath(pathInput.value)
  pathInput.value = path.value
  loadFiles()
}

function refresh() {
  pathInput.value = path.value
  loadFiles()
}

function enterDir(file: ContainerFile) {
  const next = normalizePath(path.value + '/' + file.name)
  path.value = next
  pathInput.value = next
  loadFiles()
}

function goUp() {
  if (path.value === '/') return
  const parts = path.value.split('/').filter(Boolean)
  parts.pop()
  const next = parts.length ? '/' + parts.join('/') : '/'
  path.value = next
  pathInput.value = next
  loadFiles()
}

async function download(file: ContainerFile) {
  if (!hostStore.currentHostId || !props.containerId) return
  try {
    const fullPath = normalizePath(path.value + '/' + file.name)
    const blob = await containerApi.downloadFile(hostStore.currentHostId, props.containerId, fullPath)
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = file.is_dir ? file.name + '.tar' : file.name
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    URL.revokeObjectURL(url)
  } catch {
    // 错误已由拦截器提示
  }
}

async function uploadFiles(e: Event) {
  const input = e.target as HTMLInputElement
  if (!input.files || !input.files.length) return
  if (!hostStore.currentHostId || !props.containerId) return
  try {
    await containerApi.uploadFiles(hostStore.currentHostId, props.containerId, path.value, input.files)
    showToast('文件上传成功', 'success')
    loadFiles()
  } catch {
    // 错误已由拦截器提示
  } finally {
    if (fileInput.value) {
      fileInput.value.value = ''
    }
  }
}

watch(() => props.open, (v) => {
  if (v) {
    path.value = '/'
    pathInput.value = '/'
    loadFiles()
  }
})
</script>
