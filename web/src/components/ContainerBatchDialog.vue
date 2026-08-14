<template>
  <Dialog :open="open" @update:open="emit('update:open', $event)">
    <DialogContent class="sm:max-w-2xl [&>*]:min-w-0">
      <DialogHeader>
        <DialogTitle>批量操作容器</DialogTitle>
        <DialogDescription>选择容器后执行启动 / 停止 / 重启 / 暂停 / 恢复 / 删除</DialogDescription>
      </DialogHeader>

      <div v-if="loading" class="flex justify-center py-8">
        <Spinner class="size-5" />
      </div>

      <template v-else>
        <!-- 操作按钮栏 -->
        <div class="flex flex-wrap items-center gap-2 rounded-lg border bg-muted/50 p-2">
          <Badge variant="secondary">已选 {{ selectedIds.length }} / {{ containers.length }}</Badge>
          <Button size="sm" :disabled="!selectedIds.length || operating" @click="runAction('start')">启动</Button>
          <Button size="sm" :disabled="!selectedIds.length || operating" @click="runAction('stop')">停止</Button>
          <Button size="sm" variant="outline" :disabled="!selectedIds.length || operating" @click="runAction('restart')">重启</Button>
          <Button size="sm" variant="outline" :disabled="!selectedIds.length || operating" @click="runAction('pause')">暂停</Button>
          <Button size="sm" variant="outline" :disabled="!selectedIds.length || operating" @click="runAction('unpause')">恢复</Button>
          <Button size="sm" variant="destructive" :disabled="!selectedIds.length || operating" @click="confirmRemove">删除</Button>
        </div>

        <!-- 容器列表 -->
        <ScrollArea class="h-72 rounded-md border">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead class="w-10">
                  <Checkbox
                    :checked="allChecked"
                    :indeterminate="someChecked && !allChecked"
                    @update:checked="(v: boolean) => toggleAll(!!v)"
                  />
                </TableHead>
                <TableHead>名称</TableHead>
                <TableHead>镜像</TableHead>
                <TableHead>状态</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow v-for="c in containers" :key="c.id">
                <TableCell>
                  <Checkbox
                    :checked="selectedIds.includes(c.id)"
                    @update:checked="(v: boolean) => toggleSelect(c.id, !!v)"
                  />
                </TableCell>
                <TableCell class="font-medium">{{ c.name }}</TableCell>
                <TableCell class="text-sm text-muted-foreground">{{ c.image }}</TableCell>
                <TableCell>
                  <Badge :class="stateClass(c.state)">{{ c.state }}</Badge>
                </TableCell>
              </TableRow>
              <TableRow v-if="!containers.length">
                <TableCell colspan="4" class="py-8 text-center text-muted-foreground">暂无容器</TableCell>
              </TableRow>
            </TableBody>
          </Table>
        </ScrollArea>
      </template>

      <DialogFooter>
        <Button variant="ghost" @click="emit('update:open', false)">关闭</Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { containerApi, type Container, type BatchResult } from '@/api'
import { showToast } from '@/utils/toast'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import { Checkbox } from '@/components/ui/checkbox'
import { Spinner } from '@/components/ui/spinner'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Table, TableHeader, TableBody, TableRow, TableHead, TableCell } from '@/components/ui/table'
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogDescription, DialogFooter } from '@/components/ui/dialog'

const props = defineProps<{ open: boolean; hostId: string }>()
const emit = defineEmits<{ 'update:open': [value: boolean] }>()

const containers = ref<Container[]>([])
const selectedIds = ref<string[]>([])
const loading = ref(false)
const operating = ref(false)

const allChecked = computed(() => containers.value.length > 0 && selectedIds.value.length === containers.value.length)
const someChecked = computed(() => selectedIds.value.length > 0)

async function loadContainers() {
  if (!props.hostId) return
  loading.value = true
  try {
    const res = await containerApi.list(props.hostId)
    containers.value = res.data.data
    selectedIds.value = []
  } catch {
    containers.value = []
  } finally {
    loading.value = false
  }
}

function toggleSelect(id: string, checked: boolean) {
  if (checked) {
    if (!selectedIds.value.includes(id)) selectedIds.value.push(id)
  } else {
    selectedIds.value = selectedIds.value.filter((x) => x !== id)
  }
}

function toggleAll(checked: boolean) {
  selectedIds.value = checked ? containers.value.map((c) => c.id) : []
}

function stateClass(state: string): string {
  switch (state) {
    case 'running':
      return 'border-emerald-500/20 bg-emerald-500/10 text-emerald-600'
    case 'paused':
      return 'border-amber-500/20 bg-amber-500/10 text-amber-600'
    default:
      return 'border-destructive/20 bg-destructive/10 text-destructive'
  }
}

async function runAction(action: string) {
  if (!selectedIds.value.length || operating.value) return
  operating.value = true
  try {
    const res = await containerApi.batch(props.hostId, action, selectedIds.value)
    const failed = res.data.data.filter((r: BatchResult) => !r.success)
    if (failed.length) {
      showToast(`${failed.length} 个操作失败: ${failed[0]?.error || '未知错误'}`, 'error')
    } else {
      showToast('批量操作完成', 'success')
    }
    loadContainers()
  } catch {
    // 错误已由拦截器提示
  } finally {
    operating.value = false
  }
}

async function confirmRemove() {
  if (!selectedIds.value.length || operating.value) return
  operating.value = true
  try {
    const res = await containerApi.batch(props.hostId, 'remove', selectedIds.value, true)
    const failed = res.data.data.filter((r: BatchResult) => !r.success)
    showToast(failed.length ? `${failed.length} 个删除失败` : '批量删除完成', failed.length ? 'error' : 'success')
    loadContainers()
  } catch {
    // 错误已由拦截器提示
  } finally {
    operating.value = false
  }
}

watch(() => props.open, (v) => {
  if (v) {
    loadContainers()
  }
})
</script>
