<script setup lang="ts">
import { ref, reactive } from 'vue'
import { Icon } from '@iconify/vue'
import {
  AlertDialog,
  AlertDialogContent,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogCancel,
  AlertDialogAction,
} from '@/components/ui/alert-dialog'
import { Checkbox } from '@/components/ui/checkbox'
import { cn } from '@/lib/utils'

interface ConfirmOption {
  key: string
  label: string
  default?: boolean
}

interface ConfirmOptions {
  title?: string
  message: string
  confirmText?: string
  cancelText?: string
  type?: 'danger' | 'warning' | 'info'
  options?: ConfirmOption[]
}

interface ConfirmResult {
  confirmed: boolean
  options?: Record<string, boolean>
}

const open = ref(false)
const options = ref<ConfirmOptions>({
  title: '',
  message: '',
  confirmText: '确认',
  cancelText: '取消',
  type: 'info',
  options: [],
})

const optionValues = reactive<Record<string, boolean>>({})
let resolvePromise: ((value: ConfirmResult) => void) | null = null
// 标记本次确认是否已解决，避免重复 resolve（点击确认/取消与关闭事件可能重叠触发）
let resolved = false

const confirm = (opts: ConfirmOptions): Promise<ConfirmResult> => {
  options.value = {
    title: opts.title || '确认',
    message: opts.message,
    confirmText: opts.confirmText || '确认',
    cancelText: opts.cancelText || '取消',
    type: opts.type || 'info',
    options: opts.options || [],
  }

  // 初始化选项值
  Object.keys(optionValues).forEach(key => delete optionValues[key])
  opts.options?.forEach(opt => {
    optionValues[opt.key] = opt.default || false
  })

  resolved = false
  open.value = true

  return new Promise((resolve) => {
    resolvePromise = resolve
  })
}

const handleConfirm = () => {
  if (resolved) return
  resolved = true
  const result: ConfirmResult = { confirmed: true }
  if (options.value.options && options.value.options.length > 0) {
    result.options = { ...optionValues }
  }
  resolvePromise?.(result)
  resolvePromise = null
}

const handleCancel = () => {
  if (resolved) return
  resolved = true
  resolvePromise?.({ confirmed: false })
  resolvePromise = null
}

// 通过遮罩/ESC 关闭时，视为取消
const onOpenChange = (val: boolean) => {
  open.value = val
  if (!val) handleCancel()
}

// 按类型映射图标与颜色
const getIcon = (): string => {
  const icons: Record<string, string> = {
    danger: 'mdi:alert-circle',
    warning: 'mdi:alert',
    info: 'mdi:information',
  }
  return icons[options.value.type || 'info'] || 'mdi:information'
}

const getIconClass = () => {
  const classes: Record<string, string> = {
    danger: 'text-destructive',
    warning: 'text-amber-500',
    info: 'text-blue-500',
  }
  return classes[options.value.type || 'info']
}

defineExpose({ confirm })
</script>

<template>
  <AlertDialog :open="open" @update:open="onOpenChange">
    <AlertDialogContent>
      <AlertDialogHeader>
        <div class="flex items-start gap-3">
          <Icon
            :icon="getIcon()"
            class="size-6 shrink-0"
            :class="getIconClass()"
          />
          <div class="flex-1">
            <AlertDialogTitle>{{ options.title }}</AlertDialogTitle>
            <AlertDialogDescription class="pt-1">
              {{ options.message }}
            </AlertDialogDescription>
          </div>
        </div>
      </AlertDialogHeader>

      <!-- 额外勾选项 -->
      <div
        v-if="options.options && options.options.length > 0"
        class="flex flex-col gap-2"
      >
        <label
          v-for="opt in options.options"
          :key="opt.key"
          class="flex cursor-pointer items-center gap-2 text-sm"
        >
          <Checkbox v-model:checked="optionValues[opt.key]" />
          <span>{{ opt.label }}</span>
        </label>
      </div>

      <AlertDialogFooter>
        <AlertDialogCancel @click="handleCancel">
          {{ options.cancelText }}
        </AlertDialogCancel>
        <AlertDialogAction
          :class="cn(options.type === 'danger' && 'bg-destructive text-white hover:bg-destructive/90')"
          @click="handleConfirm"
        >
          {{ options.confirmText }}
        </AlertDialogAction>
      </AlertDialogFooter>
    </AlertDialogContent>
  </AlertDialog>
</template>
