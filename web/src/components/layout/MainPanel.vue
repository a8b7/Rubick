<template>
  <div class="main-panel flex h-full flex-1 flex-col overflow-hidden bg-muted">
    <!-- 空状态 -->
    <div
      v-if="!resourceStore.selection"
      class="flex flex-1 flex-col items-center justify-center text-muted-foreground/60"
    >
      <Icon icon="mdi:cursor-default-click" class="mb-4 size-20" />
      <p class="text-lg">从左侧选择一个资源</p>
      <p class="mt-2 text-sm">展开主机查看容器、镜像、卷和网络</p>
    </div>

    <!-- 详情内容 -->
    <template v-else>
      <!-- 面包屑导航 -->
      <div class="flex h-[50px] items-center border-b border-border bg-card px-4">
        <div class="flex items-center gap-2 text-sm">
          <Icon :icon="getTypeIcon()" class="size-5" :class="getTypeIconColor()" />
          <span class="font-medium">{{ getHostName() }}</span>
          <Icon icon="mdi:chevron-right" class="size-4 text-muted-foreground/60" />
          <span class="text-muted-foreground">{{ getTypeLabel() }}</span>
          <Icon icon="mdi:chevron-right" class="size-4 text-muted-foreground/60" />
          <span class="text-primary">{{ resourceStore.selection.name }}</span>
        </div>

        <!-- 刷新按钮 -->
        <Button variant="ghost" size="sm" class="ml-auto" @click="handleRefresh">
          <Icon icon="mdi:refresh" :class="{ 'animate-spin': refreshing }" />
        </Button>
      </div>

      <!-- Tab 切换器 -->
      <TabSwitcher
        v-model="activeTab"
        :type="resourceStore.selection.type"
      />

      <!-- 详情面板 -->
      <DetailPanel
        :tab="activeTab"
        :selection="resourceStore.selection"
        :key="panelKey"
      />
    </template>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { Icon } from '@iconify/vue'
import { useResourceStore, useHostStore } from '@/stores'
import { Button } from '@/components/ui/button'
import TabSwitcher from './TabSwitcher.vue'
import DetailPanel from './DetailPanel.vue'

const resourceStore = useResourceStore()
const hostStore = useHostStore()

const activeTab = ref<'detail' | 'stats' | 'logs' | 'terminal'>('detail')
const refreshing = ref(false)

// 用于强制刷新详情面板
const panelKey = computed(() => {
  const sel = resourceStore.selection
  return sel ? `${sel.hostId}:${sel.type}:${sel.id}:${activeTab.value}` : ''
})

// 当选中项变化时重置 Tab
watch(() => resourceStore.selection, (newSel, oldSel) => {
  if (newSel?.id !== oldSel?.id || newSel?.type !== oldSel?.type) {
    activeTab.value = 'detail'
  }
})

function getHostName(): string {
  const hostId = resourceStore.selection?.hostId
  if (!hostId) return ''
  const host = hostStore.hosts.find(h => h.id === hostId)
  return host?.name || 'Unknown'
}

function getTypeIcon(): string {
  switch (resourceStore.selection?.type) {
    case 'host':
      return 'mdi:server'
    case 'container':
      return 'mdi:cube-outline'
    case 'image':
      return 'mdi:image-outline'
    case 'volume':
      return 'mdi:folder-outline'
    case 'network':
      return 'mdi:lan'
    case 'compose':
      return 'mdi:file-document-outline'
    default:
      return 'mdi:file-outline'
  }
}

// 资源类型对应的图标颜色（映射到 shadcn 语义色 / Tailwind 色）
function getTypeIconColor(): string {
  switch (resourceStore.selection?.type) {
    case 'host':
      return 'text-primary'
    case 'container':
      return 'text-blue-500'
    case 'image':
      return 'text-amber-500'
    case 'volume':
      return 'text-emerald-500'
    case 'network':
      return 'text-muted-foreground'
    case 'compose':
      return 'text-muted-foreground'
    default:
      return 'text-muted-foreground'
  }
}

function getTypeLabel(): string {
  switch (resourceStore.selection?.type) {
    case 'host':
      return '主机'
    case 'container':
      return '容器'
    case 'image':
      return '镜像'
    case 'volume':
      return '卷'
    case 'network':
      return '网络'
    case 'compose':
      return 'Compose'
    default:
      return '资源'
  }
}

async function handleRefresh() {
  const hostId = resourceStore.selection?.hostId
  if (!hostId) return

  refreshing.value = true
  try {
    await resourceStore.refreshHostResources(hostId)
  } finally {
    refreshing.value = false
  }
}
</script>
