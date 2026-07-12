<script setup lang="ts">
defineProps<{
  label?: string
  options: Array<{ value: string; label: string }>
  placeholder?: string
}>()

const model = defineModel<string>({ default: '' })
</script>

<template>
  <label class="block">
    <span v-if="label" class="mb-1.5 block text-[11px] font-bold uppercase tracking-widest text-muted">{{ label }}</span>
    <select
      v-model="model"
      class="w-full appearance-none rounded-xl border border-line bg-panel2 px-4 py-3 text-[13.5px] text-ink transition focus:border-accent-dim focus:outline-none"
    >
      <option v-if="placeholder" value="" disabled>{{ placeholder }}</option>
      <option v-for="o in options" :key="o.value" :value="o.value">{{ o.label }}</option>
    </select>
  </label>
</template>
