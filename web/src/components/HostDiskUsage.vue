<template>
  <Card class="shadow-sm">
    <CardContent>
      <div class="mb-4 flex items-center justify-between">
        <CardTitle>磁盘用量</CardTitle>
        <Button variant="ghost" size="xs" title="刷新" :disabled="loading" @click="load">
          <Icon icon="mdi:refresh" :class="{ 'animate-spin': loading }" />
        </Button>
      </div>

      <!-- 加载中 -->
      <div v-if="loading && !usage" class="flex justify-center py-8">
        <Spinner class="size-5" />
      </div>

      <!-- 错误 -->
      <div v-else-if="error" class="flex flex-col items-center py-6 text-sm text-muted-foreground/60">
        <Icon icon="mdi:alert-circle-outline" class="mb-1 size-6 text-destructive/70" />
        <p>{{ error }}</p>
      </div>

      <template v-else-if="usage">
        <!-- 总占用 + 可回收 -->
        <div class="mb-1 flex items-baseline justify-between">
          <span class="text-2xl font-semibold tabular-nums">{{ formatBytes(usage.total_size) }}</span>
          <span class="text-xs text-muted-foreground">可回收 {{ formatBytes(totalReclaimable) }}</span>
        </div>

        <!-- 分类容量条 -->
        <div class="mb-3 flex h-3 w-full overflow-hidden rounded-full bg-muted">
          <div
            v-for="seg in segments"
            :key="seg.key"
            class="h-full"
            :class="seg.barClass"
            :style="{ width: seg.percent + '%' }"
            :title="`${seg.label} ${formatBytes(seg.size)}（${seg.percent.toFixed(1)}%）`"
          ></div>
        </div>

        <!-- 图例 -->
        <div class="mb-4 grid grid-cols-2 gap-x-6 gap-y-2 sm:grid-cols-4">
          <div v-for="seg in segments" :key="seg.key" class="text-xs">
            <div class="mb-0.5 flex items-center gap-1.5 text-foreground/80">
              <span class="size-2 rounded-sm" :class="seg.dotClass"></span>
              <span>{{ seg.label }}</span>
            </div>
            <div class="tabular-nums text-foreground/70">{{ formatBytes(seg.size) }}</div>
            <div class="text-muted-foreground/70">{{ seg.percent.toFixed(1) }}%</div>
          </div>
        </div>

        <!-- 分类汇总表 -->
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>类型</TableHead>
              <TableHead>对象数</TableHead>
              <TableHead>使用中</TableHead>
              <TableHead>占用</TableHead>
              <TableHead>可回收</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-for="seg in segments" :key="seg.key">
              <TableCell>
                <span class="inline-flex items-center gap-1.5">
                  <span class="size-2 rounded-sm" :class="seg.dotClass"></span>
                  {{ seg.label }}
                </span>
              </TableCell>
              <TableCell class="tabular-nums">{{ seg.usage.count }}</TableCell>
              <TableCell class="tabular-nums">{{ seg.usage.active }}</TableCell>
              <TableCell class="tabular-nums">{{ formatBytes(seg.usage.size) }}</TableCell>
              <TableCell class="tabular-nums">
                {{ seg.usage.reclaimable > 0 ? formatBytes(seg.usage.reclaimable) : '-' }}
              </TableCell>
            </TableRow>
            <TableRow>
              <TableCell class="font-medium">合计</TableCell>
              <TableCell />
              <TableCell />
              <TableCell class="font-medium tabular-nums">{{ formatBytes(usage.total_size) }}</TableCell>
              <TableCell class="font-medium tabular-nums">{{ formatBytes(totalReclaimable) }}</TableCell>
            </TableRow>
          </TableBody>
        </Table>

        <!-- 按对象查看占用 -->
        <div class="mt-5">
          <Tabs v-model="detailTab">
            <TabsList>
              <TabsTrigger value="images">镜像 {{ usage.image_items.length }}</TabsTrigger>
              <TabsTrigger value="containers">容器 {{ usage.container_items.length }}</TabsTrigger>
              <TabsTrigger value="volumes">卷 {{ usage.volume_items.length }}</TabsTrigger>
              <TabsTrigger value="build_cache">构建缓存 {{ usage.build_cache_items.length }}</TabsTrigger>
            </TabsList>

            <!-- 镜像明细 -->
            <TabsContent value="images">
              <div class="max-h-64 overflow-auto">
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>镜像</TableHead>
                      <TableHead>大小</TableHead>
                      <TableHead>共享层</TableHead>
                      <TableHead>状态</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    <TableRow v-for="item in limited(usage.image_items)" :key="item.id">
                      <TableCell class="max-w-[280px] truncate font-mono text-xs" :title="item.repo_tags?.join(', ') || item.id">
                        {{ imageDisplayName(item) }}
                      </TableCell>
                      <TableCell class="tabular-nums">{{ formatBytes(item.size) }}</TableCell>
                      <TableCell class="tabular-nums text-muted-foreground">{{ formatBytes(item.shared_size) }}</TableCell>
                      <TableCell>
                        <Badge
                          variant="outline"
                          :class="item.in_use
                            ? 'border-emerald-500/20 bg-emerald-500/10 text-emerald-600'
                            : 'border-border text-muted-foreground'"
                        >
                          {{ item.in_use ? '使用中' : '未使用' }}
                        </Badge>
                      </TableCell>
                    </TableRow>
                  </TableBody>
                </Table>
              </div>
              <p v-if="usage.image_items.length > DETAIL_LIMIT" class="mt-1.5 text-xs text-muted-foreground/60">
                仅显示占用最大的前 {{ DETAIL_LIMIT }} 项（共 {{ usage.image_items.length }} 项）
              </p>
            </TabsContent>

            <!-- 容器明细 -->
            <TabsContent value="containers">
              <div class="max-h-64 overflow-auto">
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>容器</TableHead>
                      <TableHead>镜像</TableHead>
                      <TableHead>可写层</TableHead>
                      <TableHead>状态</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    <TableRow v-for="item in limited(usage.container_items)" :key="item.id">
                      <TableCell class="max-w-[200px] truncate" :title="item.id">{{ item.name }}</TableCell>
                      <TableCell class="max-w-[220px] truncate text-muted-foreground" :title="item.image">{{ item.image }}</TableCell>
                      <TableCell class="tabular-nums">{{ formatBytes(item.size_rw) }}</TableCell>
                      <TableCell>
                        <Badge
                          variant="outline"
                          :class="item.running
                            ? 'border-emerald-500/20 bg-emerald-500/10 text-emerald-600'
                            : 'border-border text-muted-foreground'"
                        >
                          {{ item.running ? '运行中' : '已停止' }}
                        </Badge>
                      </TableCell>
                    </TableRow>
                  </TableBody>
                </Table>
              </div>
              <p v-if="usage.container_items.length > DETAIL_LIMIT" class="mt-1.5 text-xs text-muted-foreground/60">
                仅显示占用最大的前 {{ DETAIL_LIMIT }} 项（共 {{ usage.container_items.length }} 项）
              </p>
            </TabsContent>

            <!-- 卷明细 -->
            <TabsContent value="volumes">
              <div class="max-h-64 overflow-auto">
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>卷</TableHead>
                      <TableHead>驱动</TableHead>
                      <TableHead>大小</TableHead>
                      <TableHead>状态</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    <TableRow v-for="item in limited(usage.volume_items)" :key="item.name">
                      <TableCell class="max-w-[280px] truncate font-mono text-xs" :title="item.name">{{ item.name }}</TableCell>
                      <TableCell class="text-muted-foreground">{{ item.driver }}</TableCell>
                      <TableCell class="tabular-nums">{{ formatBytes(item.size) }}</TableCell>
                      <TableCell>
                        <Badge
                          variant="outline"
                          :class="item.in_use
                            ? 'border-emerald-500/20 bg-emerald-500/10 text-emerald-600'
                            : 'border-border text-muted-foreground'"
                        >
                          {{ item.in_use ? '已挂载' : '未挂载' }}
                        </Badge>
                      </TableCell>
                    </TableRow>
                  </TableBody>
                </Table>
              </div>
              <p v-if="usage.volume_items.length > DETAIL_LIMIT" class="mt-1.5 text-xs text-muted-foreground/60">
                仅显示占用最大的前 {{ DETAIL_LIMIT }} 项（共 {{ usage.volume_items.length }} 项）
              </p>
            </TabsContent>

            <!-- 构建缓存明细 -->
            <TabsContent value="build_cache">
              <div class="max-h-64 overflow-auto">
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>ID</TableHead>
                      <TableHead>描述</TableHead>
                      <TableHead>大小</TableHead>
                      <TableHead>状态</TableHead>
                      <TableHead>上次使用</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    <TableRow v-for="item in limited(usage.build_cache_items)" :key="item.id">
                      <TableCell class="font-mono text-xs">{{ item.id.substring(0, 12) }}</TableCell>
                      <TableCell class="max-w-[220px] truncate text-muted-foreground" :title="`${item.type} ${item.description}`">
                        {{ item.description || item.type }}
                      </TableCell>
                      <TableCell class="tabular-nums">{{ formatBytes(item.size) }}</TableCell>
                      <TableCell>
                        <Badge
                          variant="outline"
                          :class="item.in_use
                            ? 'border-emerald-500/20 bg-emerald-500/10 text-emerald-600'
                            : 'border-border text-muted-foreground'"
                        >
                          {{ item.in_use ? '使用中' : '未使用' }}
                        </Badge>
                      </TableCell>
                      <TableCell class="text-muted-foreground">
                        {{ item.last_used_at ? formatTime(item.last_used_at) : '-' }}
                      </TableCell>
                    </TableRow>
                    <TableRow v-if="usage.build_cache_items.length === 0">
                      <TableCell class="text-muted-foreground/60">暂无构建缓存</TableCell>
                      <TableCell /><TableCell /><TableCell /><TableCell />
                    </TableRow>
                  </TableBody>
                </Table>
              </div>
              <p v-if="usage.build_cache_items.length > DETAIL_LIMIT" class="mt-1.5 text-xs text-muted-foreground/60">
                仅显示占用最大的前 {{ DETAIL_LIMIT }} 项（共 {{ usage.build_cache_items.length }} 项）
              </p>
            </TabsContent>
          </Tabs>
        </div>
      </template>
    </CardContent>
  </Card>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { Icon } from '@iconify/vue'
import { systemApi, type DiskUsage, type ImageUsageItem, type ObjectUsage } from '@/api'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardTitle } from '@/components/ui/card'
import { Table, TableHeader, TableBody, TableRow, TableHead, TableCell } from '@/components/ui/table'
import { Badge } from '@/components/ui/badge'
import { Tabs, TabsList, TabsTrigger, TabsContent } from '@/components/ui/tabs'
import { Spinner } from '@/components/ui/spinner'

const props = defineProps<{
  hostId: string
}>()

const usage = ref<DiskUsage | null>(null)
const loading = ref(false)
const error = ref('')
const detailTab = ref('images')

// 明细最多展示的对象数（列表本身已按占用降序）
const DETAIL_LIMIT = 50

// 分类分段（容量条/图例/汇总表共用）
const segments = computed(() => {
  const u = usage.value
  if (!u) return []
  const total = u.total_size || 1
  const def: Array<{ key: string; label: string; usage: ObjectUsage; barClass: string; dotClass: string }> = [
    { key: 'images', label: '镜像', usage: u.images, barClass: 'bg-blue-500', dotClass: 'bg-blue-500' },
    { key: 'containers', label: '容器', usage: u.containers, barClass: 'bg-amber-500', dotClass: 'bg-amber-500' },
    { key: 'volumes', label: '卷', usage: u.volumes, barClass: 'bg-emerald-500', dotClass: 'bg-emerald-500' },
    { key: 'build_cache', label: '构建缓存', usage: u.build_cache, barClass: 'bg-violet-500', dotClass: 'bg-violet-500' },
  ]
  return def.map(seg => ({
    ...seg,
    size: seg.usage.size,
    percent: (seg.usage.size / total) * 100,
  }))
})

const totalReclaimable = computed(() => {
  const u = usage.value
  if (!u) return 0
  return u.images.reclaimable + u.containers.reclaimable + u.volumes.reclaimable + u.build_cache.reclaimable
})

function limited<T>(items: T[]): T[] {
  return items.slice(0, DETAIL_LIMIT)
}

function imageDisplayName(item: ImageUsageItem): string {
  if (item.repo_tags && item.repo_tags.length > 0) {
    return item.repo_tags[0]!
  }
  return `<none> ${item.id.replace('sha256:', '').substring(0, 12)}`
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    const res = await systemApi.diskUsage(props.hostId)
    usage.value = res.data.data
  } catch (e) {
    usage.value = null
    error.value = e instanceof Error ? e.message : '获取磁盘用量失败'
  } finally {
    loading.value = false
  }
}

function formatBytes(bytes: number): string {
  if (!Number.isFinite(bytes) || bytes < 0) return '-'
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 ** 2) return `${(bytes / 1024).toFixed(1)} KB`
  if (bytes < 1024 ** 3) return `${(bytes / 1024 ** 2).toFixed(1)} MB`
  if (bytes < 1024 ** 4) return `${(bytes / 1024 ** 3).toFixed(2)} GB`
  return `${(bytes / 1024 ** 4).toFixed(2)} TB`
}

function formatTime(ms: number): string {
  return new Date(ms).toLocaleString()
}

watch(() => props.hostId, () => {
  usage.value = null
  load()
})
onMounted(load)
</script>
