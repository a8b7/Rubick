<template>
  <Dialog :open="visible" @update:open="(o) => (visible = o)">
    <DialogContent class="sm:max-w-2xl">
      <DialogHeader>
        <DialogTitle>浏览目录</DialogTitle>
      </DialogHeader>

      <div class="browser-container">
        <!-- 面包屑导航 -->
        <div class="mb-4 rounded-lg bg-muted px-3 py-2">
          <div class="flex flex-wrap items-center gap-1">
            <template v-for="(part, index) in pathParts" :key="index">
              <button
                class="text-sm text-primary hover:underline"
                @click="navigateTo(index)"
              >
                {{ part || '/' }}
              </button>
              <span v-if="index < pathParts.length - 1" class="text-muted-foreground/40">/</span>
            </template>
          </div>
        </div>

        <!-- 路径输入 -->
        <div class="mb-4 flex w-full gap-2">
          <Input
            v-model="currentPath"
            placeholder="输入路径"
            class="flex-1"
            @keyup.enter="loadDirectory"
          />
          <Button variant="outline" :disabled="loading" @click="loadDirectory">跳转</Button>
        </div>

        <!-- 文件列表 -->
        <div v-if="loading" class="flex justify-center py-8">
          <Spinner class="size-6" />
        </div>
        <Table v-else class="w-full">
          <TableBody>
            <TableRow
              v-for="file in files"
              :key="file.path"
              class="cursor-pointer"
              @dblclick="handleRowDblClick(file)"
            >
              <TableCell class="w-12">
                <Icon
                  v-if="file.is_dir"
                  icon="mdi:folder"
                  class="size-6 text-primary"
                />
                <Icon
                  v-else
                  icon="mdi:file-document-outline"
                  class="size-6 text-muted-foreground"
                />
              </TableCell>
              <TableCell>{{ file.name }}</TableCell>
              <TableCell class="w-24 text-right text-sm text-muted-foreground">
                {{ file.is_dir ? '-' : formatSize(file.size) }}
              </TableCell>
            </TableRow>
          </TableBody>
        </Table>
      </div>

      <DialogFooter>
        <Button variant="ghost" @click="visible = false">取消</Button>
        <Button @click="selectCurrentDir">选择此目录</Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { Icon } from '@iconify/vue'
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from '@/components/ui/dialog'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Spinner } from '@/components/ui/spinner'
import { Table, TableBody, TableRow, TableCell } from '@/components/ui/table'
import { composeApi, type FileInfo } from '@/api/compose'
import { showToast } from '@/utils/toast'

const props = defineProps<{
  modelValue: boolean
  hostId: string
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'select', path: string): void
}>()

const visible = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val),
})

const currentPath = ref('/')
const files = ref<FileInfo[]>([])
const loading = ref(false)

const pathParts = computed(() => {
  return currentPath.value.split('/').filter((p) => p || currentPath.value === '/')
})

watch(visible, (val) => {
  if (val && files.value.length === 0) {
    loadDirectory()
  }
})

async function loadDirectory() {
  if (!props.hostId) {
    showToast('请先选择主机', 'warning')
    return
  }

  loading.value = true
  try {
    const res = await composeApi.browseDir(props.hostId, currentPath.value)
    currentPath.value = res.data.data.path
    files.value = res.data.data.files
  } catch (error: unknown) {
    const err = error as { response?: { data?: { message?: string } } }
    showToast(err.response?.data?.message || '加载目录失败', 'error')
  } finally {
    loading.value = false
  }
}

function navigateTo(index: number) {
  const parts = currentPath.value.split('/').filter(Boolean)
  const newPath = '/' + parts.slice(0, index + 1).join('/')
  currentPath.value = newPath || '/'
  loadDirectory()
}

function handleRowDblClick(row: FileInfo) {
  if (row.is_dir) {
    currentPath.value = row.path
    loadDirectory()
  }
}

function selectCurrentDir() {
  emit('select', currentPath.value)
  visible.value = false
}

function formatSize(bytes: number): string {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

// 当 hostId 变化时重新加载
watch(
  () => props.hostId,
  () => {
    if (visible.value) {
      loadDirectory()
    }
  }
)
</script>

<style scoped>
.browser-container {
  min-height: 300px;
}
</style>
