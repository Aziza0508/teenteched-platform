<script setup lang="ts">
// Месячный календарь встреч: сетка Пн–Вс, чипы встреч на десктопе, точки на мобиле.
import { computed, ref } from 'vue'
import type { Meeting } from '../../api/types'
import { fmtTime } from '../../utils/format'
import AppIcon from '../ui/AppIcon.vue'

const props = defineProps<{ meetings: Meeting[] }>()
const emit = defineEmits<{ (e: 'selectDay', dateISO: string): void }>()

const WEEKDAYS = ['Пн', 'Вт', 'Ср', 'Чт', 'Пт', 'Сб', 'Вс'] as const
const MONTH_FMT = new Intl.DateTimeFormat('ru-RU', { month: 'long' })

// Текущий отображаемый месяц
const current = ref(new Date())

interface DayCell {
  iso: string
  day: number
  inMonth: boolean
  isToday: boolean
  meetings: Meeting[]
}

// Локальная дата в 'YYYY-MM-DD' (без сдвига часового пояса)
function toLocalISO(d: Date): string {
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  return `${d.getFullYear()}-${m}-${day}`
}

const label = computed(() => {
  const name = MONTH_FMT.format(current.value)
  return name.charAt(0).toUpperCase() + name.slice(1) + ' ' + current.value.getFullYear()
})

function prevMonth() {
  current.value = new Date(current.value.getFullYear(), current.value.getMonth() - 1, 1)
}
function nextMonth() {
  current.value = new Date(current.value.getFullYear(), current.value.getMonth() + 1, 1)
}

const meetingsByDay = computed(() => {
  const map = new Map<string, Meeting[]>()
  for (const m of props.meetings) {
    const iso = toLocalISO(new Date(m.startsAt))
    const arr = map.get(iso)
    if (arr) arr.push(m)
    else map.set(iso, [m])
  }
  for (const arr of map.values()) arr.sort((a, b) => a.startsAt.localeCompare(b.startsAt))
  return map
})

const cells = computed<DayCell[]>(() => {
  const year = current.value.getFullYear()
  const month = current.value.getMonth()
  const first = new Date(year, month, 1)
  // Сдвиг до понедельника недели, в которую попадает 1-е число
  const offset = (first.getDay() + 6) % 7
  const todayIso = toLocalISO(new Date())
  const out: DayCell[] = []
  for (let i = 0; i < 42; i++) {
    const d = new Date(year, month, 1 - offset + i)
    const iso = toLocalISO(d)
    out.push({
      iso,
      day: d.getDate(),
      inMonth: d.getMonth() === month,
      isToday: iso === todayIso,
      meetings: meetingsByDay.value.get(iso) ?? [],
    })
  }
  return out
})
</script>

<template>
  <div class="rounded-card border border-line bg-panel p-4 sm:p-5">
    <!-- Шапка: месяц + переключатели -->
    <div class="mb-4 flex items-center justify-between gap-3">
      <button
        class="grid h-9 w-9 flex-none place-items-center rounded-[11px] border border-line bg-panel2 text-muted transition hover:border-accent-dim hover:text-ink"
        aria-label="Предыдущий месяц"
        @click="prevMonth"
      >
        <AppIcon name="arrowRight" :size="16" :stroke-width="2" class="rotate-180" />
      </button>
      <div class="font-display text-base font-black tracking-tight sm:text-lg">{{ label }}</div>
      <button
        class="grid h-9 w-9 flex-none place-items-center rounded-[11px] border border-line bg-panel2 text-muted transition hover:border-accent-dim hover:text-ink"
        aria-label="Следующий месяц"
        @click="nextMonth"
      >
        <AppIcon name="arrowRight" :size="16" :stroke-width="2" />
      </button>
    </div>

    <!-- Сетка -->
    <div class="grid grid-cols-7 gap-1">
      <div
        v-for="wd in WEEKDAYS"
        :key="wd"
        class="pb-2 text-center text-[10px] font-bold uppercase tracking-widest text-muted2"
      >
        {{ wd }}
      </div>

      <button
        v-for="c in cells"
        :key="c.iso"
        class="flex min-h-[48px] flex-col items-center gap-1 rounded-lg border border-transparent p-1 transition hover:border-accent-dim hover:bg-panel2 sm:min-h-[84px] sm:items-stretch sm:p-1.5"
        :aria-label="`Выбрать день ${c.iso}`"
        @click="emit('selectDay', c.iso)"
      >
        <span
          class="grid h-6 w-6 flex-none place-items-center self-center rounded-full text-xs font-bold sm:self-start"
          :class="[
            c.isToday ? 'text-accent ring-2 ring-accent' : c.inMonth ? 'text-ink' : 'text-muted2',
          ]"
        >
          {{ c.day }}
        </span>

        <!-- Десктоп: чипы с временем и темой -->
        <span v-if="c.meetings.length" class="hidden w-full min-w-0 flex-col gap-1 sm:flex">
          <span
            v-for="m in c.meetings.slice(0, 2)"
            :key="m.id"
            class="block w-full truncate rounded-md bg-accent/15 px-1.5 py-0.5 text-left text-[10px] font-bold leading-4 text-accent"
            :title="m.title"
          >
            {{ fmtTime(m.startsAt) }} {{ m.title }}
          </span>
          <span v-if="c.meetings.length > 2" class="px-1.5 text-left text-[10px] font-bold text-muted">
            +{{ c.meetings.length - 2 }}
          </span>
        </span>

        <!-- Мобильный: жёлтые точки -->
        <span v-if="c.meetings.length" class="flex gap-1 sm:hidden">
          <span
            v-for="i in Math.min(c.meetings.length, 3)"
            :key="i"
            class="h-1.5 w-1.5 rounded-full bg-accent"
          />
        </span>
      </button>
    </div>
  </div>
</template>
