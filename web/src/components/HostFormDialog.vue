<template>
  <Dialog :open="visible" @update:open="(o) => emit('update:visible', o)">
    <DialogContent class="sm:max-w-lg">
      <DialogHeader>
        <DialogTitle>{{ editingHost ? '编辑主机' : '添加主机' }}</DialogTitle>
      </DialogHeader>

      <div class="flex flex-col gap-1.5">
        <Label>名称 <span class="text-destructive">*</span></Label>
        <Input v-model="form.name" type="text" placeholder="主机名称" />
      </div>

      <div class="flex flex-col gap-1.5">
        <Label>类型 <span class="text-destructive">*</span></Label>
        <Select v-model="form.type" :disabled="!!editingHost">
          <SelectTrigger class="w-full">
            <SelectValue placeholder="选择类型" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="local">本地</SelectItem>
            <SelectItem value="tcp">TCP</SelectItem>
            <SelectItem value="ssh">SSH</SelectItem>
          </SelectContent>
        </Select>
      </div>

      <template v-if="form.type !== 'local'">
        <div class="flex flex-col gap-1.5">
          <Label>主机地址</Label>
          <Input v-model="form.host" type="text" placeholder="IP 或域名" />
        </div>

        <div class="flex flex-col gap-1.5">
          <Label>Docker 端口</Label>
          <Input v-model.number="form.docker_port" type="number" :min="1" :max="65535" />
        </div>
      </template>

      <template v-if="form.type === 'ssh'">
        <div class="flex flex-col gap-1.5">
          <Label>SSH 用户</Label>
          <Input v-model="form.ssh_user" type="text" placeholder="root" />
        </div>

        <div class="flex flex-col gap-1.5">
          <Label>SSH 端口</Label>
          <Input v-model.number="form.ssh_port" type="number" :min="1" :max="65535" />
        </div>

        <div class="flex flex-col gap-1.5">
          <Label>认证方式</Label>
          <Select v-model="form.ssh_auth_type">
            <SelectTrigger class="w-full">
              <SelectValue placeholder="选择认证方式" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="password">密码</SelectItem>
              <SelectItem value="key">私钥</SelectItem>
            </SelectContent>
          </Select>
        </div>

        <div v-if="form.ssh_auth_type === 'password'" class="flex flex-col gap-1.5">
          <Label>密码</Label>
          <Input
            v-model="form.ssh_password"
            type="password"
            :placeholder="editingHost ? '留空保持原密码不变' : '请输入密码'"
          />
        </div>

        <div v-else class="flex flex-col gap-1.5">
          <Label>私钥</Label>
          <Textarea
            v-model="form.ssh_private_key"
            class="h-24"
            :placeholder="editingHost ? '留空保持原私钥不变' : ''"
          />
        </div>
      </template>

      <div class="flex flex-col gap-1.5">
        <Label>描述</Label>
        <Textarea v-model="form.description" class="h-16" />
      </div>

      <DialogFooter>
        <Button variant="ghost" @click="handleCancel">取消</Button>
        <Button :disabled="saving" @click="handleSave">
          <Spinner v-if="saving" class="size-4" />
          保存
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { ref, reactive, watch } from 'vue'
import { hostApi, type Host, type CreateHostRequest } from '@/api'
import { showToast } from '@/utils/toast'
import { useHostStore } from '@/stores'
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
import {
  Select,
  SelectTrigger,
  SelectValue,
  SelectContent,
  SelectItem,
} from '@/components/ui/select'
import { Button } from '@/components/ui/button'
import { Spinner } from '@/components/ui/spinner'

const props = defineProps<{
  visible: boolean
  host?: Host | null
}>()

const emit = defineEmits<{
  (e: 'update:visible', value: boolean): void
  (e: 'saved'): void
}>()

const hostStore = useHostStore()
const saving = ref(false)

const editingHost = ref<Host | null>(null)

const form = reactive<CreateHostRequest & { id?: string }>({
  name: '',
  type: 'local',
  host: '',
  ssh_user: '',
  ssh_auth_type: 'password',
  ssh_password: '',
  ssh_private_key: '',
  ssh_port: 22,
  docker_port: 2375,
  description: '',
})

function resetForm() {
  editingHost.value = null
  Object.assign(form, {
    name: '',
    type: 'local',
    host: '',
    ssh_user: '',
    ssh_auth_type: 'password',
    ssh_password: '',
    ssh_private_key: '',
    ssh_port: 22,
    docker_port: 2375,
    description: '',
  })
}

// 监听 visible 变化，初始化表单
watch(() => props.visible, (val) => {
  if (val) {
    if (props.host) {
      // 编辑模式
      editingHost.value = props.host
      Object.assign(form, {
        id: props.host.id,
        name: props.host.name,
        type: props.host.type,
        host: props.host.host || '',
        ssh_user: props.host.ssh_user || '',
        ssh_auth_type: props.host.ssh_auth_type || 'password',
        ssh_password: '',
        ssh_private_key: '',
        ssh_port: props.host.ssh_port || 22,
        docker_port: props.host.docker_port || 2375,
        description: props.host.description || '',
      })
    } else {
      // 新建模式
      resetForm()
    }
  }
})

function handleCancel() {
  emit('update:visible', false)
  resetForm()
}

async function handleSave() {
  if (!form.name) {
    showToast('请输入主机名称', 'warning')
    return
  }

  // 新建 SSH 主机时，密码认证方式必须提供密码
  if (!editingHost.value && form.type === 'ssh' && form.ssh_auth_type === 'password' && !form.ssh_password) {
    showToast('请输入 SSH 密码', 'warning')
    return
  }

  saving.value = true
  try {
    if (editingHost.value) {
      // 编辑模式：构建更新数据，密码为空时不更新密码字段
      const updateData = { ...form }
      if (form.ssh_auth_type === 'password' && !form.ssh_password) {
        delete updateData.ssh_password
      }
      if (form.ssh_auth_type === 'key' && !form.ssh_private_key) {
        delete updateData.ssh_private_key
      }
      await hostApi.update(editingHost.value.id, updateData)
      showToast('更新成功', 'success')
    } else {
      await hostApi.create(form)
      showToast('添加成功', 'success')
    }
    emit('update:visible', false)
    emit('saved')
    hostStore.loadHosts()
  } finally {
    saving.value = false
  }
}
</script>
