<template>
  <div class="page-container">
    <Card class="shadow-xl py-0">
      <CardContent class="p-6">
        <div class="mb-4 flex items-center justify-between">
          <CardTitle>镜像列表</CardTitle>
          <div class="flex gap-2">
            <Button variant="outline" @click="showPullDialog = true">拉取镜像</Button>
            <Button @click="refresh">刷新</Button>
          </div>
        </div>

        <div v-if="loading" class="flex justify-center py-8">
          <Spinner class="size-6" />
        </div>
        <Table v-else>
          <TableHeader>
            <TableRow>
              <TableHead>仓库标签</TableHead>
              <TableHead>大小</TableHead>
              <TableHead>创建时间</TableHead>
              <TableHead>操作</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-for="image in images" :key="image.id">
              <TableCell>{{ image.repo_tags?.join(', ') || '<none>' }}</TableCell>
              <TableCell>{{ formatSize(image.size) }}</TableCell>
              <TableCell>{{ new Date(image.created * 1000).toLocaleString() }}</TableCell>
              <TableCell>
                <Button size="sm" variant="destructive" @click="removeImage(image)">删除</Button>
              </TableCell>
            </TableRow>
          </TableBody>
        </Table>
      </CardContent>
    </Card>

    <!-- 拉取镜像对话框 -->
    <Dialog :open="showPullDialog" @update:open="(o) => showPullDialog = o">
      <DialogContent>
        <DialogHeader>
          <DialogTitle>拉取镜像</DialogTitle>
        </DialogHeader>

        <div class="flex flex-col gap-1.5">
          <Label>镜像名称</Label>
          <Input
            v-model="pullImageName"
            type="text"
            placeholder="nginx:latest"
          />
        </div>

        <DialogFooter>
          <Button variant="ghost" @click="showPullDialog = false">取消</Button>
          <Button :disabled="pulling" @click="pullImage">
            <Spinner v-if="pulling" class="size-3.5" />
            拉取
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <Confirm ref="confirmRef" />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, watch } from 'vue'
import { useHostStore } from '@/stores'
import { imageApi, type Image } from '@/api'
import { showToast } from '@/utils/toast'
import Confirm from '@/components/Confirm.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Card, CardContent, CardTitle } from '@/components/ui/card'
import { Table, TableHeader, TableBody, TableRow, TableHead, TableCell } from '@/components/ui/table'
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogFooter } from '@/components/ui/dialog'
import { Spinner } from '@/components/ui/spinner'

const hostStore = useHostStore()
const images = ref<Image[]>([])
const loading = ref(false)
const showPullDialog = ref(false)
const pullImageName = ref('')
const pulling = ref(false)
const confirmRef = ref<InstanceType<typeof Confirm> | null>(null)

function formatSize(size: number): string {
  if (size < 1024 * 1024) return (size / 1024).toFixed(2) + ' KB'
  if (size < 1024 * 1024 * 1024) return (size / 1024 / 1024).toFixed(2) + ' MB'
  return (size / 1024 / 1024 / 1024).toFixed(2) + ' GB'
}

async function loadImages() {
  if (!hostStore.currentHostId) return
  loading.value = true
  try {
    const res = await imageApi.list(hostStore.currentHostId)
    images.value = res.data.data
  } finally {
    loading.value = false
  }
}

function refresh() {
  loadImages()
}

async function pullImage() {
  if (!pullImageName.value) {
    showToast('请输入镜像名称', 'warning')
    return
  }
  pulling.value = true
  try {
    await imageApi.pull(hostStore.currentHostId, pullImageName.value)
    showToast('镜像拉取成功', 'success')
    showPullDialog.value = false
    pullImageName.value = ''
    loadImages()
  } finally {
    pulling.value = false
  }
}

async function removeImage(image: Image) {
  const result = await confirmRef.value?.confirm({
    title: '删除确认',
    message: `确定删除镜像 "${image.repo_tags?.join(', ') || image.id}"?`,
    type: 'danger'
  })
  if (result && result.confirmed) {
    await imageApi.remove(hostStore.currentHostId, image.id, true)
    showToast('镜像已删除', 'success')
    loadImages()
  }
}

watch(() => hostStore.currentHostId, loadImages)
onMounted(loadImages)
</script>
