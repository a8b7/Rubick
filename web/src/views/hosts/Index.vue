<template>
  <div class="page-container">
    <Card class="shadow-xl py-0">
      <CardContent class="p-6">
        <div class="mb-4 flex items-center justify-between">
          <CardTitle>主机列表</CardTitle>
          <Button @click="showDialog = true">添加主机</Button>
        </div>

        <div v-if="hostStore.loading" class="flex justify-center py-8">
          <Spinner class="size-6" />
        </div>
        <Table v-else>
          <TableHeader>
            <TableRow>
              <TableHead>名称</TableHead>
              <TableHead>类型</TableHead>
              <TableHead>地址</TableHead>
              <TableHead>状态</TableHead>
              <TableHead>操作</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-for="host in hostStore.hosts" :key="host.id">
              <TableCell>{{ host.name }}</TableCell>
              <TableCell>
                <Badge
                  :class="host.type === 'local' ? 'border-emerald-500/20 bg-emerald-500/10 text-emerald-600' : ''"
                >
                  {{ host.type }}
                </Badge>
              </TableCell>
              <TableCell>{{ host.host || '-' }}</TableCell>
              <TableCell>
                <Badge
                  :class="host.is_active ? 'border-emerald-500/20 bg-emerald-500/10 text-emerald-600' : 'border-destructive/20 bg-destructive/10 text-destructive'"
                >
                  {{ host.is_active ? '活跃' : '离线' }}
                </Badge>
              </TableCell>
              <TableCell>
                <div class="flex gap-2">
                  <Button size="sm" variant="outline" @click="testConnection(host)">测试</Button>
                  <Button size="sm" @click="editHost(host)">编辑</Button>
                  <Button size="sm" variant="destructive" @click="deleteHost(host)">删除</Button>
                </div>
              </TableCell>
            </TableRow>
          </TableBody>
        </Table>
      </CardContent>
    </Card>

    <!-- 添加/编辑主机对话框 -->
    <Dialog :open="showDialog" @update:open="(o) => showDialog = o">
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
          <Select v-model="form.type">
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
            <Input v-model.number="form.docker_port" type="number" min="1" max="65535" />
          </div>
        </template>

        <template v-if="form.type === 'ssh'">
          <div class="flex flex-col gap-1.5">
            <Label>SSH 用户</Label>
            <Input v-model="form.ssh_user" type="text" placeholder="root" />
          </div>

          <div class="flex flex-col gap-1.5">
            <Label>SSH 端口</Label>
            <Input v-model.number="form.ssh_port" type="number" min="1" max="65535" />
          </div>

          <div class="flex flex-col gap-1.5">
            <Label>认证方式</Label>
            <Select v-model="form.ssh_auth_type">
              <SelectTrigger class="w-full">
                <SelectValue />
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
            <Textarea v-model="form.ssh_private_key" class="h-24" />
          </div>
        </template>

        <div class="flex flex-col gap-1.5">
          <Label>描述</Label>
          <Textarea v-model="form.description" class="h-16" />
        </div>

        <DialogFooter>
          <Button variant="ghost" @click="showDialog = false">取消</Button>
          <Button :disabled="saving" @click="saveHost">
            <Spinner v-if="saving" class="size-3.5" />
            保存
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <Confirm ref="confirmRef" />
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, watch } from 'vue'
import { useHostStore } from '@/stores'
import { hostApi, type Host, type CreateHostRequest } from '@/api'
import { showToast } from '@/utils/toast'
import Confirm from '@/components/Confirm.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { Label } from '@/components/ui/label'
import { Select, SelectTrigger, SelectValue, SelectContent, SelectItem } from '@/components/ui/select'
import { Card, CardContent, CardTitle } from '@/components/ui/card'
import { Table, TableHeader, TableBody, TableRow, TableHead, TableCell } from '@/components/ui/table'
import { Badge } from '@/components/ui/badge'
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogFooter } from '@/components/ui/dialog'
import { Spinner } from '@/components/ui/spinner'

const hostStore = useHostStore()
const showDialog = ref(false)
const saving = ref(false)
const editingHost = ref<Host | null>(null)
const confirmRef = ref<InstanceType<typeof Confirm> | null>(null)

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

watch(showDialog, (val) => {
  if (!val) {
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
})

function editHost(host: Host) {
  editingHost.value = host
  Object.assign(form, {
    id: host.id,
    name: host.name,
    type: host.type,
    host: host.host || '',
    ssh_user: host.ssh_user || '',
    ssh_auth_type: host.ssh_auth_type || 'password',
    ssh_password: '',
    ssh_private_key: '',
    ssh_port: host.ssh_port || 22,
    docker_port: host.docker_port || 2375,
    description: host.description || '',
  })
  showDialog.value = true
}

async function saveHost() {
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
    showDialog.value = false
    hostStore.loadHosts()
  } finally {
    saving.value = false
  }
}

async function testConnection(host: Host) {
  try {
    const res = await hostApi.test(host.id)
    if (res.data.data.success) {
      showToast('连接成功', 'success')
    } else {
      showToast(res.data.data.message || '连接失败', 'error')
    }
  } catch {
    // 错误已在拦截器处理
  }
}

async function deleteHost(host: Host) {
  const result = await confirmRef.value?.confirm({
    title: '删除确认',
    message: `确定删除主机 "${host.name}"?`,
    type: 'danger'
  })
  if (result && result.confirmed) {
    await hostApi.delete(host.id)
    showToast('删除成功', 'success')
    hostStore.loadHosts()
  }
}
</script>
