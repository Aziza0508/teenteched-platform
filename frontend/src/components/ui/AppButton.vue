<script setup lang="ts">
withDefaults(defineProps<{
  variant?: 'primary' | 'ghost' | 'subtle' | 'danger'
  size?: 'sm' | 'md'
  type?: 'button' | 'submit'
  disabled?: boolean
}>(), {
  variant: 'primary',
  size: 'md',
  type: 'button',
  disabled: false,
})

const VARIANTS = {
  primary: 'bg-accent text-black hover:-translate-y-px hover:shadow-[0_8px_24px_rgba(255,212,0,.22)]',
  ghost: 'border border-accent-dim text-accent hover:bg-accent/10',
  subtle: 'border border-line bg-panel text-muted hover:border-accent-dim hover:text-ink',
  danger: 'border border-danger/50 text-danger hover:bg-danger/10',
}
const SIZES = {
  sm: 'px-3.5 py-2 text-xs',
  md: 'px-5 py-3 text-[13px]',
}
</script>

<template>
  <button
    :type="type"
    :disabled="disabled"
    class="inline-flex items-center justify-center gap-2 rounded-xl font-extrabold tracking-wide transition disabled:cursor-not-allowed disabled:opacity-50"
    :class="[VARIANTS[variant], SIZES[size]]"
  >
    <slot />
  </button>
</template>
