<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import type { Notification } from '../api/types'
import { useNotificationsStore } from '../stores/notifications'
import AppButton from '../components/ui/AppButton.vue'
import AppIcon from '../components/ui/AppIcon.vue'
import EmptyState from '../components/ui/EmptyState.vue'
import { fmtDateTime } from '../utils/format'

const store = useNotificationsStore()
const router = useRouter()

const loading = ref(false)
const marking = ref(false)
const error = ref('')

const KIND_ICONS: Record<string, string> = {
  message: 'chat',
  deadline: 'clock',
  meeting: 'cal',
  task_assigned: 'task',
  mentor_assigned: 'users',
  info: 'bell',
}

function iconFor(kind: string): string {
  return KIND_ICONS[kind] ?? 'bell'
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    await store.load()
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Не удалось загрузить уведомления'
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  if (!store.loaded) void load()
})

async function markAll() {
  marking.value = true
  error.value = ''
  try {
    await store.markAllRead()
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Не удалось отметить уведомления прочитанными'
  } finally {
    marking.value = false
  }
}

function open(n: Notification) {
  void router.push(n.link || '/')
}
</script>

<template>
  <div class="fade-in">
    <!-- Заголовок -->
    <div class="mb-6 flex flex-wrap items-end justify-between gap-4">
      <div>
        <div class="mb-2 font-display text-[11px] uppercase tracking-[.24em] text-accent">Обновления</div>
        <h2 class="font-display text-3xl font-black">Уведомления</h2>
        <p class="mt-2 text-sm text-muted">
          {{ store.unreadCount > 0 ? `Непрочитанных: ${store.unreadCount}` : 'Все уведомления прочитаны' }}
        </p>
      </div>
      <AppButton
        variant="subtle"
        :disabled="marking || store.unreadCount === 0"
        @click="markAll"
      >
        <AppIcon name="check" :size="15" :stroke-width="2.4" />
        Прочитать все
      </AppButton>
    </div>

    <!-- Ошибка -->
    <div
      v-if="error"
      class="fade-in mb-4 flex flex-wrap items-center gap-3 rounded-card border border-danger/50 bg-danger/10 px-5 py-4"
    >
      <AppIcon name="x" :size="18" class="flex-none text-danger" />
      <div class="min-w-0 text-sm text-danger">
        <b class="font-bold">Что-то пошло не так.</b>
        <span class="text-danger/80"> {{ error }}</span>
      </div>
      <AppButton v-if="!store.loaded" variant="danger" size="sm" class="ml-auto" @click="load">
        Повторить
      </AppButton>
    </div>

    <!-- Загрузка -->
    <div v-if="loading" class="flex flex-col gap-2.5">
      <div v-for="i in 5" :key="i" class="h-[74px] animate-pulse rounded-card border border-line bg-panel" />
    </div>

    <!-- Пусто -->
    <div v-else-if="!error && store.items.length === 0" class="rounded-card border border-line bg-panel">
      <EmptyState
        icon="bell"
        title="Уведомлений пока нет"
        sub="Новые события — задачи, встречи и сообщения — появятся здесь"
      />
    </div>

    <!-- Список -->
    <div v-else class="flex flex-col gap-2.5">
      <button
        v-for="n in store.items"
        :key="n.id"
        class="flex w-full items-start gap-3.5 rounded-card border border-line bg-panel p-4 text-left transition hover:border-accent-dim hover:bg-panel2"
        @click="open(n)"
      >
        <span
          class="mt-[13px] h-2 w-2 flex-none rounded-full"
          :class="n.isRead ? 'bg-line' : 'bg-accent'"
          :aria-label="n.isRead ? 'Прочитано' : 'Не прочитано'"
        />
        <span class="grid h-[34px] w-[34px] flex-none place-items-center rounded-[9px] bg-panel2">
          <AppIcon :name="iconFor(n.kind)" :size="16" class="text-accent" />
        </span>
        <span class="min-w-0 flex-1">
          <b class="block text-[13.5px] font-bold" :class="n.isRead ? 'text-muted' : 'text-ink'">
            {{ n.title }}
          </b>
          <span class="mt-0.5 block text-[12px] leading-relaxed text-muted">{{ n.body }}</span>
        </span>
        <span class="flex-none whitespace-nowrap pt-0.5 text-[11px] text-muted2">
          {{ fmtDateTime(n.createdAt) }}
        </span>
      </button>
    </div>
  </div>
</template>
