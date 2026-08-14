<template>
  <div class="h-64 overflow-y-auto rounded-md bg-zinc-950 p-3 font-mono text-xs leading-relaxed text-zinc-300">
    <div v-if="!lines.length" class="text-zinc-500">等待输出...</div>
    <div
      v-for="(line, i) in lines"
      :key="i"
      class="whitespace-pre-wrap break-all"
      :class="line.startsWith('ERROR') ? 'text-red-400' : line.startsWith('==>') ? 'text-emerald-400' : ''"
    >{{ line }}</div>
  </div>
</template>

<script setup lang="ts">
defineProps<{ lines: string[] }>()
</script>
