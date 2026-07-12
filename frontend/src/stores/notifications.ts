import { defineStore } from 'pinia'
import { api } from '../api'
import { wsSubscribe } from '../composables/useWs'
import type { Notification } from '../api/types'

let unsubscribe: (() => void) | null = null

export const useNotificationsStore = defineStore('notifications', {
  state: () => ({
    items: [] as Notification[],
    loaded: false,
  }),
  getters: {
    unreadCount: (s) => s.items.filter((n) => !n.isRead).length,
  },
  actions: {
    listen() {
      if (unsubscribe) return
      unsubscribe = wsSubscribe('notification.new', (payload) => {
        this.items.unshift(payload as Notification)
      })
    },
    async load() {
      this.listen()
      this.items = await api.notifications()
      this.loaded = true
    },
    async markAllRead() {
      await api.markAllNotificationsRead()
      this.items.forEach((n) => (n.isRead = true))
    },
  },
})
