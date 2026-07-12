<script setup lang="ts">
withDefaults(defineProps<{
  label?: string
  type?: string
  placeholder?: string
  required?: boolean
  autocomplete?: string
}>(), {
  type: 'text',
  placeholder: '',
  required: false,
})

const model = defineModel<string>({ default: '' })
</script>

<template>
  <label class="block">
    <span v-if="label" class="mb-1.5 block text-[11px] font-bold uppercase tracking-widest text-muted">{{ label }}</span>
    <input
      v-model="model"
      :type="type"
      :placeholder="placeholder"
      :required="required"
      :autocomplete="autocomplete"
      class="w-full rounded-xl border border-line bg-panel2 px-4 py-3 text-[13.5px] text-ink placeholder-muted2 transition focus:border-accent-dim focus:outline-none"
    />
  </label>
</template>
