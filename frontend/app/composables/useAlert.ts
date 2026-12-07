import { useState } from '#app'

export type AlertType = 'info' | 'success' | 'warning' | 'error'

export interface DisplayAlertItem {
  id: number
  message: string
  type: AlertType
  duration: number
}

let nextAlertId = 1

export function useAlert() {
  const alerts = useState<DisplayAlertItem[]>('selada_display_alerts', () => [])

  const dismissAlert = (id: number) => {
    alerts.value = alerts.value.filter(a => a.id !== id)
  }

  const showAlert = (
    message: string,
    type: AlertType = 'info',
    duration = 3500
  ): number => {
    const id = nextAlertId++
    alerts.value = [...alerts.value, { id, message, type, duration }]

    if (typeof window !== 'undefined' && duration > 0) {
      window.setTimeout(() => {
        dismissAlert(id)
      }, duration)
    }

    return id
  }

  const clearAlerts = () => {
    alerts.value = []
  }

  return {
    alerts,
    showAlert,
    dismissAlert,
    clearAlerts
  }
}
