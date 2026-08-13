<template>
  <div class="network-detail">
    <div v-if="loading" class="flex justify-center py-8">
      <Spinner class="size-6" />
    </div>

    <template v-else-if="network">
      <!-- 操作按钮 -->
      <div class="mb-4 flex items-center gap-2">
        <Button
          variant="destructive"
          size="sm"
          :disabled="operating || isSystemNetwork"
          @click="handleDelete"
        >
          <Icon icon="mdi:delete" />
          删除网络
        </Button>
        <span v-if="isSystemNetwork" class="text-sm text-muted-foreground/60">
          系统网络无法删除
        </span>
      </div>

      <!-- 基本信息 -->
      <Card>
        <CardContent class="p-6">
          <CardTitle class="mb-4 text-base">基本信息</CardTitle>
          <div class="overflow-x-auto">
            <Table>
              <TableBody>
                <TableRow>
                  <TableCell class="w-32 font-medium">ID</TableCell>
                  <TableCell class="font-mono text-sm">{{ network.id }}</TableCell>
                </TableRow>
                <TableRow>
                  <TableCell class="font-medium">名称</TableCell>
                  <TableCell>{{ network.name }}</TableCell>
                </TableRow>
                <TableRow>
                  <TableCell class="font-medium">驱动</TableCell>
                  <TableCell>{{ network.driver }}</TableCell>
                </TableRow>
                <TableRow>
                  <TableCell class="font-medium">作用域</TableCell>
                  <TableCell>{{ network.scope }}</TableCell>
                </TableRow>
                <TableRow>
                  <TableCell class="font-medium">创建时间</TableCell>
                  <TableCell>{{ network.created }}</TableCell>
                </TableRow>
                <TableRow>
                  <TableCell class="font-medium">内部网络</TableCell>
                  <TableCell>
                    <!-- 是→警告色，否→中性 -->
                    <Badge
                      :variant="network.internal ? 'default' : 'secondary'"
                      :class="network.internal ? 'border-amber-500/20 bg-amber-500/10 text-amber-600' : ''"
                    >
                      {{ network.internal ? '是' : '否' }}
                    </Badge>
                  </TableCell>
                </TableRow>
                <TableRow>
                  <TableCell class="font-medium">可附加</TableCell>
                  <TableCell>
                    <!-- 是→成功色，否→中性 -->
                    <Badge
                      :variant="network.attachable ? 'default' : 'secondary'"
                      :class="network.attachable ? 'border-emerald-500/20 bg-emerald-500/10 text-emerald-600' : ''"
                    >
                      {{ network.attachable ? '是' : '否' }}
                    </Badge>
                  </TableCell>
                </TableRow>
              </TableBody>
            </Table>
          </div>
        </CardContent>
      </Card>

      <!-- IPAM 配置 -->
      <Card v-if="network.ipam?.config?.length" class="mt-4">
        <CardContent class="p-6">
          <CardTitle class="mb-4 text-base">IPAM 配置</CardTitle>
          <div class="overflow-x-auto">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>子网</TableHead>
                  <TableHead>网关</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                <TableRow v-for="(config, index) in network.ipam.config" :key="index">
                  <TableCell class="font-mono">{{ config.subnet }}</TableCell>
                  <TableCell class="font-mono">{{ config.gateway || '-' }}</TableCell>
                </TableRow>
              </TableBody>
            </Table>
          </div>
        </CardContent>
      </Card>

      <!-- 标签 -->
      <Card v-if="Object.keys(network.labels || {}).length" class="mt-4">
        <CardContent class="p-6">
          <CardTitle class="mb-4 text-base">标签</CardTitle>
          <div class="flex flex-wrap gap-2">
            <Badge
              v-for="(value, key) in network.labels"
              :key="key"
              variant="outline"
            >
              {{ key }}={{ value }}
            </Badge>
          </div>
        </CardContent>
      </Card>
    </template>

    <div v-else class="py-8 text-center text-muted-foreground/60">
      <Icon icon="mdi:lan-disconnect" class="mb-2 size-10" />
      <p>无法加载网络信息</p>
    </div>

    <Confirm ref="confirmRef" />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { Icon } from '@iconify/vue'
import { networkApi, type Network } from '@/api'
import { showToast } from '@/utils/toast'
import { useResourceStore } from '@/stores'
import Confirm from '@/components/Confirm.vue'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardTitle } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { Table, TableBody, TableRow, TableCell, TableHeader, TableHead } from '@/components/ui/table'
import { Spinner } from '@/components/ui/spinner'

const props = defineProps<{
  hostId: string
  networkId: string
}>()

const resourceStore = useResourceStore()

const network = ref<Network | null>(null)
const loading = ref(false)
const operating = ref(false)
const confirmRef = ref<InstanceType<typeof Confirm> | null>(null)

// 系统网络（bridge, host, none）无法删除
const isSystemNetwork = computed(() => {
  const systemNetworks = ['bridge', 'host', 'none']
  return systemNetworks.includes(network.value?.name || '')
})

async function loadNetwork() {
  loading.value = true
  try {
    const res = await networkApi.get(props.hostId, props.networkId)
    network.value = res.data.data
  } catch {
    network.value = null
  } finally {
    loading.value = false
  }
}

async function handleDelete() {
  if (isSystemNetwork.value) return

  const result = await confirmRef.value?.confirm({
    title: '删除确认',
    message: `确定删除网络 "${network.value?.name}"?`,
    type: 'danger'
  })
  if (result && result.confirmed) {
    operating.value = true
    try {
      await networkApi.remove(props.hostId, props.networkId)
      showToast('网络已删除', 'success')
      resourceStore.refreshHostResources(props.hostId)
    } finally {
      operating.value = false
    }
  }
}

watch(() => props.networkId, loadNetwork)
onMounted(loadNetwork)
</script>
