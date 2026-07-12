<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '../../api'
import type { StudentSummary, User } from '../../api/types'
import { useChatStore } from '../../stores/chat'
import AppButton from '../../components/ui/AppButton.vue'
import AppIcon from '../../components/ui/AppIcon.vue'
import Avatar from '../../components/ui/Avatar.vue'
import EmptyState from '../../components/ui/EmptyState.vue'
import { fmtDateTime } from '../../utils/format'

const router = useRouter()
const chat = useChatStore()

const students = ref<StudentSummary[]>([])
const loading = ref(true)
const error = ref('')
const actionError = ref('')
const chatLoadingId = ref<string | null>(null)

async function load() {
  loading.value = true
  error.value = ''
  try {
    students.value = await api.mentorStudents()
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Не удалось загрузить список студентов'
  } finally {
    loading.value = false
  }
}

onMounted(load)

function fullName(u: User): string {
  return `${u.firstName} ${u.lastName}`.trim()
}

function plural(n: number, one: string, few: string, many: string): string {
  const mod10 = n % 10
  const mod100 = n % 100
  if (mod10 === 1 && mod100 !== 11) return one
  if (mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14)) return few
  return many
}

function openTasksLabel(n: number): string {
  return `${n} ${plural(n, 'открытая задача', 'открытые задачи', 'открытых задач')}`
}

async function openChat(studentId: string) {
  if (chatLoadingId.value) return
  chatLoadingId.value = studentId
  actionError.value = ''
  try {
    await chat.startDirect(studentId)
    await router.push('/chat')
  } catch (e) {
    actionError.value = e instanceof Error ? e.message : 'Не удалось открыть чат со студентом'
  } finally {
    chatLoadingId.value = null
  }
}
</script>

<template>
  <div class="fade-in">
    <!-- Заголовок -->
    <div class="mb-7">
      <div class="mb-2 font-display text-[11px] uppercase tracking-[.24em] text-accent">
        Мои студенты
      </div>
      <h2 class="font-display text-3xl font-black">Студенты</h2>
      <p class="mt-2 max-w-[460px] text-sm text-muted">
        Все закреплённые за тобой студенты: прогресс по roadmap, открытые задачи и ближайшие встречи.
      </p>
    </div>

    <!-- Загрузка -->
    <div v-if="loading" class="grid grid-cols-1 gap-4 md:grid-cols-2">
      <div v-for="i in 4" :key="i" class="h-52 animate-pulse rounded-card border border-line bg-panel" />
    </div>

    <!-- Ошибка загрузки -->
    <div
      v-else-if="error"
      class="fade-in flex flex-wrap items-center gap-3 rounded-card border border-danger/50 bg-danger/10 px-5 py-4"
    >
      <AppIcon name="x" :size="18" class="flex-none text-danger" />
      <div class="min-w-0 text-sm text-danger">
        <b class="font-bold">Не удалось загрузить студентов.</b>
        <span class="text-danger/80"> {{ error }}</span>
      </div>
      <AppButton variant="danger" size="sm" class="ml-auto" @click="load">Повторить</AppButton>
    </div>

    <!-- Пусто -->
    <div v-else-if="students.length === 0" class="rounded-card border border-line bg-panel">
      <EmptyState
        icon="users"
        title="Студентов пока нет"
        sub="Администратор закрепит за тобой студентов — они появятся здесь"
      />
    </div>

    <template v-else>
      <!-- Ошибка действия -->
      <div
        v-if="actionError"
        class="fade-in mb-4 flex items-center gap-3 rounded-card border border-danger/50 bg-danger/10 px-5 py-3.5"
      >
        <AppIcon name="x" :size="16" class="flex-none text-danger" />
        <span class="min-w-0 text-sm text-danger">{{ actionError }}</span>
        <button class="ml-auto text-danger/70 transition hover:text-danger" aria-label="Скрыть" @click="actionError = ''">
          <AppIcon name="x" :size="14" />
        </button>
      </div>

      <!-- Сетка студентов -->
      <div class="grid grid-cols-1 gap-4 md:grid-cols-2">
        <div
          v-for="s in students"
          :key="s.student.id"
          class="fade-in flex flex-col rounded-card border border-line bg-panel p-5 transition hover:border-accent-dim"
        >
          <div class="flex items-center gap-3.5">
            <Avatar :name="fullName(s.student)" :color="s.student.avatarColor" :size="44" />
            <div class="min-w-0">
              <b class="block truncate font-display text-[15px] font-extrabold">{{ fullName(s.student) }}</b>
              <small class="block truncate text-xs text-muted">{{ s.student.email }}</small>
            </div>
          </div>

          <!-- Roadmap студента -->
          <div v-if="s.roadmap" class="mt-4">
            <div class="flex flex-wrap items-center gap-2">
              <b class="min-w-0 truncate text-[13px] font-bold">{{ s.roadmap.name }}</b>
              <span
                class="flex-none whitespace-nowrap rounded-full border border-line bg-panel2 px-3 py-1 text-[11px] font-bold text-muted"
              >
                {{ s.roadmap.country.flagEmoji }} {{ s.roadmap.country.name }}
              </span>
            </div>
            <div class="mt-3 h-1.5 overflow-hidden rounded-full bg-panel2">
              <i
                class="block h-full rounded-full bg-gradient-to-r from-accent-dim to-accent transition-all"
                :style="{ width: s.roadmap.progress.percent + '%' }"
              />
            </div>
            <div class="mt-1.5 flex items-center justify-between gap-2 text-[11.5px] text-muted">
              <span>
                <span class="font-display font-black text-accent">{{ s.roadmap.progress.percent }}%</span>
                прогресс
              </span>
              <span>{{ openTasksLabel(s.openTasks) }}</span>
            </div>
          </div>
          <div v-else class="mt-4">
            <span class="inline-flex rounded-full border border-line bg-panel2 px-3 py-1 text-[11px] font-bold text-muted">
              Roadmap не назначен
            </span>
          </div>

          <!-- Ближайшая встреча -->
          <div v-if="s.nextMeeting" class="mt-3 flex items-center gap-2 text-xs text-muted">
            <AppIcon name="cal" :size="14" class="flex-none text-accent" />
            <span class="truncate">
              Встреча: <span class="font-bold text-ink">{{ fmtDateTime(s.nextMeeting.startsAt) }}</span>
            </span>
          </div>

          <!-- Действия -->
          <div class="mt-auto flex flex-wrap gap-2.5 pt-4">
            <AppButton size="sm" @click="router.push('/students/' + s.student.id)">
              Открыть
              <AppIcon name="arrowRight" :size="14" :stroke-width="2.2" />
            </AppButton>
            <AppButton
              variant="ghost"
              size="sm"
              :disabled="chatLoadingId === s.student.id"
              @click="openChat(s.student.id)"
            >
              <AppIcon name="chat" :size="14" />
              Чат
            </AppButton>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>
