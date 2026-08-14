<template>
  <svg
    :viewBox="`0 0 ${W} ${H}`"
    preserveAspectRatio="none"
    class="block h-full w-full"
    aria-hidden="true"
  >
    <polygon
      v-if="points"
      :points="areaPoints"
      :fill="color"
      opacity="0.12"
    />
    <polyline
      v-if="points"
      :points="points"
      fill="none"
      :stroke="color"
      stroke-width="1.5"
      stroke-linejoin="round"
      stroke-linecap="round"
      vector-effect="non-scaling-stroke"
    />
  </svg>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(defineProps<{
  data: number[]
  // 固定纵轴最大值（如内存百分比固定 100）；为 0 时按数据自适应
  max?: number
  color?: string
}>(), {
  max: 0,
  color: 'currentColor',
})

const W = 100
const H = 28

const points = computed(() => {
  const d = props.data
  if (!d || d.length < 2) return ''
  const m = props.max > 0 ? props.max : Math.max(...d, 0.000001)
  const step = W / (d.length - 1)
  return d
    .map((v, i) => {
      const y = H - Math.min(v / m, 1) * (H - 2) - 1
      return `${(i * step).toFixed(2)},${y.toFixed(2)}`
    })
    .join(' ')
})

const areaPoints = computed(() => {
  if (!points.value) return ''
  return `0,${H} ${points.value} ${W},${H}`
})
</script>
