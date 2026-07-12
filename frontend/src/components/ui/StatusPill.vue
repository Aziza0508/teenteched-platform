<script setup lang="ts">
import type { TaskStatus } from '../../api/types'

defineProps<{ status: TaskStatus }>()

const LABELS: Record<TaskStatus, string> = {
  planned: 'Запланировано',
  in_progress: 'В работе',
  done: 'Готово',
}
const CLASSES: Record<TaskStatus, string> = {
  planned: 'bg-[#232323] text-muted',
  in_progress: 'bg-accent/15 text-accent',
  done: 'bg-good/15 text-good',
}
</script>

<template>
  <span class="whitespace-nowrap rounded-full px-3 py-1 text-[11px] font-bold" :class="CLASSES[status]">
    {{ LABELS[status] }}
  </span>
</template>
