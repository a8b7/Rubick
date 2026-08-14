<template>
  <aside class="flex h-full w-[280px] shrink-0 flex-col border-r border-sidebar-border bg-sidebar">
    <!-- Logo 区域 -->
    <div class="flex h-[60px] items-center justify-between border-b border-sidebar-border px-4">
      <h1 class="text-xl font-bold text-sidebar-foreground">Rubick</h1>
      <Button size="sm" @click="$emit('add-host')">
        <Icon icon="mdi:plus" class="size-4" />
        添加主机
      </Button>
    </div>

    <!-- 主机树 -->
    <div class="flex-1 overflow-y-auto p-2">
      <HostTree
        @select="$emit('select', $event)"
        @create-compose="$emit('create-compose', $event)"
        @pull-image="$emit('pull-image', $event)"
        @build-image="$emit('build-image', $event)"
        @manage-registry="$emit('manage-registry', $event)"
        @batch-containers="$emit('batch-containers', $event)"
      />
    </div>

    <!-- 底部版本信息 -->
    <div class="flex h-[40px] items-center justify-center border-t border-sidebar-border text-xs text-sidebar-foreground/50">
      v1.0.0
    </div>
  </aside>
</template>

<script setup lang="ts">
import { Icon } from '@iconify/vue'
import { Button } from '@/components/ui/button'
import HostTree from './HostTree.vue'

defineEmits<{
  (e: 'add-host'): void
  (e: 'select', selection: { hostId: string; type: string; id: string; name: string }): void
  (e: 'create-compose', hostId: string): void
  (e: 'pull-image', hostId: string): void
  (e: 'build-image', hostId: string): void
  (e: 'manage-registry', hostId: string): void
  (e: 'batch-containers', hostId: string): void
}>()
</script>
