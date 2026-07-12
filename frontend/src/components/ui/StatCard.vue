<script setup lang="ts">
import AppIcon from './AppIcon.vue'

defineProps<{
  icon: string
  label: string
  value: string
  sub?: string
  warn?: boolean
}>()
</script>

<template>
  <div
    class="relative overflow-hidden rounded-card border border-line bg-panel p-5 transition hover:-translate-y-0.5 hover:border-accent-dim"
  >
    <div class="flex items-center gap-2 text-[11px] tracking-wide text-muted">
      <AppIcon :name="icon" :size="15" class="text-accent" />
      {{ label }}
    </div>
    <div class="mt-2.5 font-display text-4xl font-black leading-none">{{ value }}</div>
    <div v-if="sub" class="mt-1 text-xs" :class="warn ? 'text-accent' : 'text-good'">{{ sub }}</div>
    <div
      class="pointer-events-none absolute -bottom-3.5 -right-3.5 select-none font-display text-[88px] font-black leading-none text-white opacity-[0.03]"
    >
      {{ value }}
    </div>
  </div>
</template>
