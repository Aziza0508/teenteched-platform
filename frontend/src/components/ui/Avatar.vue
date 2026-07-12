<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(defineProps<{ name: string; color?: string; size?: number }>(), {
  color: '#FFD400',
  size: 34,
})

const initial = computed(() => (props.name.trim()[0] ?? '?').toUpperCase())
const style = computed(() => ({
  width: props.size + 'px',
  height: props.size + 'px',
  fontSize: Math.round(props.size * 0.42) + 'px',
  background: `linear-gradient(135deg, ${props.color}, ${props.color}55)`,
}))
</script>

<template>
  <div
    class="grid flex-none place-items-center rounded-full font-extrabold text-black"
    :style="style"
    :title="name"
  >
    {{ initial }}
  </div>
</template>
