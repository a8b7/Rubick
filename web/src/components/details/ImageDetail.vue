<template>
  <div class="image-detail">
    <div v-if="loading" class="flex justify-center py-8">
      <Spinner class="size-6" />
    </div>

    <template v-else-if="image">
      <!-- 操作按钮 -->
      <div class="mb-4 flex flex-wrap items-center gap-2">
        <Button
          size="sm"
          variant="outline"
          @click="showLayersDialog = true"
        >
          <Icon icon="mdi:layers-triple" class="size-5" />
          分层 / 历史
        </Button>
        <Button
          size="sm"
          variant="outline"
          @click="showPushDialog = true"
        >
          <Icon icon="mdi:cloud-upload-outline" class="size-5" />
          推送
        </Button>
        <Button
          size="sm"
          variant="outline"
          @click="showTagDialog = true"
        >
          <Icon icon="mdi:tag-plus-outline" class="size-5" />
          打标签
        </Button>
        <Button
          size="sm"
          variant="destructive"
          :disabled="operating"
          @click="handleDelete"
        >
          <Icon icon="mdi:delete" class="size-5" />
          删除镜像
        </Button>
      </div>

      <!-- 基本信息 -->
      <Card class="shadow-sm">
        <CardContent>
          <CardTitle class="mb-4">基本信息</CardTitle>
          <Table>
            <TableBody>
              <TableRow>
                <TableCell class="w-32 font-medium">ID</TableCell>
                <TableCell class="font-mono text-sm">{{ image.id }}</TableCell>
              </TableRow>
              <TableRow>
                <TableCell class="font-medium">标签</TableCell>
                <TableCell>
                  <div class="flex flex-wrap gap-1">
                    <Badge
                      v-for="tag in image.repo_tags"
                      :key="tag"
                    >
                      {{ tag }}
                    </Badge>
                    <span v-if="!image.repo_tags?.length" class="text-muted-foreground/50">
                      &lt;none&gt;
                    </span>
                  </div>
                </TableCell>
              </TableRow>
              <TableRow>
                <TableCell class="font-medium">大小</TableCell>
                <TableCell>{{ formatSize(image.size) }}</TableCell>
              </TableRow>
              <TableRow>
                <TableCell class="font-medium">创建时间</TableCell>
                <TableCell>{{ formatDate(image.created) }}</TableCell>
              </TableRow>
            </TableBody>
          </Table>
        </CardContent>
      </Card>

      <!-- 标签 -->
      <Card v-if="Object.keys(image.labels || {}).length" class="mt-4 shadow-sm">
        <CardContent>
          <CardTitle class="mb-4">标签</CardTitle>
          <div class="flex flex-wrap gap-2">
            <Badge
              v-for="(value, key) in image.labels"
              :key="key"
              variant="outline"
              class="max-w-[300px]"
            >
              <span class="truncate">{{ key }}={{ value }}</span>
            </Badge>
          </div>
        </CardContent>
      </Card>
    </template>

    <div v-else class="py-8 text-center text-muted-foreground/50">
      <Icon icon="mdi:image-off-outline" class="mb-2 size-9" />
      <p>无法加载镜像信息</p>
    </div>

    <!-- 分层/历史 -->
    <ImageLayersDialog
      :open="showLayersDialog"
      :image-id="props.imageId"
      :image-name="displayName"
      @update:open="(o) => showLayersDialog = o"
    />

    <!-- 推送镜像 -->
    <ImagePushDialog
      :open="showPushDialog"
      :image-id="image?.repo_tags?.[0] || image?.id || ''"
      @update:open="(o) => showPushDialog = o"
    />

    <!-- 打标签 -->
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
          <Button :disabled="!tagRepo.trim()" @click="handleTag">确定</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <Confirm ref="confirmRef" />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { Icon } from '@iconify/vue'
import { imageApi, type Image } from '@/api'
import { showToast } from '@/utils/toast'
import { useResourceStore } from '@/stores'
import Confirm from '@/components/Confirm.vue'
import ImageLayersDialog from '@/components/ImageLayersDialog.vue'
import ImagePushDialog from '@/components/ImagePushDialog.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Card, CardContent, CardTitle } from '@/components/ui/card'
import { Table, TableBody, TableRow, TableCell } from '@/components/ui/table'
import { Badge } from '@/components/ui/badge'
import { Spinner } from '@/components/ui/spinner'
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogFooter } from '@/components/ui/dialog'

const props = defineProps<{
  hostId: string
  imageId: string
}>()

const resourceStore = useResourceStore()

const image = ref<Image | null>(null)
const loading = ref(false)
const operating = ref(false)
const confirmRef = ref<InstanceType<typeof Confirm> | null>(null)

// 显示名称：优先仓库标签，无标签时截断镜像 ID，避免超长文本撑开弹框
const displayName = computed(() => {
  const name = image.value?.repo_tags?.[0] || image.value?.id || ''
  return name.length > 50 ? name.slice(0, 47) + '...' : name
})

const showLayersDialog = ref(false)
const showPushDialog = ref(false)
const showTagDialog = ref(false)
const tagRepo = ref('')
const tagName = ref('')

async function loadImage() {
  loading.value = true
  try {
    const res = await imageApi.get(props.hostId, props.imageId)
    image.value = res.data.data
  } catch {
    image.value = null
  } finally {
    loading.value = false
  }
}

async function handleDelete() {
  const result = await confirmRef.value?.confirm({
    title: '删除确认',
    message: `确定删除镜像 "${image.value?.repo_tags?.join(', ') || image.value?.id}"?`,
    type: 'danger'
  })
  if (result && result.confirmed) {
    operating.value = true
    try {
      await imageApi.remove(props.hostId, props.imageId, true)
      showToast('镜像已删除', 'success')
      resourceStore.refreshHostResources(props.hostId)
    } finally {
      operating.value = false
    }
  }
}

async function handleTag() {
  try {
    await imageApi.tag(props.hostId, props.imageId, tagRepo.value.trim(), tagName.value.trim() || undefined)
    showToast('镜像标记成功', 'success')
    showTagDialog.value = false
    resourceStore.refreshHostResources(props.hostId)
  } catch {
    // 错误已由拦截器提示
  }
}

function formatSize(size: number): string {
  if (size < 1024 * 1024) return (size / 1024).toFixed(2) + ' KB'
  if (size < 1024 * 1024 * 1024) return (size / 1024 / 1024).toFixed(2) + ' MB'
  return (size / 1024 / 1024 / 1024).toFixed(2) + ' GB'
}

function formatDate(timestamp: number): string {
  return new Date(timestamp * 1000).toLocaleString()
}

watch(() => props.imageId, loadImage)
onMounted(loadImage)
</script>
