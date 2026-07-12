<script setup lang="ts">
defineProps<{ tabs: Array<{ key: string; label: string }> }>()
const model = defineModel<string>({ required: true })
</script>

<template>
  <div class="inline-flex rounded-xl border border-line bg-panel p-1">
    <button
      v-for="t in tabs"
      :key="t.key"
      class="rounded-lg px-4 py-2 text-[12.5px] font-bold transition"
      :class="model === t.key ? 'bg-accent text-black' : 'text-muted hover:text-ink'"
      @click="model = t.key"
    >
      {{ t.label }}
    </button>
  </div>
</template>
