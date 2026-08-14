<template>
  <Tabs
    class="border-b border-border bg-card px-4 py-2"
    :model-value="modelValue"
    @update:model-value="(v) => emit('update:modelValue', v as TabValue)"
  >
    <TabsList>
      <TabsTrigger value="detail">
        <Icon icon="mdi:information-outline" class="size-4" />
        <span>详情</span>
      </TabsTrigger>
      <TabsTrigger v-if="type === 'container'" value="stats">
        <Icon icon="mdi:chart-line" class="size-4" />
        <span>监控</span>
      </TabsTrigger>
      <TabsTrigger v-if="type === 'container' || type === 'compose'" value="logs">
        <Icon icon="mdi:text-box-outline" class="size-4" />
        <span>日志</span>
      </TabsTrigger>
      <TabsTrigger v-if="type === 'container'" value="terminal">
        <Icon icon="mdi:console" class="size-4" />
        <span>终端</span>
      </TabsTrigger>
    </TabsList>
  </Tabs>
</template>

<script setup lang="ts">
import { Icon } from '@iconify/vue'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'

type TabValue = 'detail' | 'stats' | 'logs' | 'terminal'

defineProps<{
  modelValue: TabValue
  type: string
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: TabValue): void
}>()
</script>
