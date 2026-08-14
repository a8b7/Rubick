<template>
  <div class="flex h-screen">
    <!-- 左侧栏 -->
    <SidebarLeft
      @add-host="showHostDialog = true"
      @select="handleSelect"
      @create-compose="handleCreateCompose"
      @pull-image="(hostId) => openDialog('pull', hostId)"
      @build-image="(hostId) => openDialog('build', hostId)"
      @manage-registry="(hostId) => openDialog('registry', hostId)"
      @batch-containers="(hostId) => openDialog('batch', hostId)"
    />

    <!-- 右侧主面板 -->
    <MainPanel />

    <!-- 主机表单对话框 -->
    <HostFormDialog
      v-model:visible="showHostDialog"
      :host="editingHost"
      @saved="handleHostSaved"
    />

    <!-- Compose 项目表单对话框 -->
    <ComposeFormDialog
      v-model:visible="showComposeDialog"
      :host-id="creatingComposeHostId"
      @saved="handleComposeSaved"
    />

    <!-- 模块级操作对话框（镜像：拉取/构建/Registry；容器：批量操作） -->
    <ImagePullDialog
      :open="dialog === 'pull'"
      @update:open="(o) => !o && (dialog = '')"
      @pulled="refreshAfterDialog"
    />
    <ImageBuildDialog
      :open="dialog === 'build'"
      @update:open="(o) => !o && (dialog = '')"
      @built="refreshAfterDialog"
    />
    <RegistryManageDialog
      :open="dialog === 'registry'"
      @update:open="(o) => !o && (dialog = '')"
    />
    <ContainerBatchDialog
      :open="dialog === 'batch'"
      :host-id="dialogHostId"
      @update:open="(o) => !o && (dialog = '')"
    />

    <!-- Toast 组件 -->
    <Toast />

    <!-- 确认对话框 -->
    <Confirm />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useHostStore, useResourceStore, type ResourceType } from '@/stores'
import Toast from '@/components/Toast.vue'
import Confirm from '@/components/Confirm.vue'
import HostFormDialog from '@/components/HostFormDialog.vue'
import ComposeFormDialog from '@/components/ComposeFormDialog.vue'
import ImagePullDialog from '@/components/ImagePullDialog.vue'
import ImageBuildDialog from '@/components/ImageBuildDialog.vue'
import RegistryManageDialog from '@/components/RegistryManageDialog.vue'
import ContainerBatchDialog from '@/components/ContainerBatchDialog.vue'
import SidebarLeft from '@/components/layout/SidebarLeft.vue'
import MainPanel from '@/components/layout/MainPanel.vue'
import type { Host } from '@/api'

const hostStore = useHostStore()
const resourceStore = useResourceStore()

const showHostDialog = ref(false)
const editingHost = ref<Host | null>(null)
const showComposeDialog = ref(false)
const creatingComposeHostId = ref<string>('')

// 模块级操作对话框状态
const dialog = ref<'pull' | 'build' | 'registry' | 'batch' | ''>('')
const dialogHostId = ref<string>('')

function openDialog(type: 'pull' | 'build' | 'registry' | 'batch', hostId: string) {
  dialogHostId.value = hostId
  dialog.value = type
}

function refreshAfterDialog() {
  if (dialogHostId.value) {
    resourceStore.refreshHostResources(dialogHostId.value)
  }
}

function handleSelect(selection: { hostId: string; type: string; id: string; name: string }) {
  resourceStore.setSelection({
    ...selection,
    type: selection.type as ResourceType,
  })
}

function handleHostSaved() {
  editingHost.value = null
}

function handleCreateCompose(hostId: string) {
  creatingComposeHostId.value = hostId
  showComposeDialog.value = true
}

function handleComposeSaved() {
  creatingComposeHostId.value = ''
  // 刷新资源
  const hostId = resourceStore.selectedHostId
  if (hostId) {
    resourceStore.refreshHostResources(hostId)
  }
}

onMounted(() => {
  hostStore.init()
})
</script>

<style>
/* 全局过渡动画 */
.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.2s ease;
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}
</style>
