<script setup lang="ts">
import type { TaskPriority } from '../../api/types'

defineProps<{ priority: TaskPriority }>()

const LABELS: Record<TaskPriority, string> = {
  required: 'Обязательно',
  recommended: 'Рекомендуется',
  optional: 'По желанию',
}
const CLASSES: Record<TaskPriority, string> = {
  required: 'bg-accent/15 text-accent',
  recommended: 'bg-[#232323] text-muted',
  optional: 'bg-[#1a1a1a] text-muted2',
}
</script>

<template>
  <span class="whitespace-nowrap rounded-full px-2.5 py-1 text-[10.5px] font-bold tracking-wide" :class="CLASSES[priority]">
    {{ LABELS[priority] }}
  </span>
</template>
