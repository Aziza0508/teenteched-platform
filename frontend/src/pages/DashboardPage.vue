<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '../api'
import type { DashboardData, Meeting, Task } from '../api/types'
import { useAuthStore } from '../stores/auth'
import AppButton from '../components/ui/AppButton.vue'
import AppIcon from '../components/ui/AppIcon.vue'
import EmptyState from '../components/ui/EmptyState.vue'
import PriorityPill from '../components/ui/PriorityPill.vue'
import StatCard from '../components/ui/StatCard.vue'
import { daysUntil, fmtDate, fmtDateTime } from '../utils/format'

const auth = useAuthStore()
const router = useRouter()

type HeroRole = 'applicant' | 'mentor' | 'admin'

const HERO: Record<HeroRole, { eyebrow: string; sub: string; cta: string; to: string }> = {
  applicant: {
    eyebrow: 'Панель студента',
    sub: 'Отслеживай подачи, дедлайны и задачи от ментора — всё в одном месте.',
    cta: 'Мой Roadmap',
    to: '/roadmap',
  },
  mentor: {
    eyebrow: 'Панель ментора',
    sub: 'Веди своих студентов, проверяй задачи и назначай встречи — всё по каждому ученику.',
    cta: 'Мои студенты',
    to: '/students',
  },
  admin: {
    eyebrow: 'Панель администратора',
    sub: 'Управляй пользователями, роадмапами и назначением менторов на абитуриентов.',
    cta: 'Пользователи',
    to: '/admin/users',
  },
}

const heroRole = computed<HeroRole>(() => {
  if (auth.isStaff) return 'admin'
  if (auth.role === 'mentor') return 'mentor'
  return 'applicant'
})
const hero = computed(() => HERO[heroRole.value])

const meetingsSub = computed(() =>
  heroRole.value === 'applicant'
    ? 'Запланированные сессии с ментором'
    : 'Запланированные сессии со студентами',
)

const data = ref<DashboardData | null>(null)
const loading = ref(true)
const error = ref('')

async function load() {
  loading.value = true
  error.value = ''
  try {
    data.value = await api.dashboard()
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Не удалось загрузить данные дашборда'
  } finally {
    loading.value = false
  }
}

onMounted(load)

function taskMeta(t: Task): string {
  if (t.status === 'done') return `Этап: ${t.stageName} · выполнено`
  if (!t.dueDate) return `Этап: ${t.stageName} · без дедлайна`
  return `Этап: ${t.stageName} · дедлайн ${fmtDate(t.dueDate)}`
}

function isOverdue(t: Task): boolean {
  if (t.status === 'done' || !t.dueDate) return false
  const d = daysUntil(t.dueDate)
  return d !== null && d < 0
}

function meetingWith(m: Meeting): string {
  return heroRole.value === 'applicant' ? m.mentorName : m.applicantName
}
</script>

<template>
  <div class="fade-in">
    <!-- HERO -->
    <div class="mb-7 flex flex-wrap items-end justify-between gap-5">
      <div>
        <div class="mb-2 font-display text-[11px] uppercase tracking-[.24em] text-accent">
          {{ hero.eyebrow }}
        </div>
        <h2 class="font-display text-4xl font-black leading-[1.05] tracking-tight">
          Привет, <span class="text-accent">{{ auth.user?.firstName }}</span>
        </h2>
        <p class="mt-2 max-w-[440px] text-sm text-muted">{{ hero.sub }}</p>
      </div>
      <AppButton @click="router.push(hero.to)">
        {{ hero.cta }}
        <AppIcon name="arrowRight" :size="16" :stroke-width="2" />
      </AppButton>
    </div>

    <!-- Загрузка -->
    <div v-if="loading">
      <div class="mb-6 grid grid-cols-1 gap-3.5 md:grid-cols-2 lg:grid-cols-4">
        <div v-for="i in 4" :key="i" class="h-[122px] animate-pulse rounded-card border border-line bg-panel" />
      </div>
      <div class="grid grid-cols-1 gap-4 lg:grid-cols-[1.4fr_1fr]">
        <div class="h-64 animate-pulse rounded-card border border-line bg-panel" />
        <div class="h-64 animate-pulse rounded-card border border-line bg-panel" />
      </div>
    </div>

    <!-- Ошибка -->
    <div
      v-else-if="error"
      class="fade-in flex flex-wrap items-center gap-3 rounded-card border border-danger/50 bg-danger/10 px-5 py-4"
    >
      <AppIcon name="x" :size="18" class="flex-none text-danger" />
      <div class="min-w-0 text-sm text-danger">
        <b class="font-bold">Не удалось загрузить дашборд.</b>
        <span class="text-danger/80"> {{ error }}</span>
      </div>
      <AppButton variant="danger" size="sm" class="ml-auto" @click="load">Повторить</AppButton>
    </div>

    <template v-else-if="data">
      <!-- Статистика -->
      <div class="mb-6 grid grid-cols-1 gap-3.5 md:grid-cols-2 lg:grid-cols-4">
        <StatCard
          v-for="s in data.stats"
          :key="s.key"
          :icon="s.icon"
          :label="s.label"
          :value="s.value"
          :sub="s.sub"
          :warn="s.warn"
        />
      </div>

      <div class="grid grid-cols-1 gap-4 lg:grid-cols-[1.4fr_1fr]">
        <!-- Ближайшие задачи -->
        <div class="rounded-card border border-line bg-panel p-[22px]">
          <h3 class="flex items-center gap-2 font-display text-base font-extrabold">
            <AppIcon name="task" :size="17" class="text-accent" />
            Ближайшие задачи
          </h3>
          <div class="mb-4 mt-1 text-xs text-muted">Задачи с приоритетом и дедлайном</div>

          <EmptyState
            v-if="data.upcomingTasks.length === 0"
            icon="task"
            title="Задач пока нет"
            sub="Новые задачи от ментора появятся здесь"
          />
          <div v-else>
            <button
              v-for="t in data.upcomingTasks"
              :key="t.id"
              class="mb-2.5 flex w-full items-center gap-3.5 rounded-xl border border-line p-3.5 text-left transition last:mb-0 hover:border-accent-dim hover:bg-panel2"
              @click="router.push('/tasks')"
            >
              <span
                class="grid h-[22px] w-[22px] flex-none place-items-center rounded-md border-2"
                :class="t.status === 'done' ? 'border-accent bg-accent' : 'border-muted2'"
              >
                <AppIcon v-if="t.status === 'done'" name="check" :size="13" :stroke-width="3" class="text-black" />
              </span>
              <span class="min-w-0 flex-1">
                <b class="block truncate text-[13.5px] font-bold">{{ t.title }}</b>
                <small class="block text-[11.5px]" :class="isOverdue(t) ? 'text-danger' : 'text-muted'">
                  {{ taskMeta(t) }}
                </small>
              </span>
              <PriorityPill :priority="t.priority" />
            </button>
          </div>
        </div>

        <!-- Ближайшие встречи -->
        <div class="rounded-card border border-line bg-panel p-[22px]">
          <h3 class="flex items-center gap-2 font-display text-base font-extrabold">
            <AppIcon name="cal" :size="17" class="text-accent" />
            Ближайшие встречи
          </h3>
          <div class="mb-4 mt-1 text-xs text-muted">{{ meetingsSub }}</div>

          <EmptyState
            v-if="data.upcomingMeetings.length === 0"
            icon="cal"
            title="Пока встреч не запланировано"
            sub="Ментор назначит созвон и он появится здесь"
          />
          <div v-else>
            <div
              v-for="m in data.upcomingMeetings"
              :key="m.id"
              class="mb-2.5 flex items-center gap-3.5 rounded-xl border border-line p-3.5 transition last:mb-0 hover:border-accent-dim"
            >
              <span class="grid h-[34px] w-[34px] flex-none place-items-center rounded-[9px] bg-panel2">
                <AppIcon name="video" :size="17" class="text-accent" />
              </span>
              <span class="min-w-0 flex-1">
                <b class="block truncate text-[13px] font-bold">{{ m.title }}</b>
                <small class="block truncate text-[11.5px] text-muted">
                  {{ fmtDateTime(m.startsAt) }} · {{ meetingWith(m) }}
                </small>
              </span>
              <a
                v-if="m.meetingLink"
                :href="m.meetingLink"
                target="_blank"
                rel="noopener noreferrer"
                class="flex-none whitespace-nowrap rounded-[9px] bg-accent px-3.5 py-1.5 text-[11.5px] font-bold text-black transition hover:-translate-y-px"
              >
                Подключиться
              </a>
            </div>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>
