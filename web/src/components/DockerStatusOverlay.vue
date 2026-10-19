<template>
  <!-- 仅 App 模式且检测到本地 Docker 不可用时渲染；其余情况不产生任何 DOM -->
  <div
    v-if="visible"
    class="fixed inset-0 z-50 flex items-center justify-center bg-background/95 backdrop-blur-sm"
  >
    <Card class="w-full max-w-md">
      <CardContent class="flex flex-col items-center gap-4 p-8 text-center">
        <!-- Docker 图标 -->
        <div class="flex size-16 items-center justify-center rounded-full bg-muted">
          <Icon icon="mdi:docker" class="size-9 text-muted-foreground" />
        </div>

        <CardTitle class="text-lg">未检测到 Docker 服务</CardTitle>

        <!-- 后端返回的引导文案 -->
        <p class="text-sm text-muted-foreground">{{ hint }}</p>

        <!-- 次级说明 -->
        <p class="text-xs text-muted-foreground/80">
          请先启动 Docker Desktop 或 OrbStack，待其完全就绪后重新检测
        </p>

        <!-- 重新检测（loading 态） -->
        <Button class="mt-2" :disabled="rechecking" @click="recheck">
          <Spinner v-if="rechecking" class="size-4" />
          <Icon v-else icon="mdi:refresh" class="size-4" />
          {{ rechecking ? '检测中…' : '重新检测' }}
        </Button>

        <!-- 实际使用的 socket 路径（辅助排查） -->
        <p v-if="socket" class="font-mono text-xs text-muted-foreground/60">{{ socket }}</p>
      </CardContent>
    </Card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { Icon } from '@iconify/vue'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardTitle } from '@/components/ui/card'
import { Spinner } from '@/components/ui/spinner'
import { dockerApi, type DockerStatus } from '@/api'
import { getAppEnv } from '@/api/request'

// 遮罩可见性：浏览器模式恒为 false，行为与现状完全一致
const visible = ref(false)
const hint = ref('未检测到 Docker 服务，请启动 Docker Desktop 或 OrbStack')
const socket = ref('')
const rechecking = ref(false)

// 调用 docker-status 并按结果切换遮罩
async function check() {
  const { data: res } = await dockerApi.status()
  const status: DockerStatus | undefined = res.data
  if (status?.available) {
    visible.value = false
    return
  }
  if (status?.hint) hint.value = status.hint
  socket.value = status?.socket || ''
  visible.value = true
}

// 重新检测：复用同一探测逻辑，成功后遮罩消失
async function recheck() {
  rechecking.value = true
  try {
    await check()
  } catch {
    // 探测请求本身失败视为不可用，保持遮罩展示
    visible.value = true
  } finally {
    rechecking.value = false
  }
}

// 挂载后探测环境：App 模式自动检测一次（浏览器模式 getAppEnv 返回 null，不发起请求）
onMounted(async () => {
  const env = await getAppEnv()
  if (!env) return
  check().catch(() => {
    // 后端不可达时也显示引导层，避免用户停留在无反馈页面
    visible.value = true
  })
})
</script>
