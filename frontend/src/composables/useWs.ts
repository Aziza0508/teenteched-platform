// Единый WebSocket на приложение: подключается после логина,
// авто-reconnect с backoff, подписки по типу события.
import { getToken } from '../api/http'
import type { WsEvent } from '../api/types'

type Handler = (payload: unknown) => void

let socket: WebSocket | null = null
let reconnectTimer: ReturnType<typeof setTimeout> | null = null
let attempts = 0
let shouldRun = false

const handlers = new Map<string, Set<Handler>>()

export function wsSubscribe(event: WsEvent['event'], fn: Handler): () => void {
  if (!handlers.has(event)) handlers.set(event, new Set())
  handlers.get(event)!.add(fn)
  return () => handlers.get(event)?.delete(fn)
}

function url(): string {
  const proto = location.protocol === 'https:' ? 'wss' : 'ws'
  return `${proto}://${location.host}/ws?token=${encodeURIComponent(getToken() ?? '')}`
}

function open() {
  if (!shouldRun || !getToken()) return
  socket = new WebSocket(url())
  socket.onopen = () => {
    attempts = 0
  }
  socket.onmessage = (e) => {
    try {
      const data = JSON.parse(e.data) as WsEvent
      handlers.get(data.event)?.forEach((fn) => fn(data.payload))
    } catch { /* игнорируем мусор */ }
  }
  socket.onclose = () => {
    socket = null
    if (!shouldRun) return
    const delay = Math.min(30000, 1000 * 2 ** attempts++)
    reconnectTimer = setTimeout(open, delay)
  }
}

export function wsConnect() {
  if (shouldRun) return
  shouldRun = true
  open()
}

export function wsDisconnect() {
  shouldRun = false
  if (reconnectTimer) clearTimeout(reconnectTimer)
  socket?.close()
  socket = null
}
