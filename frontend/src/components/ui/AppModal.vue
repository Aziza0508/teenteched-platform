<script setup lang="ts">
import AppIcon from './AppIcon.vue'

defineProps<{ title: string }>()
const open = defineModel<boolean>('open', { default: false })
</script>

<template>
  <Teleport to="body">
    <div
      v-if="open"
      class="fixed inset-0 z-50 grid place-items-center bg-black/70 p-4 backdrop-blur-sm"
      @click.self="open = false"
    >
      <div class="fade-in w-full max-w-lg rounded-card border border-line bg-panel shadow-2xl">
        <div class="flex items-center justify-between border-b border-line px-6 py-4">
          <h3 class="font-display text-[15px] font-extrabold">{{ title }}</h3>
          <button
            class="grid h-8 w-8 place-items-center rounded-lg text-muted transition hover:bg-panel2 hover:text-ink"
            aria-label="Закрыть"
            @click="open = false"
          >
            <AppIcon name="x" :size="16" />
          </button>
        </div>
        <div class="max-h-[70vh] overflow-y-auto p-6">
          <slot />
        </div>
        <div v-if="$slots.footer" class="flex justify-end gap-3 border-t border-line px-6 py-4">
          <slot name="footer" />
        </div>
      </div>
    </div>
  </Teleport>
</template>
