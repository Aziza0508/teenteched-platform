<script setup lang="ts">
import AppIcon from './AppIcon.vue'

defineProps<{ icon?: string; title: string; sub?: string }>()
</script>

<template>
  <div class="py-9 text-center text-muted2">
    <AppIcon :name="icon ?? 'file'" :size="34" :stroke-width="1.6" class="mx-auto mb-2.5" />
    <b class="block text-[13px] font-semibold text-muted">{{ title }}</b>
    <span v-if="sub" class="text-xs">{{ sub }}</span>
  </div>
</template>
