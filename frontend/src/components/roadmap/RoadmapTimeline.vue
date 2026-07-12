<script setup lang="ts">
// Горизонтальный кликабельный таймлайн этапов: линия через все узлы,
// жёлтая заливка прогресса, узлы 46px по статусам (done / in_progress / planned).
import { computed } from 'vue'
import type { Stage, TaskStatus } from '../../api/types'
import AppIcon from '../ui/AppIcon.vue'

const props = defineProps<{
  stages: Stage[]
  selectedId: string | null
}>()

const emit = defineEmits<{ (e: 'select', stage: Stage): void }>()

const SUBS: Record<TaskStatus, string> = {
  done: 'готово',
  in_progress: 'сейчас',
  planned: 'скоро',
}

// Линия идёт от центра первого узла до центра последнего (колонки равной ширины).
const edgePct = computed(() => (props.stages.length > 0 ? 100 / (2 * props.stages.length) : 0))

// Заливка: доля done-этапов + половина за каждый in_progress.
const fillPct = computed(() => {
  const n = props.stages.length
  if (n === 0) return 0
  const score = props.stages.reduce(
    (acc, s) => acc + (s.status === 'done' ? 1 : s.status === 'in_progress' ? 0.5 : 0),
    0,
  )
  return Math.min(100, Math.round((score / n) * 100))
})

const RING = 'shadow-[0_0_0_5px_rgba(255,212,0,.14)]'

function nodeClasses(s: Stage): string {
  const selected = s.id === props.selectedId
  if (s.status === 'done') return `border-accent bg-accent text-black ${selected ? RING : ''}`
  if (s.status === 'in_progress') return `border-accent bg-black text-accent ${RING}`
  return selected
    ? `border-accent-dim bg-panel text-ink ${RING}`
    : 'border-line bg-panel text-muted group-hover:border-accent-dim'
}

function labelClasses(s: Stage): string {
  return s.status !== 'planned' || s.id === props.selectedId ? 'text-ink' : 'text-muted'
}
</script>

<template>
  <div v-if="stages.length > 0" class="overflow-x-auto pb-1">
    <div class="relative w-max min-w-full py-2">
      <!-- линия + жёлтая заливка прогресса -->
      <div
        class="absolute top-[30px] h-[3px] rounded bg-line"
        :style="{ left: `${edgePct}%`, right: `${edgePct}%` }"
      >
        <i class="absolute inset-y-0 left-0 rounded bg-accent" :style="{ width: `${fillPct}%` }" />
      </div>

      <div class="relative flex justify-between gap-1.5">
        <button
          v-for="(s, i) in stages"
          :key="s.id"
          type="button"
          class="group min-w-[96px] flex-1 basis-0 cursor-pointer px-1 text-center"
          :aria-pressed="s.id === selectedId"
          @click="emit('select', s)"
        >
          <span
            class="relative z-[2] mx-auto grid h-[46px] w-[46px] place-items-center rounded-full border-[3px] font-display text-[15px] font-black transition"
            :class="nodeClasses(s)"
          >
            <AppIcon v-if="s.status === 'done'" name="check" :size="20" :stroke-width="2.6" />
            <template v-else>{{ i + 1 }}</template>
          </span>
          <span class="mx-auto mt-3 block max-w-[140px] text-[11.5px] font-bold" :class="labelClasses(s)">
            {{ s.name }}
          </span>
          <span class="mt-0.5 block text-[10px] text-muted2">{{ SUBS[s.status] }}</span>
        </button>
      </div>
    </div>
  </div>
</template>
