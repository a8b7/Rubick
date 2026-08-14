<template>
  <Dialog :open="open" @update:open="emit('update:open', $event)">
    <DialogContent class="sm:max-w-2xl [&>*]:min-w-0">
      <DialogHeader>
        <DialogTitle>镜像分层与历史</DialogTitle>
        <DialogDescription class="break-all">{{ imageName }}</DialogDescription>
      </DialogHeader>

      <Tabs v-model="tab" class="w-full">
        <TabsList class="grid w-full grid-cols-2">
          <TabsTrigger value="layers">分层 ({{ layers.length }})</TabsTrigger>
          <TabsTrigger value="history">历史 ({{ history.length }})</TabsTrigger>
        </TabsList>

        <TabsContent value="layers">
          <div v-if="layersLoading" class="flex justify-center py-8">
            <Spinner class="size-5" />
          </div>
          <ScrollArea v-else-if="layers.length" class="h-96 rounded-md border">
            <div class="flex flex-col gap-2 p-3">
              <div
                v-for="(layer, i) in layers"
                :key="i"
                class="flex flex-col gap-1 rounded-lg border p-2.5"
              >
                <div class="flex items-center justify-between">
                  <span class="text-xs font-medium text-muted-foreground">图层 {{ layers.length - i }}</span>
                  <span class="text-xs font-medium">{{ formatSize(layer.size) }}</span>
                </div>
                <div class="font-mono text-xs text-muted-foreground break-all">{{ layer.id }}</div>
                <div v-if="layer.created_by" class="text-xs break-all">{{ layer.created_by }}</div>
                <div v-if="layer.created" class="text-xs text-muted-foreground">
                  {{ new Date(layer.created * 1000).toLocaleString() }}
                </div>
              </div>
            </div>
          </ScrollArea>
          <div v-else class="py-8 text-center text-muted-foreground">暂无分层信息</div>
        </TabsContent>

        <TabsContent value="history">
          <div v-if="historyLoading" class="flex justify-center py-8">
            <Spinner class="size-5" />
          </div>
          <ScrollArea v-else-if="history.length" class="h-96 rounded-md border">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>指令</TableHead>
                  <TableHead class="w-24">大小</TableHead>
                  <TableHead class="w-36">时间</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                <TableRow v-for="(item, i) in history" :key="i">
                  <TableCell class="font-mono text-xs break-all">{{ item.CreatedBy || item.Comment || '-' }}</TableCell>
                  <TableCell class="text-xs">{{ formatSize(item.Size) }}</TableCell>
                  <TableCell class="text-xs text-muted-foreground">
                    {{ new Date(item.Created * 1000).toLocaleString() }}
                  </TableCell>
                </TableRow>
              </TableBody>
            </Table>
          </ScrollArea>
          <div v-else class="py-8 text-center text-muted-foreground">暂无历史信息</div>
        </TabsContent>
      </Tabs>

      <DialogFooter>
        <Button variant="ghost" @click="emit('update:open', false)">关闭</Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { useHostStore } from '@/stores'
import { imageApi, type ImageHistoryItem, type ImageLayer } from '@/api'
import { Button } from '@/components/ui/button'
import { Spinner } from '@/components/ui/spinner'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Tabs, TabsList, TabsTrigger, TabsContent } from '@/components/ui/tabs'
import { Table, TableHeader, TableBody, TableRow, TableHead, TableCell } from '@/components/ui/table'
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogDescription, DialogFooter } from '@/components/ui/dialog'

const props = defineProps<{
  open: boolean
  imageId: string
  imageName: string
}>()
const emit = defineEmits<{ 'update:open': [value: boolean] }>()

const hostStore = useHostStore()

const tab = ref<'layers' | 'history'>('layers')
const layers = ref<ImageLayer[]>([])
const history = ref<ImageHistoryItem[]>([])
const layersLoading = ref(false)
const historyLoading = ref(false)

function formatSize(size: number): string {
  if (size < 0) return '-'
  if (size < 1024) return size + ' B'
  if (size < 1024 * 1024) return (size / 1024).toFixed(1) + ' KB'
  if (size < 1024 * 1024 * 1024) return (size / 1024 / 1024).toFixed(1) + ' MB'
  return (size / 1024 / 1024 / 1024).toFixed(2) + ' GB'
}

async function loadLayers() {
  if (!hostStore.currentHostId || !props.imageId) return
  layersLoading.value = true
  try {
    const res = await imageApi.layers(hostStore.currentHostId, props.imageId)
    layers.value = res.data.data
  } catch {
    layers.value = []
  } finally {
    layersLoading.value = false
  }
}

async function loadHistory() {
  if (!hostStore.currentHostId || !props.imageId) return
  historyLoading.value = true
  try {
    const res = await imageApi.history(hostStore.currentHostId, props.imageId)
    history.value = res.data.data
  } catch {
    history.value = []
  } finally {
    historyLoading.value = false
  }
}

watch(() => props.open, (v) => {
  if (v) {
    tab.value = 'layers'
    loadLayers()
    loadHistory()
  }
})
</script>
