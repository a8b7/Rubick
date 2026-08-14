<template>
  <Dialog :open="open" @update:open="emit('update:open', $event)">
    <DialogContent class="sm:max-w-2xl [&>*]:min-w-0">
      <DialogHeader>
        <DialogTitle>Registry 凭据管理</DialogTitle>
        <DialogDescription>管理 Docker Hub、GHCR 及私有仓库的登录凭据，用于拉取/推送私有镜像</DialogDescription>
      </DialogHeader>

      <!-- 列表视图 -->
      <template v-if="!showForm">
        <div class="flex justify-end">
          <Button size="sm" @click="openCreate">
            <Icon icon="mdi:plus" class="size-4" />
            新增 Registry
          </Button>
        </div>

        <div v-if="loading" class="flex justify-center py-8">
          <Spinner class="size-5" />
        </div>

        <ScrollArea v-else-if="registries.length" class="h-80 rounded-md border">
          <div class="flex flex-col gap-2 p-2">
            <div
              v-for="reg in registries"
              :key="reg.id"
              class="flex items-center justify-between rounded-lg border p-3"
            >
              <div class="min-w-0">
                <div class="flex items-center gap-2">
                  <span class="font-medium truncate">{{ reg.name }}</span>
                  <Badge variant="secondary" class="shrink-0">{{ reg.server_address }}</Badge>
                </div>
                <div class="mt-1 text-xs text-muted-foreground truncate">
                  {{ reg.username ? '用户: ' + reg.username : '匿名' }}
                  <template v-if="reg.description"> · {{ reg.description }}</template>
                </div>
              </div>
              <div class="flex shrink-0 gap-1.5">
                <Button size="sm" variant="outline" :disabled="testingId === reg.id" @click="testRegistry(reg)">
                  <Spinner v-if="testingId === reg.id" class="size-3.5" />
                  <template v-else>测试</template>
                </Button>
                <Button size="sm" variant="outline" @click="openEdit(reg)">编辑</Button>
                <Button size="sm" variant="destructive" @click="removeRegistry(reg)">删除</Button>
              </div>
            </div>
          </div>
        </ScrollArea>

        <div v-else class="py-8 text-center text-muted-foreground">
          <Icon icon="mdi:registry" class="mx-auto mb-2 size-10" />
          <p>暂无 Registry，点击右上角新增</p>
        </div>
      </template>

      <!-- 表单视图 -->
      <template v-else>
        <div class="flex flex-col gap-3">
          <div class="flex flex-col gap-1.5">
            <Label>名称 *</Label>
            <Input v-model="form.name" placeholder="如 Docker Hub / GHCR / 公司私有仓库" />
          </div>
          <div class="flex flex-col gap-1.5">
            <Label>Registry 地址 *</Label>
            <Input v-model="form.server_address" placeholder="https://index.docker.io/v1/ 或 https://ghcr.io" />
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div class="flex flex-col gap-1.5">
              <Label>用户名</Label>
              <Input v-model="form.username" placeholder="可选" />
            </div>
            <div class="flex flex-col gap-1.5">
              <Label>密码</Label>
              <Input v-model="form.password" type="password" :placeholder="editingId ? '留空保持不变' : '可选'" />
            </div>
          </div>
          <div class="flex flex-col gap-1.5">
            <Label>邮箱（可选）</Label>
            <Input v-model="form.email" placeholder="可选" />
          </div>
          <div class="flex flex-col gap-1.5">
            <Label>描述</Label>
            <Input v-model="form.description" placeholder="可选" />
          </div>
        </div>

        <DialogFooter>
          <Button variant="ghost" @click="showForm = false">返回列表</Button>
          <Button :disabled="saving" @click="save">
            <Spinner v-if="saving" class="size-3.5" />
            {{ editingId ? '保存' : '创建' }}
          </Button>
        </DialogFooter>
      </template>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { Icon } from '@iconify/vue'
import { useHostStore } from '@/stores'
import { registryApi, type Registry } from '@/api'
import { showToast } from '@/utils/toast'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Badge } from '@/components/ui/badge'
import { Spinner } from '@/components/ui/spinner'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogDescription, DialogFooter } from '@/components/ui/dialog'

const props = defineProps<{ open: boolean }>()
const emit = defineEmits<{ 'update:open': [value: boolean] }>()

const hostStore = useHostStore()

const registries = ref<Registry[]>([])
const loading = ref(false)
const showForm = ref(false)
const editingId = ref('')
const saving = ref(false)
const testingId = ref('')

const form = ref({
  name: '',
  server_address: '',
  username: '',
  password: '',
  email: '',
  description: '',
})

async function loadRegistries() {
  loading.value = true
  try {
    const res = await registryApi.list()
    registries.value = res.data.data
  } catch {
    registries.value = []
  } finally {
    loading.value = false
  }
}

function resetForm() {
  form.value = {
    name: '',
    server_address: '',
    username: '',
    password: '',
    email: '',
    description: '',
  }
  editingId.value = ''
}

function openCreate() {
  resetForm()
  showForm.value = true
}

function openEdit(reg: Registry) {
  editingId.value = reg.id
  form.value = {
    name: reg.name,
    server_address: reg.server_address,
    username: reg.username || '',
    password: '',
    email: reg.email || '',
    description: reg.description || '',
  }
  showForm.value = true
}

async function save() {
  if (!form.value.name.trim()) {
    showToast('请输入名称', 'warning')
    return
  }
  if (!form.value.server_address.trim()) {
    showToast('请输入 Registry 地址', 'warning')
    return
  }
  saving.value = true
  try {
    const data = {
      name: form.value.name.trim(),
      server_address: form.value.server_address.trim(),
      username: form.value.username.trim() || undefined,
      password: form.value.password || undefined,
      email: form.value.email.trim() || undefined,
      description: form.value.description.trim() || undefined,
    }
    if (editingId.value) {
      await registryApi.update(editingId.value, data)
      showToast('Registry 更新成功', 'success')
    } else {
      await registryApi.create(data)
      showToast('Registry 创建成功', 'success')
    }
    showForm.value = false
    loadRegistries()
  } catch {
    // 错误已由拦截器提示
  } finally {
    saving.value = false
  }
}

async function testRegistry(reg: Registry) {
  testingId.value = reg.id
  try {
    const res = await registryApi.test(reg.id, hostStore.currentHostId || undefined)
    const result = res.data.data
    showToast(result.message || (result.success ? '连接成功' : '连接失败'), result.success ? 'success' : 'error')
  } catch {
    // 错误已由拦截器提示
  } finally {
    testingId.value = ''
  }
}

async function removeRegistry(reg: Registry) {
  try {
    await registryApi.remove(reg.id)
    showToast('Registry 已删除', 'success')
    loadRegistries()
  } catch {
    // 错误已由拦截器提示
  }
}

watch(() => props.open, (v) => {
  if (v) {
    showForm.value = false
    loadRegistries()
  }
})
</script>
