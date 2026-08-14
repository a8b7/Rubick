<template>
  <div class="resource-group">
    <!-- 分组标题 -->
    <div
      :class="[
        'flex cursor-pointer items-center gap-2 rounded px-2 py-1 transition-colors',
        expanded ? 'bg-muted/50' : 'hover:bg-muted/30'
      ]"
      @click="$emit('toggle')"
    >
      <Icon
        :icon="expanded ? 'mdi:chevron-down' : 'mdi:chevron-right'"
        class="size-3.5 text-muted-foreground/70"
      />
      <Icon
        :icon="getIcon()"
        class="size-4"
        :class="type === 'container' && runningCount > 0 ? 'text-emerald-500' : getIconColor()"
        :title="type === 'container' && runningCount > 0 ? `${runningCount}/${items.length} 运行中` : undefined"
      />
      <span class="text-sm text-foreground/80">{{ getLabel() }}</span>
      <span class="ml-auto text-xs text-muted-foreground/70">{{ items.length }}</span>
      <!-- 镜像分组：模块级操作 -->
      <template v-if="type === 'image'">
        <Button
          variant="ghost"
          size="icon-xs"
          title="拉取镜像"
          @click.stop="$emit('pull-image', hostId)"
        >
          <Icon icon="mdi:download" class="size-4" />
        </Button>
        <Button
          variant="ghost"
          size="icon-xs"
          title="构建镜像"
          @click.stop="$emit('build-image', hostId)"
        >
          <Icon icon="mdi:hammer-wrench" class="size-4" />
        </Button>
        <Button
          variant="ghost"
          size="icon-xs"
          title="Registry 凭据管理"
          @click.stop="$emit('manage-registry', hostId)"
        >
          <Icon icon="mdi:registry" class="size-4" />
        </Button>
      </template>
      <!-- 容器分组：批量操作 -->
      <Button
        v-if="type === 'container'"
        variant="ghost"
        size="icon-xs"
        title="批量操作容器"
        @click.stop="$emit('batch-containers', hostId)"
      >
        <Icon icon="mdi:checkbox-multiple-marked-outline" class="size-4" />
      </Button>
      <!-- Compose 类型的添加按钮 -->
      <Button
        v-if="type === 'compose'"
        variant="ghost"
        size="icon-xs"
        title="创建项目"
        @click.stop="$emit('create', hostId)"
      >
        <Icon icon="mdi:plus" class="size-4" />
      </Button>
    </div>

    <!-- 资源列表 -->
    <div v-show="expanded" class="ml-4 mt-0.5 space-y-0.5">
      <!-- 容器类型：按 compose 项目分组 -->
      <template v-if="type === 'container'">
        <!-- Compose 项目分组 -->
        <template v-for="group in composeGroups" :key="group.name">
          <div
            :class="[
              'flex cursor-pointer items-center gap-2 rounded px-2 py-1 transition-colors',
              'hover:bg-muted/50'
            ]"
            @click="toggleComposeGroup(group.name)"
          >
            <Icon
              :icon="expandedComposeGroups.has(group.name) ? 'mdi:chevron-down' : 'mdi:chevron-right'"
              class="size-3.5 text-muted-foreground/60"
            />
            <Icon
              icon="mdi:file-document-outline"
              class="size-3.5"
              :class="getRunningCount(group.containers) > 0 ? 'text-emerald-500' : 'text-muted-foreground'"
              :title="getRunningCount(group.containers) > 0 ? `${getRunningCount(group.containers)}/${group.containers.length} 运行中` : undefined"
            />
            <span class="text-sm text-foreground/70">{{ group.name }}</span>
            <span class="ml-auto text-xs text-muted-foreground/60">{{ group.containers.length }}</span>
          </div>
          <!-- 项目下的容器 -->
          <div v-show="expandedComposeGroups.has(group.name)" class="ml-4 space-y-0.5">
            <div
              v-for="item in group.containers"
              :key="(item as Container).id"
              :class="[
                'flex cursor-pointer items-center gap-2 rounded px-2 py-1 transition-colors',
                'hover:bg-primary/10 hover:text-primary'
              ]"
              @click="handleSelect(item)"
            >
              <span
                class="size-1.5 shrink-0 rounded-full"
                :class="(item as Container).state === 'running' ? 'bg-emerald-500' : 'bg-destructive'"
              ></span>
              <span class="flex-1 truncate text-sm">{{ (item as Container).name }}</span>
            </div>
          </div>
        </template>

        <!-- 独立容器（不属于 compose 项目） -->
        <template v-if="standaloneContainers.length > 0">
          <div
            :class="[
              'flex cursor-pointer items-center gap-2 rounded px-2 py-1 transition-colors',
              'hover:bg-muted/50'
            ]"
            @click="toggleComposeGroup('__standalone__')"
          >
            <Icon
              :icon="expandedComposeGroups.has('__standalone__') ? 'mdi:chevron-down' : 'mdi:chevron-right'"
              class="size-3.5 text-muted-foreground/60"
            />
            <Icon
              icon="mdi:cube-outline"
              class="size-3.5"
              :class="getRunningCount(standaloneContainers) > 0 ? 'text-emerald-500' : 'text-muted-foreground/70'"
              :title="getRunningCount(standaloneContainers) > 0 ? `${getRunningCount(standaloneContainers)}/${standaloneContainers.length} 运行中` : undefined"
            />
            <span class="text-sm text-foreground/60">独立容器</span>
            <span class="ml-auto text-xs text-muted-foreground/60">{{ standaloneContainers.length }}</span>
          </div>
          <div v-show="expandedComposeGroups.has('__standalone__')" class="ml-4 space-y-0.5">
            <div
              v-for="item in standaloneContainers"
              :key="(item as Container).id"
              :class="[
                'flex cursor-pointer items-center gap-2 rounded px-2 py-1 transition-colors',
                'hover:bg-primary/10 hover:text-primary'
              ]"
              @click="handleSelect(item)"
            >
              <span
                class="size-1.5 shrink-0 rounded-full"
                :class="(item as Container).state === 'running' ? 'bg-emerald-500' : 'bg-destructive'"
              ></span>
              <span class="flex-1 truncate text-sm">{{ (item as Container).name }}</span>
            </div>
          </div>
        </template>

        <div v-if="items.length === 0" class="px-2 py-1 text-xs text-muted-foreground/60">
          暂无容器
        </div>
      </template>

      <!-- 非容器类型：直接显示列表 -->
      <template v-else>
        <div
          v-for="item in items"
          :key="getItemKey(item)"
          :class="[
            'flex cursor-pointer items-center gap-2 rounded px-2 py-1 transition-colors',
            'hover:bg-primary/10 hover:text-primary'
          ]"
          @click="handleSelect(item)"
        >
          <Icon :icon="getItemIcon(item)" class="size-3.5 shrink-0 text-muted-foreground/70" />
          <span class="flex-1 truncate text-sm">{{ getItemName(item) }}</span>
        </div>

        <div v-if="items.length === 0" class="px-2 py-1 text-xs text-muted-foreground/60">
          暂无资源
        </div>
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { Icon } from '@iconify/vue'
import { Button } from '@/components/ui/button'
import type { Container } from '@/api/container'
import type { Image } from '@/api/image'
import type { Volume } from '@/api/volume'
import type { Network } from '@/api/network'
import type { ComposeProject } from '@/api/compose'

interface ComposeGroup {
  name: string
  containers: Container[]
}

const props = defineProps<{
  hostId: string
  type: 'container' | 'image' | 'volume' | 'network' | 'compose'
  items: Container[] | Image[] | Volume[] | Network[] | ComposeProject[]
  expanded: boolean
}>()

const emit = defineEmits<{
  (e: 'toggle'): void
  (e: 'select', selection: { hostId: string; type: string; id: string; name: string }): void
  (e: 'create', hostId: string): void
  (e: 'pull-image', hostId: string): void
  (e: 'build-image', hostId: string): void
  (e: 'manage-registry', hostId: string): void
  (e: 'batch-containers', hostId: string): void
}>()

// Compose 分组展开状态
const expandedComposeGroups = ref<Set<string>>(new Set())

// 按 compose 项目分组
const composeGroups = computed<ComposeGroup[]>(() => {
  if (props.type !== 'container') return []

  const containers = props.items as Container[]
  const groupMap = new Map<string, Container[]>()

  containers.forEach(container => {
    const projectName = container.labels?.['com.docker.compose.project']
    if (projectName) {
      if (!groupMap.has(projectName)) {
        groupMap.set(projectName, [])
      }
      groupMap.get(projectName)!.push(container)
    }
  })

  return Array.from(groupMap.entries())
    .map(([name, containers]) => ({ name, containers }))
    .sort((a, b) => a.name.localeCompare(b.name))
})

// 独立容器（不属于任何 compose 项目）
const standaloneContainers = computed<Container[]>(() => {
  if (props.type !== 'container') return []

  const containers = props.items as Container[]
  return containers.filter(c => !c.labels?.['com.docker.compose.project'])
})

// 运行中的容器数量（顶层「容器」分组的绿点）
const runningCount = computed<number>(() => {
  if (props.type !== 'container') return 0
  return (props.items as Container[]).filter(c => c.state === 'running').length
})

// 指定容器列表中运行中的数量（Compose 子分组/独立容器分组的绿点）
function getRunningCount(containers: Container[]): number {
  return containers.filter(c => c.state === 'running').length
}

function toggleComposeGroup(name: string) {
  if (expandedComposeGroups.value.has(name)) {
    expandedComposeGroups.value.delete(name)
  } else {
    expandedComposeGroups.value.add(name)
  }
}

function getIcon(): string {
  switch (props.type) {
    case 'container':
      return 'mdi:cube-outline'
    case 'image':
      return 'mdi:image-outline'
    case 'volume':
      return 'mdi:folder-outline'
    case 'network':
      return 'mdi:lan'
    case 'compose':
      return 'mdi:file-document-outline'
    default:
      return 'mdi:file-outline'
  }
}

// 资源类型对应的图标颜色
function getIconColor(): string {
  switch (props.type) {
    case 'container':
      return 'text-blue-500'
    case 'image':
      return 'text-amber-500'
    case 'volume':
      return 'text-emerald-500'
    case 'network':
      return 'text-primary'
    case 'compose':
      return 'text-muted-foreground'
    default:
      return 'text-muted-foreground'
  }
}

function getLabel(): string {
  switch (props.type) {
    case 'container':
      return '容器'
    case 'image':
      return '镜像'
    case 'volume':
      return '卷'
    case 'network':
      return '网络'
    case 'compose':
      return 'Compose 项目'
    default:
      return '资源'
  }
}

function getItemName(item: Container | Image | Volume | Network | ComposeProject): string {
  if (props.type === 'container') {
    return (item as Container).name
  }
  if (props.type === 'image') {
    const tags = (item as Image).repo_tags
    if (tags && tags.length > 0 && tags[0]) {
      return tags[0]
    }
    return (item as Image).id.substring(0, 12)
  }
  if (props.type === 'volume') {
    return (item as Volume).name
  }
  if (props.type === 'network') {
    return (item as Network).name
  }
  if (props.type === 'compose') {
    return (item as ComposeProject).name
  }
  return 'Unknown'
}

function getItemKey(item: Container | Image | Volume | Network | ComposeProject): string {
  if (props.type === 'volume') {
    return (item as Volume).name
  }
  if (props.type === 'container') {
    return (item as Container).id
  }
  if (props.type === 'image') {
    return (item as Image).id
  }
  if (props.type === 'network') {
    return (item as Network).id
  }
  if (props.type === 'compose') {
    return (item as ComposeProject).id
  }
  return 'unknown'
}

function getItemIcon(item: Container | Image | Volume | Network | ComposeProject): string {
  if (props.type === 'container') {
    return (item as Container).state === 'running' ? 'mdi:cube' : 'mdi:cube-outline'
  }
  if (props.type === 'compose') {
    return (item as ComposeProject).status === 'running' ? 'mdi:file-document' : 'mdi:file-document-outline'
  }
  return getIcon()
}

function handleSelect(item: Container | Image | Volume | Network | ComposeProject) {
  let id: string
  if (props.type === 'volume') {
    id = (item as Volume).name
  } else if (props.type === 'container') {
    id = (item as Container).id
  } else if (props.type === 'image') {
    id = (item as Image).id
  } else if (props.type === 'network') {
    id = (item as Network).id
  } else {
    id = (item as ComposeProject).id
  }

  emit('select', {
    hostId: props.hostId,
    type: props.type,
    id,
    name: getItemName(item),
  })
}
</script>
