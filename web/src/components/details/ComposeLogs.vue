<template>
  <div class="compose-logs">
    <div v-if="!project" class="flex justify-center py-8">
      <Spinner class="size-6" />
    </div>

    <template v-else>
      <!-- 项目未运行时显示提示 -->
      <div v-if="project.status !== 'running'" class="log-disabled bg-muted rounded-lg">
        <div class="py-16 text-center">
          <Icon icon="mdi:text-box-outline" class="mb-4 size-16 text-muted-foreground/40" />
          <p class="mb-4 text-muted-foreground/60">项目未运行，无法查看实时日志</p>
          <Button
            size="sm"
            :disabled="operating"
            @click="handleUp"
          >
            <Spinner v-if="operating" class="size-4" />
            <Icon v-else icon="mdi:play" />
            启动项目
          </Button>
        </div>
      </div>

      <!-- 实时日志 -->
      <LogViewer
        v-else
        :ws-url="wsUrl"
        :auto-scroll="true"
      />
    </template>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { Icon } from '@iconify/vue'
import { composeApi, type ComposeProject } from '@/api'
import { showToast } from '@/utils/toast'
import LogViewer from '@/components/LogViewer.vue'
import { Button } from '@/components/ui/button'
import { Spinner } from '@/components/ui/spinner'

const props = defineProps<{
  hostId: string
  projectId: string
}>()

const project = ref<ComposeProject | null>(null)
const operating = ref(false)

const wsUrl = computed(() => {
  if (!project.value || project.value.status !== 'running') {
    return ''
  }
  const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
  const host = window.location.host
  return `${protocol}//${host}/api/v1/ws/compose/${props.projectId}/logs`
})

async function loadProject() {
  try {
    const res = await composeApi.get(props.projectId)
    project.value = res.data.data
  } catch {
    project.value = null
  }
}

async function handleUp() {
  operating.value = true
  try {
    await composeApi.up(props.projectId, { detach: true })
    showToast('项目已启动', 'success')
    await loadProject()
  } finally {
    operating.value = false
  }
}

watch(() => props.projectId, loadProject)

onMounted(loadProject)
</script>

<style scoped>
.compose-logs {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-height: 300px;
}

.log-disabled {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
}
</style>
