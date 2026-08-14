import { defineStore } from 'pinia'
import { ref } from 'vue'

// Docker 事件（由后端 /ws/events 推送，已带上所属主机）
export interface DockerEvent {
  hostId: string
  // container | image | volume | network
  type: string
  // 如 start / stop / die / destroy / pull / delete ...
  action: string
  actorId: string
  attributes: Record<string, string>
  timeNano: number
}

// Docker 事件中心：连接管理在 AppLayout，各组件通过 watch seq 感知相关事件
export const useEventsStore = defineStore('events', () => {
  const lastEvent = ref<DockerEvent | null>(null)
  // 递增序号：同一事件重复触发（内容相同）时也能被 watch 捕获
  const seq = ref(0)

  function push(ev: DockerEvent) {
    lastEvent.value = ev
    seq.value++
  }

  return { lastEvent, seq, push }
})
