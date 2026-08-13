<template>
  <div class="volume-detail">
    <div v-if="loading" class="flex justify-center py-8">
      <Spinner class="size-6" />
    </div>

    <template v-else-if="volume">
      <!-- 操作按钮 -->
      <div class="mb-4 flex items-center gap-2">
        <Button
          size="sm"
          variant="destructive"
          :disabled="operating"
          @click="handleDelete"
        >
          <Icon icon="mdi:delete" class="size-5" />
          删除卷
        </Button>
      </div>

      <!-- 基本信息 -->
      <Card class="shadow-sm">
        <CardContent>
          <CardTitle class="mb-4">基本信息</CardTitle>
          <Table>
            <TableBody>
              <TableRow>
                <TableCell class="w-32 font-medium">名称</TableCell>
                <TableCell>{{ volume.name }}</TableCell>
              </TableRow>
              <TableRow>
                <TableCell class="font-medium">驱动</TableCell>
                <TableCell>{{ volume.driver }}</TableCell>
              </TableRow>
              <TableRow>
                <TableCell class="font-medium">挂载点</TableCell>
                <TableCell class="font-mono text-sm">{{ volume.mountpoint }}</TableCell>
              </TableRow>
              <TableRow>
                <TableCell class="font-medium">作用域</TableCell>
                <TableCell>{{ volume.scope }}</TableCell>
              </TableRow>
              <TableRow>
                <TableCell class="font-medium">创建时间</TableCell>
                <TableCell>{{ volume.created_at }}</TableCell>
              </TableRow>
              <TableRow v-if="volume.usage_data">
                <TableCell class="font-medium">使用情况</TableCell>
                <TableCell>
                  <Badge class="mr-2 border-blue-500/20 bg-blue-500/10 text-blue-600">
                    {{ volume.usage_data.ref_count }} 个容器使用
                  </Badge>
                  <Badge variant="outline">
                    {{ formatSize(volume.usage_data.size) }}
                  </Badge>
                </TableCell>
              </TableRow>
            </TableBody>
          </Table>
        </CardContent>
      </Card>

      <!-- 标签 -->
      <Card v-if="Object.keys(volume.labels || {}).length" class="mt-4 shadow-sm">
        <CardContent>
          <CardTitle class="mb-4">标签</CardTitle>
          <div class="flex flex-wrap gap-2">
            <Badge
              v-for="(value, key) in volume.labels"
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
      <Icon icon="mdi:folder-off-outline" class="mb-2 size-9" />
      <p>无法加载卷信息</p>
    </div>

    <Confirm ref="confirmRef" />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, watch } from 'vue'
import { Icon } from '@iconify/vue'
import { volumeApi, type Volume } from '@/api'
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
  volumeName: string
}>()

const resourceStore = useResourceStore()

const volume = ref<Volume | null>(null)
const loading = ref(false)
const operating = ref(false)
const confirmRef = ref<InstanceType<typeof Confirm> | null>(null)

async function loadVolume() {
  loading.value = true
  try {
    const res = await volumeApi.get(props.hostId, props.volumeName)
    volume.value = res.data.data
  } catch {
    volume.value = null
  } finally {
    loading.value = false
  }
}

async function handleDelete() {
  const result = await confirmRef.value?.confirm({
    title: '删除确认',
    message: `确定删除卷 "${volume.value?.name}"?`,
    type: 'danger'
  })
  if (result && result.confirmed) {
    operating.value = true
    try {
      await volumeApi.remove(props.hostId, props.volumeName, true)
      showToast('卷已删除', 'success')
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

watch(() => props.volumeName, loadVolume)
onMounted(loadVolume)
</script>
