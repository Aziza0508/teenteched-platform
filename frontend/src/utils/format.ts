// Форматирование дат/размеров на русском.

const DATE_FMT = new Intl.DateTimeFormat('ru-RU', { day: '2-digit', month: '2-digit', year: 'numeric' })
const DATE_SHORT = new Intl.DateTimeFormat('ru-RU', { day: '2-digit', month: '2-digit' })
const TIME_FMT = new Intl.DateTimeFormat('ru-RU', { hour: '2-digit', minute: '2-digit' })
const DATETIME_FMT = new Intl.DateTimeFormat('ru-RU', {
  day: '2-digit', month: 'short', hour: '2-digit', minute: '2-digit',
})

export function fmtDate(iso: string | null | undefined): string {
  if (!iso) return '—'
  return DATE_FMT.format(new Date(iso))
}

export function fmtDateShort(iso: string | null | undefined): string {
  if (!iso) return '—'
  return DATE_SHORT.format(new Date(iso))
}

export function fmtTime(iso: string | null | undefined): string {
  if (!iso) return '—'
  return TIME_FMT.format(new Date(iso))
}

export function fmtDateTime(iso: string | null | undefined): string {
  if (!iso) return '—'
  return DATETIME_FMT.format(new Date(iso))
}

// «сегодня 12:40», «вчера», «12.02»
export function fmtRelative(iso: string | null | undefined): string {
  if (!iso) return ''
  const d = new Date(iso)
  const now = new Date()
  const sameDay = d.toDateString() === now.toDateString()
  if (sameDay) return TIME_FMT.format(d)
  const yesterday = new Date(now)
  yesterday.setDate(now.getDate() - 1)
  if (d.toDateString() === yesterday.toDateString()) return 'вчера'
  return DATE_SHORT.format(d)
}

export function fmtSize(bytes: number): string {
  if (!bytes) return ''
  if (bytes < 1024) return bytes + ' Б'
  if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(0) + ' КБ'
  return (bytes / 1024 / 1024).toFixed(1) + ' МБ'
}

// Дней до дедлайна: отрицательное — просрочено.
export function daysUntil(iso: string | null | undefined): number | null {
  if (!iso) return null
  const due = new Date(iso)
  const today = new Date()
  today.setHours(0, 0, 0, 0)
  due.setHours(0, 0, 0, 0)
  return Math.round((due.getTime() - today.getTime()) / 86400000)
}
