<template>
  <Dialog :open="visible" @update:open="(o) => emit('update:visible', o)">
    <DialogContent class="sm:max-w-2xl">
      <DialogHeader>
        <DialogTitle>新建 Compose 项目</DialogTitle>
      </DialogHeader>

      <div class="flex flex-col gap-1.5">
        <Label>项目名称 <span class="text-destructive">*</span></Label>
        <Input
          v-model="form.name"
          type="text"
          placeholder="my-project"
        />
      </div>

      <div class="flex flex-col gap-1.5">
        <Label>源类型 <span class="text-destructive">*</span></Label>
        <RadioGroup v-model="form.source_type" class="flex gap-4">
          <div class="flex items-center gap-2">
            <RadioGroupItem id="source-content" value="content" />
            <Label for="source-content" class="cursor-pointer">直接输入内容</Label>
          </div>
          <div class="flex items-center gap-2">
            <RadioGroupItem id="source-directory" value="directory" />
            <Label for="source-directory" class="cursor-pointer">指定目录</Label>
          </div>
        </RadioGroup>
      </div>

      <!-- 内容模式 -->
      <template v-if="form.source_type === 'content'">
        <div class="flex flex-col gap-1.5">
          <Label>Compose 内容 <span class="text-destructive">*</span></Label>
          <Textarea
            v-model="form.content"
            class="h-64 font-mono text-sm"
            placeholder="version: '3'
services:
  web:
    image: nginx
    ports:
      - '80:80'"
          />
        </div>
      </template>

      <!-- 目录模式 -->
      <template v-else-if="form.source_type === 'directory'">
        <div class="flex flex-col gap-1.5">
          <Label>工作目录 <span class="text-destructive">*</span></Label>
          <div class="flex gap-2">
            <Input
              v-model="form.work_dir"
              type="text"
              placeholder="/path/to/project"
              class="flex-1"
            />
            <Button
              variant="outline"
              :disabled="!hostId"
              @click="showDirBrowser = true"
            >浏览</Button>
          </div>
        </div>

        <div class="flex flex-col gap-1.5">
          <Label>Compose 文件</Label>
          <!-- 选项来自目录扫描，保留原生 select 以支持动态选项与 focus 扫描 -->
          <select
            v-model="form.compose_file"
            class="flex h-8 w-full rounded-lg border border-input bg-transparent px-2.5 py-1 text-sm transition-colors outline-none focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 disabled:cursor-not-allowed disabled:opacity-50"
            :disabled="!form.work_dir"
            @focus="scanComposeFiles"
          >
            <option value="">选择 compose 文件</option>
            <option v-for="file in composeFiles" :key="file" :value="file">{{ file }}</option>
          </select>
          <p class="text-xs text-muted-foreground">留空则默认使用 docker-compose.yml</p>
        </div>

        <div class="flex flex-col gap-1.5">
          <Label>环境变量文件</Label>
          <select
            v-model="form.env_file"
            class="flex h-8 w-full rounded-lg border border-input bg-transparent px-2.5 py-1 text-sm transition-colors outline-none focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 disabled:cursor-not-allowed disabled:opacity-50"
            :disabled="!form.work_dir"
            @focus="scanComposeFiles"
          >
            <option value="">选择环境变量文件（可选）</option>
            <option v-for="file in envFiles" :key="file" :value="file">{{ file }}</option>
          </select>
        </div>

        <div class="flex items-center gap-3">
          <Separator class="flex-1" />
          <span class="text-xs text-muted-foreground">或者上传目录</span>
          <Separator class="flex-1" />
        </div>

        <div class="flex flex-col gap-1.5">
          <Label>上传目录</Label>
          <DirectoryUpload
            ref="uploadRef"
            :host-id="hostId"
            :initial-path="form.work_dir"
            @browse="showDirBrowser = true"
            @success="handleUploadSuccess"
          />
        </div>
      </template>

      <DialogFooter>
        <Button variant="ghost" @click="handleCancel">取消</Button>
        <Button :disabled="saving" @click="handleSave">
          <Spinner v-if="saving" class="size-4" />
          创建
        </Button>
      </DialogFooter>

      <!-- 目录浏览对话框 -->
      <DirBrowser
        v-model="showDirBrowser"
        :host-id="hostId"
        @select="handleDirSelect"
      />
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { ref, reactive, watch } from 'vue'
import { composeApi } from '@/api'
import { showToast } from '@/utils/toast'
import DirBrowser from '@/components/DirBrowser.vue'
import DirectoryUpload from '@/components/DirectoryUpload.vue'
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { Label } from '@/components/ui/label'
import { Button } from '@/components/ui/button'
import { Spinner } from '@/components/ui/spinner'
import { Separator } from '@/components/ui/separator'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'

const props = defineProps<{
  visible: boolean
  hostId: string
}>()

const emit = defineEmits<{
  (e: 'update:visible', value: boolean): void
  (e: 'saved'): void
}>()

const saving = ref(false)
const showDirBrowser = ref(false)
const uploadRef = ref<InstanceType<typeof DirectoryUpload>>()
const composeFiles = ref<string[]>([])
const envFiles = ref<string[]>([])

const form = reactive({
  name: '',
  source_type: 'content' as 'content' | 'directory',
  content: '',
  work_dir: '',
  compose_file: '',
  env_file: '',
})

function resetForm() {
  Object.assign(form, {
    name: '',
    source_type: 'content',
    content: '',
    work_dir: '',
    compose_file: '',
    env_file: '',
  })
  composeFiles.value = []
  envFiles.value = []
}

watch(() => props.visible, (val) => {
  if (val) {
    resetForm()
  }
})

async function scanComposeFiles() {
  if (!props.hostId || !form.work_dir) return

  try {
    const res = await composeApi.scanComposeFiles(props.hostId, form.work_dir)
    composeFiles.value = res.data.data.compose_files
    envFiles.value = res.data.data.env_files

    if (composeFiles.value.length === 0) {
      showToast('未在该目录中找到 compose 文件', 'warning')
    }
  } catch (error: unknown) {
    const err = error as { response?: { data?: { message?: string } } }
    showToast(err.response?.data?.message || '扫描目录失败', 'error')
  }
}

function handleDirSelect(path: string) {
  form.work_dir = path
  if (uploadRef.value) {
    uploadRef.value.setTargetPath(path)
  }
  scanComposeFiles()
}

function handleUploadSuccess(path: string) {
  form.work_dir = path
  scanComposeFiles()
}

function handleCancel() {
  emit('update:visible', false)
  resetForm()
}

async function handleSave() {
  if (!form.name) {
    showToast('请输入项目名称', 'warning')
    return
  }

  if (form.source_type === 'content') {
    if (!form.content) {
      showToast('请输入 Compose 内容', 'warning')
      return
    }
  } else if (form.source_type === 'directory') {
    if (!form.work_dir) {
      showToast('请指定工作目录', 'warning')
      return
    }
  }

  saving.value = true
  try {
    const data = {
      name: form.name,
      host_id: props.hostId,
      source_type: form.source_type,
      content: form.source_type === 'content' ? form.content : undefined,
      work_dir: form.source_type === 'directory' ? form.work_dir : undefined,
      compose_file: form.source_type === 'directory' && form.compose_file ? form.compose_file : undefined,
      env_file: form.source_type === 'directory' && form.env_file ? form.env_file : undefined,
    }

    await composeApi.create(data as unknown as Parameters<typeof composeApi.create>[0])
    showToast('创建成功', 'success')
    emit('update:visible', false)
    emit('saved')
  } catch (error: unknown) {
    const err = error as { response?: { data?: { message?: string } } }
    showToast(err.response?.data?.message || '创建失败', 'error')
  } finally {
    saving.value = false
  }
}
</script>
