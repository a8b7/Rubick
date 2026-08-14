<template>
  <div class="page-container">
    <Card class="shadow-xl py-0">
      <CardContent class="p-6">
        <div class="mb-4 flex items-center justify-between">
          <CardTitle>镜像列表</CardTitle>
          <div class="flex flex-wrap gap-2">
            <Button variant="outline" @click="showPullDialog = true">
              <Icon icon="mdi:download" class="size-4" />
              拉取
            </Button>
            <Button variant="outline" @click="showBuildDialog = true">
              <Icon icon="mdi:hammer-wrench" class="size-4" />
              构建
            </Button>
            <Button variant="outline" @click="showRegistryDialog = true">
              <Icon icon="mdi:registry" class="size-4" />
              Registry
            </Button>
            <Button @click="refresh">
              <Icon icon="mdi:refresh" class="size-4" />
              刷新
            </Button>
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
              <TableCell class="max-w-md">
                <div class="flex flex-col gap-1">
                  <span class="truncate font-medium">{{ image.repo_tags?.join(', ') || '&lt;none&gt;' }}</span>
                  <span class="font-mono text-xs text-muted-foreground">{{ image.id.replace('sha256:', '').slice(0, 12) }}</span>
                </div>
              </TableCell>
              <TableCell>{{ formatSize(image.size) }}</TableCell>
              <TableCell>{{ new Date(image.created * 1000).toLocaleString() }}</TableCell>
              <TableCell>
                <div class="flex flex-wrap gap-1.5">
                  <Button size="sm" variant="outline" @click="openLayers(image)">分层</Button>
                  <Button size="sm" variant="outline" @click="openPush(image)">推送</Button>
                  <Button size="sm" variant="outline" @click="openTag(image)">标签</Button>
                  <Button size="sm" variant="destructive" @click="removeImage(image)">删除</Button>
                </div>
              </TableCell>
            </TableRow>
          </TableBody>
        </Table>
      </CardContent>
    </Card>

    <!-- 拉取镜像 -->
    <ImagePullDialog
      :open="showPullDialog"
      @update:open="(o) => showPullDialog = o"
      @pulled="loadImages"
    />

    <!-- 构建镜像 -->
    <ImageBuildDialog
      :open="showBuildDialog"
      @update:open="(o) => showBuildDialog = o"
      @built="loadImages"
    />

    <!-- 推送镜像 -->
    <ImagePushDialog
      :open="showPushDialog"
      :image-id="selectedImage?.id || ''"
      @update:open="(o) => showPushDialog = o"
      @pushed="loadImages"
    />

    <!-- 分层/历史 -->
    <ImageLayersDialog
      :open="showLayersDialog"
      :image-id="selectedImage?.id || ''"
      :image-name="selectedImageName"
      @update:open="(o) => showLayersDialog = o"
    />

    <!-- Registry 管理 -->
    <RegistryManageDialog
      :open="showRegistryDialog"
      @update:open="(o) => showRegistryDialog = o"
    />

    <!-- 打标签对话框 -->
    <Dialog :open="showTagDialog" @update:open="(o) => showTagDialog = o">
      <DialogContent>
        <DialogHeader>
          <DialogTitle>标记镜像</DialogTitle>
        </DialogHeader>
        <div class="flex flex-col gap-1.5">
          <Label>仓库</Label>
          <Input v-model="tagRepo" placeholder="myapp 或 ghcr.io/org/myapp" />
        </div>
        <div class="flex flex-col gap-1.5">
          <Label>标签</Label>
          <Input v-model="tagName" placeholder="v1.0.0（默认 latest）" />
        </div>
        <DialogFooter>
          <Button variant="ghost" @click="showTagDialog = false">取消</Button>
          <Button :disabled="!tagRepo.trim()" @click="doTag">确定</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <Confirm ref="confirmRef" />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { Icon } from '@iconify/vue'
import { useHostStore } from '@/stores'
import { imageApi, type Image } from '@/api'
import { showToast } from '@/utils/toast'
import Confirm from '@/components/Confirm.vue'
import ImagePullDialog from '@/components/ImagePullDialog.vue'
import ImageBuildDialog from '@/components/ImageBuildDialog.vue'
import ImagePushDialog from '@/components/ImagePushDialog.vue'
import ImageLayersDialog from '@/components/ImageLayersDialog.vue'
import RegistryManageDialog from '@/components/RegistryManageDialog.vue'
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
const confirmRef = ref<InstanceType<typeof Confirm> | null>(null)

const showPullDialog = ref(false)
const showBuildDialog = ref(false)
const showPushDialog = ref(false)
const showLayersDialog = ref(false)
const showRegistryDialog = ref(false)
const showTagDialog = ref(false)

const selectedImage = ref<Image | null>(null)
const selectedImageName = computed(() => selectedImage.value?.repo_tags?.[0] || selectedImage.value?.id || '')
const tagRepo = ref('')
const tagName = ref('')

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

function openLayers(image: Image) {
  selectedImage.value = image
  showLayersDialog.value = true
}

function openPush(image: Image) {
  selectedImage.value = image
  showPushDialog.value = true
}

function openTag(image: Image) {
  selectedImage.value = image
  tagRepo.value = ''
  tagName.value = ''
  showTagDialog.value = true
}

async function doTag() {
  if (!selectedImage.value) return
  try {
    await imageApi.tag(hostStore.currentHostId, selectedImage.value.id, tagRepo.value.trim(), tagName.value.trim() || undefined)
    showToast('镜像标记成功', 'success')
    showTagDialog.value = false
    loadImages()
  } catch {
    // 错误已由拦截器提示
  }
}

async function removeImage(image: Image) {
  const result = await confirmRef.value?.confirm({
    title: '删除确认',
    message: `确定删除镜像 "${image.repo_tags?.join(', ') || image.id}"?`,
    type: 'danger',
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
