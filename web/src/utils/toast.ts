import { toast } from 'vue-sonner'

// 统一的 Toast 显示入口，底层使用 vue-sonner（shadcn Toaster）
export function showToast(message: string, type: 'success' | 'error' | 'warning' | 'info') {
  switch (type) {
    case 'success':
      toast.success(message)
      break
    case 'error':
      toast.error(message)
      break
    case 'warning':
      toast.warning(message)
      break
    case 'info':
    default:
      toast.info(message)
      break
  }
}
