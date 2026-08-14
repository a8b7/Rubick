<template>
  <div class="host-tree">
    <div v-if="hostStore.loading" class="flex justify-center py-8">
      <Spinner class="size-6" />
    </div>

    <div v-else-if="hostStore.hosts.length === 0" class="py-8 text-center text-muted-foreground">
      <Icon icon="mdi:server-off" class="mb-2 size-10" />
      <p>暂无主机</p>
      <p class="text-sm">点击上方按钮添加主机</p>
    </div>

    <div v-else class="space-y-1">
      <HostTreeNode
        v-for="host in hostStore.hosts"
        :key="host.id"
        :host="host"
        @select="$emit('select', $event)"
        @create-compose="$emit('create-compose', $event)"
        @pull-image="$emit('pull-image', $event)"
        @build-image="$emit('build-image', $event)"
        @manage-registry="$emit('manage-registry', $event)"
        @batch-containers="$emit('batch-containers', $event)"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { Icon } from '@iconify/vue'
import { Spinner } from '@/components/ui/spinner'
import { useHostStore } from '@/stores'
import HostTreeNode from './HostTreeNode.vue'

defineEmits<{
  (e: 'select', selection: { hostId: string; type: string; id: string; name: string }): void
  (e: 'create-compose', hostId: string): void
  (e: 'pull-image', hostId: string): void
  (e: 'build-image', hostId: string): void
  (e: 'manage-registry', hostId: string): void
  (e: 'batch-containers', hostId: string): void
}>()

const hostStore = useHostStore()
</script>
