<script setup lang="ts">
import { computed } from 'vue'
import { Icon } from '@iconify/vue'
import type { Host } from '@/api'
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from '@/components/ui/dialog'
import { Button } from '@/components/ui/button'

const props = defineProps<{
  visible: boolean
  host: Host | null
}>()

const emit = defineEmits<{
  (e: 'update:visible', value: boolean): void
}>()

const getTypeLabel = (type: string): string => {
  const labels: Record<string, string> = {
    local: '本地',
    tcp: 'TCP',
    ssh: 'SSH'
  }
  return labels[type] || type
}

const getTypeIcon = (type: string): string => {
  const icons: Record<string, string> = {
    local: 'mdi:desktop-classic',
    tcp: 'mdi:server-network',
    ssh: 'mdi:server'
  }
  return icons[type] || 'mdi:server'
}

const formatDate = (dateStr: string): string => {
  if (!dateStr) return '-'
  return new Date(dateStr).toLocaleString('zh-CN')
}

const handleClose = () => {
  emit('update:visible', false)
}

const infoItems = computed(() => {
  if (!props.host) return []

  const items = [
    { label: '名称', value: props.host.name },
    { label: '类型', value: getTypeLabel(props.host.type), icon: getTypeIcon(props.host.type) },
    { label: '状态', value: props.host.is_active ? '在线' : '离线', isStatus: true, isActive: props.host.is_active },
    { label: '默认主机', value: props.host.is_default ? '是' : '否' },
  ]

  if (props.host.type !== 'local') {
    items.push({ label: '主机地址', value: props.host.host || '-' })
    items.push({ label: 'Docker 端口', value: props.host.docker_port?.toString() || '-' })
  }

  if (props.host.type === 'ssh') {
    items.push({ label: 'SSH 用户', value: props.host.ssh_user || '-' })
    items.push({ label: 'SSH 端口', value: props.host.ssh_port?.toString() || '-' })
    items.push({ label: '认证方式', value: props.host.ssh_auth_type === 'password' ? '密码' : '私钥' })
  }

  items.push({ label: '描述', value: props.host.description || '-' })
  items.push({ label: '创建时间', value: formatDate(props.host.created_at) })
  items.push({ label: '更新时间', value: formatDate(props.host.updated_at) })

  return items
})
</script>

<template>
  <Dialog :open="visible" @update:open="(o) => emit('update:visible', o)">
    <DialogContent class="sm:max-w-md">
      <DialogHeader>
        <DialogTitle>主机详情</DialogTitle>
      </DialogHeader>

      <div v-if="host" class="space-y-3">
        <div
          v-for="(item, index) in infoItems"
          :key="index"
          class="flex items-start gap-3 border-b border-border py-2 last:border-0"
        >
          <span class="w-24 shrink-0 text-sm text-muted-foreground">{{ item.label }}</span>
          <div class="flex flex-1 items-center gap-2">
            <Icon v-if="item.icon" :icon="item.icon" class="size-4 text-muted-foreground" />
            <span
              v-if="item.isStatus"
              class="flex items-center gap-1.5"
              :class="item.isActive ? 'text-emerald-500' : 'text-destructive'"
            >
              <span class="h-2 w-2 rounded-full" :class="item.isActive ? 'bg-emerald-500' : 'bg-destructive'"></span>
              {{ item.value }}
            </span>
            <span v-else class="text-sm">{{ item.value }}</span>
          </div>
        </div>
      </div>

      <DialogFooter>
        <Button @click="handleClose">关闭</Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
