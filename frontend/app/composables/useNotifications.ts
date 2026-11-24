import { useState } from '#app'
import { useApi } from '~/composables/useApi'

export interface AppNotification {
  id: number
  recipient_username: string
  sender_username?: string
  category: 'followup' | 'leaderboard' | 'incentive' | 'transaction' | 'broadcast' | 'system' | string
  type: 'urgent' | 'warning' | 'success' | 'info' | string
  title: string
  message: string
  customer_name?: string
  reminder_date?: string | null
  target_link?: string
  is_read: boolean
  created_at: string
}

export function useNotifications() {
  const notifications = useState<AppNotification[]>('selada_notifications', () => [])
  const unreadCount = useState<number>('selada_notifications_unread', () => 0)
  const canBroadcast = useState<boolean>('selada_notifications_can_broadcast', () => false)
  const isLoading = useState<boolean>('selada_notifications_loading', () => false)

  const fetchNotifications = async () => {
    isLoading.value = true
    try {
      const { data } = await useApi<{
        notifications: AppNotification[]
        unread_count: number
        can_broadcast: boolean
      }>('/notifications')
      if (data) {
        notifications.value = Array.isArray(data.notifications) ? data.notifications : []
        unreadCount.value = Number(data.unread_count || 0)
        canBroadcast.value = Boolean(data.can_broadcast)
      }
    } catch {
      // Keep existing state on transient errors
    } finally {
      isLoading.value = false
    }
  }

  const markAsRead = async (item: AppNotification) => {
    if (item.is_read) return
    item.is_read = true
    unreadCount.value = Math.max(0, unreadCount.value - 1)
    try {
      await useApi(`/notifications/${item.id}/read`, { method: 'PATCH' })
    } catch {}
  }

  const markAllAsRead = async () => {
    notifications.value.forEach((n) => {
      n.is_read = true
    })
    unreadCount.value = 0
    try {
      await useApi('/notifications/read-all', { method: 'POST' })
    } catch {}
  }

  const sendBroadcast = async (payload: {
    title: string
    message: string
    type: string
    target_link?: string
    reminder_date?: string
  }) => {
    const { data, error } = await useApi<{ message: string; recipient_count: number }>('/notifications/broadcast', {
      method: 'POST',
      body: payload
    })
    if (error || !data) {
      throw new Error(error || 'Gagal mengirim pengumuman broadcast')
    }
    await fetchNotifications()
    return data
  }

  return {
    notifications,
    unreadCount,
    canBroadcast,
    isLoading,
    fetchNotifications,
    markAsRead,
    markAllAsRead,
    sendBroadcast
  }
}
