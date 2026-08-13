<template>
  <div class="page-container">
    <Card class="shadow-xl">
      <CardContent class="p-6">
        <div class="mb-4 flex items-center gap-4">
          <Button variant="ghost" @click="$router.back()">
            <Icon icon="mdi:arrow-left" class="size-5" />
            返回
          </Button>
          <h2 class="text-lg font-semibold">{{ isEdit ? '编辑项目' : '新建项目' }}</h2>
        </div>

        <div class="max-w-3xl">
          <div class="mb-4 flex flex-col gap-1.5">
            <Label>项目名称 <span class="text-destructive">*</span></Label>
            <Input
              v-model="form.name"
              type="text"
              placeholder="my-project"
              :disabled="isEdit"
            />
          </div>

          <div class="mb-4 flex flex-col gap-1.5">
            <Label>主机 <span class="text-destructive">*</span></Label>
            <select
              v-model="form.host_id"
              class="h-9 w-full rounded-md border border-input bg-background px-3 text-sm"
              :disabled="isEdit"
            >
              <option value="" disabled>选择主机</option>
              <option v-for="h in hostStore.hosts" :key="h.id" :value="h.id">{{ h.name }}</option>
            </select>
          </div>

          <div v-if="!isEdit" class="mb-4 flex flex-col gap-1.5">
            <Label>源类型 <span class="text-destructive">*</span></Label>
            <div class="flex gap-4">
              <label class="flex cursor-pointer items-center gap-2">
                <input type="radio" v-model="form.source_type" value="content" class="size-4" />
                <span>直接输入内容</span>
              </label>
              <label class="flex cursor-pointer items-center gap-2">
                <input type="radio" v-model="form.source_type" value="directory" class="size-4" />
                <span>指定目录</span>
              </label>
            </div>
          </div>

          <!-- 内容模式 -->
          <template v-if="form.source_type === 'content'">
            <div class="mb-4 flex flex-col gap-1.5">
              <Label>Compose 内容 <span class="text-destructive">*</span></Label>
              <Textarea
                v-model="form.content"
                class="h-80 font-mono"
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
            <div class="mb-4 flex flex-col gap-1.5">
              <Label>工作目录 <span class="text-destructive">*</span></Label>
              <div class="flex w-full gap-2">
                <Input
                  v-model="form.work_dir"
                  type="text"
                  placeholder="/path/to/project"
                  class="flex-1"
                />
                <Button
                  :disabled="!form.host_id"
                  @click="showDirBrowser = true"
                >浏览</Button>
              </div>
            </div>

            <div class="mb-4 flex flex-col gap-1.5">
              <Label>Compose 文件</Label>
              <select
                v-model="form.compose_file"
                class="h-9 w-full rounded-md border border-input bg-background px-3 text-sm"
                :disabled="!form.work_dir"
                @focus="scanComposeFiles"
              >
                <option value="">选择 compose 文件</option>
                <option v-for="file in composeFiles" :key="file" :value="file">{{ file }}</option>
              </select>
              <p class="text-xs text-muted-foreground">留空则默认使用 docker-compose.yml</p>
            </div>

            <div class="mb-4 flex flex-col gap-1.5">
              <Label>环境变量文件</Label>
              <select
                v-model="form.env_file"
                class="h-9 w-full rounded-md border border-input bg-background px-3 text-sm"
                :disabled="!form.work_dir"
                @focus="scanComposeFiles"
              >
                <option value="">选择环境变量文件（可选）</option>
                <option v-for="file in envFiles" :key="file" :value="file">{{ file }}</option>
              </select>
            </div>

            <div class="relative my-4 flex items-center">
              <Separator class="flex-1" />
              <span class="px-3 text-xs text-muted-foreground">或者上传目录</span>
              <Separator class="flex-1" />
            </div>

            <div class="mb-4 flex flex-col gap-1.5">
              <Label>上传目录</Label>
              <DirectoryUpload
                ref="uploadRef"
                :host-id="form.host_id"
                :initial-path="form.work_dir"
                @browse="showDirBrowser = true"
                @success="handleUploadSuccess"
              />
            </div>
          </template>

          <div class="mt-6 flex gap-2">
            <Button :disabled="saving" @click="save">
              <Spinner v-if="saving" class="size-4" />
              保存
            </Button>
            <Button variant="ghost" @click="$router.back()">取消</Button>
          </div>
        </div>
      </CardContent>
    </Card>

    <!-- 目录浏览对话框 -->
    <DirBrowser
      v-model="showDirBrowser"
      :host-id="form.host_id"
      @select="handleDirSelect"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Icon } from '@iconify/vue'
import { useHostStore } from '@/stores'
import { composeApi } from '@/api'
import { showToast } from '@/utils/toast'
import DirBrowser from '@/components/DirBrowser.vue'
import DirectoryUpload from '@/components/DirectoryUpload.vue'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { Label } from '@/components/ui/label'
import { Separator } from '@/components/ui/separator'
import { Spinner } from '@/components/ui/spinner'

const route = useRoute()
const router = useRouter()
const hostStore = useHostStore()

const isEdit = computed(() => !!route.params.id)
const saving = ref(false)
const showDirBrowser = ref(false)
const uploadRef = ref<InstanceType<typeof DirectoryUpload>>()
const composeFiles = ref<string[]>([])
const envFiles = ref<string[]>([])

const form = reactive({
  name: '',
  host_id: '',
  source_type: 'content' as 'content' | 'directory',
  content: '',
  work_dir: '',
  compose_file: '',
  env_file: '',
})

onMounted(async () => {
  await hostStore.loadHosts()

  if (isEdit.value) {
    try {
      const res = await composeApi.get(route.params.id as string)
      const project = res.data.data
      form.name = project.name
      form.host_id = project.host_id
      form.source_type = project.source_type || 'content'
      form.content = project.content || ''
      form.work_dir = project.work_dir || ''
      form.compose_file = project.compose_file || ''
      form.env_file = project.env_file || ''
    } catch {
      router.back()
    }
  } else if (hostStore.currentHostId) {
    form.host_id = hostStore.currentHostId
  }
})

async function scanComposeFiles() {
  if (!form.host_id || !form.work_dir) return

  try {
    const res = await composeApi.scanComposeFiles(form.host_id, form.work_dir)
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
  // 自动扫描 compose 文件
  scanComposeFiles()
}

function handleUploadSuccess(path: string) {
  form.work_dir = path
  scanComposeFiles()
}

async function save() {
  // 验证必填字段
  if (!form.name) {
    showToast('请输入项目名称', 'warning')
    return
  }
  if (!form.host_id) {
    showToast('请选择主机', 'warning')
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
    const data: Record<string, unknown> = {
      name: form.name,
      host_id: form.host_id,
      source_type: form.source_type,
    }

    if (form.source_type === 'content') {
      data.content = form.content
    } else {
      data.work_dir = form.work_dir
      if (form.compose_file) data.compose_file = form.compose_file
      if (form.env_file) data.env_file = form.env_file
    }

    if (isEdit.value) {
      await composeApi.update(route.params.id as string, data as Parameters<typeof composeApi.update>[1])
      showToast('更新成功', 'success')
    } else {
      await composeApi.create(data as unknown as Parameters<typeof composeApi.create>[0])
      showToast('创建成功', 'success')
    }
    router.push('/compose')
  } catch (error: unknown) {
    const err = error as { response?: { data?: { message?: string } } }
    showToast(err.response?.data?.message || '保存失败', 'error')
  } finally {
    saving.value = false
  }
}
</script>
