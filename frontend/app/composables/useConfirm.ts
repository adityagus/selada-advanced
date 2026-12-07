import { useState } from '#app'

export type ConfirmVariant = 'danger' | 'warning' | 'info'

export interface ConfirmOptions {
  title?: string
  message: string
  confirmText?: string
  cancelText?: string
  variant?: ConfirmVariant
}

interface ConfirmState {
  show: boolean
  title: string
  message: string
  confirmText: string
  cancelText: string
  variant: ConfirmVariant
}

let pendingResolver: ((value: boolean) => void) | null = null

export function useConfirm() {
  const confirmState = useState<ConfirmState>('selada_confirm_dialog', () => ({
    show: false,
    title: 'Konfirmasi',
    message: '',
    confirmText: 'Ya, Lanjutkan',
    cancelText: 'Batal',
    variant: 'warning'
  }))

  const resolveConfirm = (result: boolean) => {
    confirmState.value.show = false
    if (pendingResolver) {
      const resolve = pendingResolver
      pendingResolver = null
      resolve(result)
    }
  }

  const showConfirm = (input: string | ConfirmOptions): Promise<boolean> => {
    const opts: ConfirmOptions = typeof input === 'string' ? { message: input } : input

    if (pendingResolver) {
      pendingResolver(false)
      pendingResolver = null
    }

    confirmState.value = {
      show: true,
      title: opts.title || 'Konfirmasi',
      message: opts.message,
      confirmText: opts.confirmText || 'Ya, Lanjutkan',
      cancelText: opts.cancelText || 'Batal',
      variant: opts.variant || 'warning'
    }

    return new Promise<boolean>((resolve) => {
      pendingResolver = resolve
    })
  }

  return {
    confirmState,
    showConfirm,
    resolveConfirm
  }
}
