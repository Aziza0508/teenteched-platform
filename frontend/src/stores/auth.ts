import { defineStore } from 'pinia'
import { api } from '../api'
import { getToken, setToken } from '../api/http'
import { wsConnect, wsDisconnect } from '../composables/useWs'
import type { User } from '../api/types'

export const ROLE_TITLES: Record<string, string> = {
  super_admin: 'Супер-админ',
  admin: 'Админ',
  mentor: 'Ментор',
  applicant: 'Студент',
}

export const useAuthStore = defineStore('auth', {
  state: () => ({
    user: null as User | null,
    loading: false,
    ready: false, // попытка восстановления сессии завершена
  }),
  getters: {
    isAuthed: (s) => !!s.user,
    role: (s) => s.user?.role ?? null,
    isStaff: (s) => s.user?.role === 'admin' || s.user?.role === 'super_admin',
    fullName: (s) => (s.user ? `${s.user.firstName} ${s.user.lastName}`.trim() : ''),
    roleTitle: (s) => (s.user ? ROLE_TITLES[s.user.role] : ''),
  },
  actions: {
    async login(email: string, password: string) {
      this.loading = true
      try {
        const { token, user } = await api.login(email, password)
        setToken(token)
        this.user = user
        wsConnect()
      } finally {
        this.loading = false
      }
    },
    async restore() {
      if (this.ready) return
      if (getToken()) {
        try {
          this.user = await api.me()
          wsConnect()
        } catch {
          setToken(null)
        }
      }
      this.ready = true
    },
    logout() {
      setToken(null)
      this.user = null
      wsDisconnect()
      // сбрасываем данные других сторов, чтобы после релогина не остался чужой стейт
      // (динамический импорт — избегаем циклической зависимости auth ↔ chat)
      void import('./chat').then((m) => m.useChatStore().$reset())
      void import('./notifications').then((m) => m.useNotificationsStore().$reset())
    },
  },
})
