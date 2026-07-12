<script setup lang="ts">
// Панель деталей этапа под таймлайном (.stage-detail прототипа):
// шапка «Этап: <имя>» + статус жёлтым, строки задач с иконкой и StatusPill.
import type { Stage, Task, TaskStatus } from '../../api/types'
import AppIcon from '../ui/AppIcon.vue'
import EmptyState from '../ui/EmptyState.vue'
import StatusPill from '../ui/StatusPill.vue'
import { fmtDateShort } from '../../utils/format'

defineProps<{ stage: Stage | null }>()

const emit = defineEmits<{ (e: 'taskClick', task: Task): void }>()

const STATUS_LABELS: Record<TaskStatus, string> = {
  planned: 'Запланирован',
  in_progress: 'В работе',
  done: 'Завершён',
}

function taskSub(t: Task): string {
  if (t.description) return t.description
  if (t.status === 'done') return 'Выполнено'
  if (t.dueDate) return `дедлайн ${fmtDateShort(t.dueDate)}`
  return 'Без срока'
}
</script>

<template>
  <div v-if="stage" class="mt-5 overflow-hidden rounded-card border border-line bg-panel">
    <div class="flex items-center justify-between gap-3 border-b border-line bg-panel2 px-5 py-4">
      <b class="font-display text-[15px] font-extrabold">Этап: {{ stage.name }}</b>
      <span class="whitespace-nowrap text-[11px] font-bold text-accent">{{ STATUS_LABELS[stage.status] }}</span>
    </div>
    <div class="px-5 py-1">
      <EmptyState
        v-if="stage.tasks.length === 0"
        icon="task"
        title="В этом этапе пока нет задач"
        sub="Ментор добавит задачи — они появятся здесь"
      />
      <template v-else>
        <button
          v-for="t in stage.tasks"
          :key="t.id"
          type="button"
          class="flex w-full items-center gap-3.5 border-b border-line py-3.5 text-left transition last:border-b-0 hover:bg-panel2/60"
          @click="emit('taskClick', t)"
        >
          <span class="grid h-[34px] w-[34px] flex-none place-items-center rounded-[9px] bg-panel2 text-accent">
            <AppIcon name="file" :size="17" :stroke-width="1.8" />
          </span>
          <span class="min-w-0 flex-1">
            <b class="block truncate text-[13px] font-bold">{{ t.title }}</b>
            <small class="block truncate text-[11px] text-muted">{{ taskSub(t) }}</small>
          </span>
          <StatusPill :status="t.status" />
        </button>
      </template>
    </div>
  </div>
</template>
