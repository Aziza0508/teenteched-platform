import { defineStore } from 'pinia'
import { api } from '../api'
import { wsSubscribe } from '../composables/useWs'
import type { Conversation, Message } from '../api/types'
import { useAuthStore } from './auth'

let unsubscribe: (() => void) | null = null

export const useChatStore = defineStore('chat', {
  state: () => ({
    conversations: [] as Conversation[],
    activeId: null as string | null,
    messages: {} as Record<string, Message[]>,
    loaded: false,
  }),
  getters: {
    active: (s) => s.conversations.find((c) => c.id === s.activeId) ?? null,
    activeMessages: (s) => (s.activeId ? s.messages[s.activeId] ?? [] : []),
    unreadTotal: (s) => s.conversations.reduce((sum, c) => sum + c.unreadCount, 0),
  },
  actions: {
    listen() {
      if (unsubscribe) return
      unsubscribe = wsSubscribe('message.new', (payload) => {
        this.onIncoming(payload as Message)
      })
    },
    async load() {
      this.listen()
      this.conversations = await api.conversations()
      if (this.activeId && !this.conversations.some((c) => c.id === this.activeId)) {
        // активный диалог не найден среди загруженных — сбрасываем
        this.activeId = null
      }
      this.loaded = true
    },
    async open(id: string) {
      this.activeId = id
      this.messages[id] = await api.messages(id)
      const conv = this.conversations.find((c) => c.id === id)
      if (conv && conv.unreadCount > 0) {
        conv.unreadCount = 0
        await api.markRead(id)
      }
    },
    async send(body: string) {
      if (!this.activeId || !body.trim()) return
      const msg = await api.sendMessage(this.activeId, body.trim())
      this.pushMessage(msg)
    },
    pushMessage(msg: Message) {
      const list = this.messages[msg.conversationId]
      if (list && !list.some((m) => m.id === msg.id)) list.push(msg)
      const conv = this.conversations.find((c) => c.id === msg.conversationId)
      if (conv) {
        conv.lastMessage = msg
        // поднимаем диалог наверх
        this.conversations = [conv, ...this.conversations.filter((c) => c.id !== conv.id)]
      }
    },
    onIncoming(msg: Message) {
      const auth = useAuthStore()
      const mine = msg.senderId === auth.user?.id
      const conv = this.conversations.find((c) => c.id === msg.conversationId)
      if (!conv) {
        // новый диалог — перезагружаем список
        void this.load()
        return
      }
      this.pushMessage(msg)
      if (!mine) {
        if (this.activeId === msg.conversationId && document.visibilityState === 'visible') {
          void api.markRead(msg.conversationId)
        } else {
          conv.unreadCount++
        }
      }
    },
    async startDirect(userId: string) {
      const conv = await api.createConversation({ type: 'direct', memberIds: [userId] })
      if (!this.conversations.some((c) => c.id === conv.id)) {
        this.conversations.unshift(conv)
      }
      await this.open(conv.id)
      return conv
    },
  },
})
