<script setup lang="ts">
import { computed } from 'vue'
import type { Task } from '../../api/types'
import AppIcon from '../ui/AppIcon.vue'
import PriorityPill from '../ui/PriorityPill.vue'
import StatusPill from '../ui/StatusPill.vue'
import { daysUntil, fmtDate } from '../../utils/format'

const props = defineProps<{ task: Task }>()

defineEmits<{
  (e: 'toggle'): void
  (e: 'open'): void
}>()

const meta = computed(() => {
  const t = props.task
  if (t.status === 'done') return `Этап: ${t.stageName} · выполнено`
  if (!t.dueDate) return `Этап: ${t.stageName} · без дедлайна`
  return `Этап: ${t.stageName} · дедлайн ${fmtDate(t.dueDate)}`
})

const overdue = computed(() => {
  const t = props.task
  if (t.status === 'done' || !t.dueDate) return false
  const d = daysUntil(t.dueDate)
  return d !== null && d < 0
})

const subDone = computed(() => props.task.subtasks.filter((s) => s.isDone).length)
</script>

<template>
  <div
    class="mb-[9px] flex cursor-pointer items-center gap-3.5 rounded-[13px] border border-line bg-panel px-[18px] py-[15px] transition last:mb-0 hover:translate-x-[3px] hover:border-accent-dim"
    role="button"
    tabindex="0"
    @click="$emit('open')"
    @keydown.enter="$emit('open')"
  >
    <!-- чекбокс -->
    <button
      class="grid h-[22px] w-[22px] flex-none place-items-center rounded-md border-2 transition"
      :class="task.status === 'done' ? 'border-accent bg-accent' : 'border-muted2 hover:border-accent-dim'"
      :aria-label="task.status === 'done' ? 'Вернуть задачу в план' : 'Отметить задачу выполненной'"
      @click.stop="$emit('toggle')"
    >
      <AppIcon v-if="task.status === 'done'" name="check" :size="13" :stroke-width="3" class="text-black" />
    </button>

    <!-- название + подпись -->
    <div class="min-w-0 flex-1">
      <b class="block truncate text-[13.5px] font-bold" :class="task.status === 'done' ? 'text-muted' : ''">
        {{ task.title }}
      </b>
      <small class="block truncate text-[11.5px]" :class="overdue ? 'text-danger' : 'text-muted'">
        {{ meta }}
      </small>
    </div>

    <!-- счётчик подзадач -->
    <span
      v-if="task.subtasks.length > 0"
      class="hidden flex-none items-center gap-1.5 text-[11px] font-semibold text-muted2 sm:flex"
      :title="`Подзадачи: ${subDone} из ${task.subtasks.length}`"
    >
      <AppIcon name="task" :size="13" />
      {{ subDone }}/{{ task.subtasks.length }}
    </span>

    <PriorityPill :priority="task.priority" class="hidden flex-none sm:inline-block" />
    <StatusPill :status="task.status" class="flex-none" />
  </div>
</template>
