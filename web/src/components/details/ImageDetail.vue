<template>
  <div class="image-detail">
    <div v-if="loading" class="flex justify-center py-8">
      <Spinner class="size-6" />
    </div>

    <template v-else-if="image">
      <!-- 操作按钮 -->
      <div class="mb-4 flex items-center gap-2">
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
            >
              {{ key }}={{ value }}
            </Badge>
          </div>
        </CardContent>
      </Card>
    </template>

    <div v-else class="py-8 text-center text-muted-foreground/50">
      <Icon icon="mdi:image-off-outline" class="mb-2 size-9" />
      <p>无法加载镜像信息</p>
    </div>

    <Confirm ref="confirmRef" />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, watch } from 'vue'
import { Icon } from '@iconify/vue'
import { imageApi, type Image } from '@/api'
import { showToast } from '@/utils/toast'
import { useResourceStore } from '@/stores'
import Confirm from '@/components/Confirm.vue'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardTitle } from '@/components/ui/card'
import { Table, TableBody, TableRow, TableCell } from '@/components/ui/table'
import { Badge } from '@/components/ui/badge'
import { Spinner } from '@/components/ui/spinner'

const props = defineProps<{
  hostId: string
  imageId: string
}>()

const resourceStore = useResourceStore()

const image = ref<Image | null>(null)
const loading = ref(false)
const operating = ref(false)
const confirmRef = ref<InstanceType<typeof Confirm> | null>(null)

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
