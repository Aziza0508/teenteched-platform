<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../../api'
import type {
  Attachment, Credential, Degree, Meeting, Roadmap, RoadmapDetail, Stage, Task, TaskStatus,
} from '../../api/types'
import AppButton from '../../components/ui/AppButton.vue'
import AppIcon from '../../components/ui/AppIcon.vue'
import Avatar from '../../components/ui/Avatar.vue'
import EmptyState from '../../components/ui/EmptyState.vue'
import RoadmapCard from '../../components/roadmap/RoadmapCard.vue'
import RoadmapTimeline from '../../components/roadmap/RoadmapTimeline.vue'
import StageDetail from '../../components/roadmap/StageDetail.vue'
import TaskModal from '../../components/roadmap/TaskModal.vue'
import TaskRow from '../../components/roadmap/TaskRow.vue'
import { fmtDateTime, fmtSize } from '../../utils/format'

const route = useRoute()
const router = useRouter()

const studentId = computed(() => String(route.params.id))

const loading = ref(true)
const error = ref('')
const actionError = ref('')

const roadmap = ref<Roadmap | null>(null)
const detail = ref<RoadmapDetail | null>(null)
const tasks = ref<Task[]>([])
const attachments = ref<Attachment[]>([])
const credentials = ref<Credential[]>([])
const meetings = ref<Meeting[]>([])
const selectedStageId = ref<string | null>(null)

const DEGREE_LABELS: Record<Degree, string> = {
  bachelors: 'Бакалавриат',
  masters: 'Магистратура',
}

const studentName = computed(() => roadmap.value?.applicantName || 'Студент')

const selectedStage = computed<Stage | null>(
  () => detail.value?.stages.find((s) => s.id === selectedStageId.value) ?? null,
)

interface TaskGroup {
  stageId: string
  stageName: string
  tasks: Task[]
  done: number
}

const taskGroups = computed<TaskGroup[]>(() => {
  const map = new Map<string, TaskGroup>()
  for (const t of tasks.value) {
    let g = map.get(t.stageId)
    if (!g) {
      g = { stageId: t.stageId, stageName: t.stageName, tasks: [], done: 0 }
      map.set(t.stageId, g)
    }
    g.tasks.push(t)
    if (t.status === 'done') g.done++
  }
  return [...map.values()]
})

const upcomingMeetings = computed<Meeting[]>(() => {
  const now = Date.now()
  return meetings.value
    .filter(
      (m) =>
        m.applicantId === studentId.value &&
        m.status === 'scheduled' &&
        new Date(m.endsAt || m.startsAt).getTime() >= now,
    )
    .sort((a, b) => new Date(a.startsAt).getTime() - new Date(b.startsAt).getTime())
    .slice(0, 3)
})

function plural(n: number, one: string, few: string, many: string): string {
  const mod10 = n % 10
  const mod100 = n % 100
  if (mod10 === 1 && mod100 !== 11) return one
  if (mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14)) return few
  return many
}

async function load() {
  loading.value = true
  error.value = ''
  actionError.value = ''
  roadmap.value = null
  detail.value = null
  tasks.value = []
  selectedStageId.value = null
  try {
    const [allRoadmaps, atts, creds, meets] = await Promise.all([
      api.roadmaps(),
      api.attachments(studentId.value),
      api.credentials(studentId.value),
      api.meetings(),
    ])
    attachments.value = atts
    credentials.value = creds
    meetings.value = meets
    roadmap.value =
      allRoadmaps.find((r) => r.applicantId === studentId.value && r.status === 'active') ??
      allRoadmaps.find((r) => r.applicantId === studentId.value) ??
      null
    if (roadmap.value) {
      const [d, ts] = await Promise.all([
        api.roadmap(roadmap.value.id),
        api.tasks({ roadmapId: roadmap.value.id }),
      ])
      detail.value = d
      roadmap.value = d.roadmap
      tasks.value = ts
      const current = d.stages.find((s) => s.status === 'in_progress') ?? d.stages[0]
      selectedStageId.value = current?.id ?? null
    }
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Не удалось загрузить данные студента'
  } finally {
    loading.value = false
  }
}

onMounted(load)
watch(studentId, () => {
  void load()
})

function onSelectStage(stage: Stage) {
  selectedStageId.value = stage.id
}

// --- Задачи: переключение статуса ---
const togglingId = ref<string | null>(null)

async function toggleTask(t: Task) {
  if (togglingId.value) return
  togglingId.value = t.id
  actionError.value = ''
  const next: TaskStatus = t.status === 'done' ? 'planned' : 'done'
  try {
    const updated = await api.updateTask(t.id, { status: next })
    applyTaskUpdate(updated)
    await refreshDetail()
  } catch (e) {
    actionError.value = e instanceof Error ? e.message : 'Не удалось обновить задачу'
  } finally {
    togglingId.value = null
  }
}

function applyTaskUpdate(updated: Task) {
  tasks.value = tasks.value.map((x) => (x.id === updated.id ? updated : x))
  if (!detail.value) return
  for (const st of detail.value.stages) {
    const i = st.tasks.findIndex((x) => x.id === updated.id)
    if (i !== -1) st.tasks.splice(i, 1, updated)
  }
}

// Тихо обновляем прогресс и статусы этапов после изменения задачи.
async function refreshDetail() {
  if (!roadmap.value) return
  try {
    const d = await api.roadmap(roadmap.value.id)
    detail.value = d
    roadmap.value = d.roadmap
    if (!d.stages.some((s) => s.id === selectedStageId.value)) {
      selectedStageId.value = d.stages[0]?.id ?? null
    }
  } catch {
    // фоновое обновление — ошибку не показываем
  }
}

// --- Модалка деталей задачи ---
const selectedTask = ref<Task | null>(null)
const taskModalOpen = ref(false)

function openTask(t: Task) {
  selectedTask.value = t
  taskModalOpen.value = true
}

// Тихо перезагружаем задачи и roadmap после изменений в модалке.
async function onTaskUpdated() {
  if (!roadmap.value) return
  try {
    tasks.value = await api.tasks({ roadmapId: roadmap.value.id })
  } catch {
    // фоновое обновление — ошибку не показываем
  }
  await refreshDetail()
}

// --- Учётные данные: показ пароля ---
const revealed = ref<Record<string, string>>({})
const revealingId = ref<string | null>(null)

async function toggleReveal(c: Credential) {
  if (revealed.value[c.id] !== undefined) {
    const next = { ...revealed.value }
    delete next[c.id]
    revealed.value = next
    return
  }
  if (revealingId.value) return
  revealingId.value = c.id
  actionError.value = ''
  try {
    const { password } = await api.revealCredential(c.id)
    revealed.value = { ...revealed.value, [c.id]: password }
  } catch (e) {
    actionError.value = e instanceof Error ? e.message : 'Не удалось получить пароль'
  } finally {
    revealingId.value = null
  }
}
</script>

<template>
  <div class="fade-in">
    <!-- Назад -->
    <button
      class="mb-5 inline-flex items-center gap-2 text-[12.5px] font-bold text-muted transition hover:text-accent"
      @click="router.back()"
    >
      <AppIcon name="arrowRight" :size="15" :stroke-width="2.2" class="rotate-180" />
      Студенты
    </button>

    <!-- Загрузка -->
    <div v-if="loading">
      <div class="mb-6 h-14 w-72 max-w-full animate-pulse rounded-card border border-line bg-panel" />
      <div class="mb-5 h-80 animate-pulse rounded-card border border-line bg-panel" />
      <div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
        <div class="h-56 animate-pulse rounded-card border border-line bg-panel" />
        <div class="h-56 animate-pulse rounded-card border border-line bg-panel" />
      </div>
    </div>

    <!-- Ошибка загрузки -->
    <div
      v-else-if="error"
      class="fade-in flex flex-wrap items-center gap-3 rounded-card border border-danger/50 bg-danger/10 px-5 py-4"
    >
      <AppIcon name="x" :size="18" class="flex-none text-danger" />
      <div class="min-w-0 text-sm text-danger">
        <b class="font-bold">Не удалось загрузить данные студента.</b>
        <span class="text-danger/80"> {{ error }}</span>
      </div>
      <AppButton variant="danger" size="sm" class="ml-auto" @click="load">Повторить</AppButton>
    </div>

    <template v-else>
      <!-- Шапка студента -->
      <div class="mb-7 flex flex-wrap items-center gap-4">
        <Avatar :name="studentName" :size="48" />
        <div class="min-w-0">
          <div class="mb-1 font-display text-[11px] uppercase tracking-[.24em] text-accent">
            Карточка студента
          </div>
          <h2 class="truncate font-display text-3xl font-black">{{ studentName }}</h2>
        </div>
        <div v-if="roadmap" class="flex flex-wrap items-center gap-2 md:ml-auto">
          <span class="rounded-full bg-accent px-3 py-1 text-[11px] font-bold text-black">
            {{ roadmap.year }}
          </span>
          <span class="rounded-full border border-line bg-panel2 px-3 py-1 text-[11px] font-bold text-muted">
            {{ roadmap.country.flagEmoji }} {{ roadmap.country.name }}
          </span>
          <span class="rounded-full border border-line bg-panel2 px-3 py-1 text-[11px] font-bold text-muted">
            {{ DEGREE_LABELS[roadmap.degree] }}
          </span>
        </div>
      </div>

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

      <!-- 1. Roadmap -->
      <RoadmapCard v-if="detail" :roadmap="detail.roadmap" :stages-count="detail.stages.length" class="mb-6">
        <RoadmapTimeline
          :stages="detail.stages"
          :selected-id="selectedStageId"
          @select="onSelectStage"
        />
        <StageDetail :stage="selectedStage" @task-click="openTask" />
      </RoadmapCard>
      <div v-else class="mb-6 rounded-card border border-line bg-panel">
        <EmptyState
          icon="map"
          title="Roadmap не назначен"
          sub="Администратор назначит студенту шаблон roadmap — он появится здесь"
        />
      </div>

      <!-- 2. Задачи -->
      <div class="mb-6">
        <div class="mb-4 flex items-center gap-2.5">
          <AppIcon name="task" :size="18" class="text-accent" />
          <h3 class="font-display text-lg font-extrabold">Задачи</h3>
          <span
            v-if="tasks.length > 0"
            class="rounded-full border border-line bg-panel px-2.5 py-0.5 text-[11px] text-muted2"
          >
            {{ tasks.length }} {{ plural(tasks.length, 'задача', 'задачи', 'задач') }}
          </span>
        </div>

        <div v-if="!detail || tasks.length === 0" class="rounded-card border border-line bg-panel">
          <EmptyState
            icon="task"
            title="Задач пока нет"
            sub="Назначь задачи по этапам roadmap — они появятся здесь"
          />
        </div>
        <div v-else>
          <div v-for="g in taskGroups" :key="g.stageId" class="mb-5 last:mb-0">
            <div class="mb-3 flex items-center gap-3">
              <span class="h-5 w-1 flex-none rounded bg-accent" />
              <b class="min-w-0 truncate font-display text-base font-extrabold">{{ g.stageName }}</b>
              <span class="flex-none rounded-full border border-line bg-panel px-2.5 py-0.5 text-[11px] text-muted2">
                {{ g.done }} из {{ g.tasks.length }}
              </span>
            </div>
            <div class="flex flex-col gap-2">
              <TaskRow
                v-for="t in g.tasks"
                :key="t.id"
                :task="t"
                @toggle="toggleTask(t)"
                @open="openTask(t)"
              />
            </div>
          </div>
        </div>
      </div>

      <!-- 3. Вложения и учётные данные -->
      <div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
        <!-- Вложения -->
        <div class="rounded-card border border-line bg-panel p-[22px]">
          <h3 class="flex items-center gap-2 font-display text-base font-extrabold">
            <AppIcon name="file" :size="17" class="text-accent" />
            Вложения
          </h3>
          <div class="mb-4 mt-1 text-xs text-muted">Файлы и ссылки студента</div>

          <EmptyState
            v-if="attachments.length === 0"
            icon="file"
            title="Вложений пока нет"
            sub="Студент загрузит документы — они появятся здесь"
          />
          <template v-else>
            <div
              v-for="a in attachments.slice(0, 5)"
              :key="a.id"
              class="mb-2 flex items-center gap-3 rounded-xl border border-line p-3 transition last:mb-0 hover:border-accent-dim"
            >
              <span class="grid h-[34px] w-[34px] flex-none place-items-center rounded-[9px] bg-panel2">
                <AppIcon :name="a.kind === 'link' ? 'link' : 'file'" :size="16" class="text-accent" />
              </span>
              <b class="min-w-0 flex-1 truncate text-[12.5px] font-bold">{{ a.title }}</b>
              <small class="flex-none text-[11px] text-muted2">
                {{ a.kind === 'link' ? 'ссылка' : fmtSize(a.sizeBytes) }}
              </small>
            </div>
          </template>

          <button
            class="mt-4 inline-flex items-center gap-1.5 text-xs font-bold text-accent transition hover:underline"
            @click="router.push('/attachments?ownerId=' + studentId)"
          >
            Все вложения
            <AppIcon name="arrowRight" :size="13" :stroke-width="2.2" />
          </button>
        </div>

        <!-- Учётные данные вузов -->
        <div class="rounded-card border border-line bg-panel p-[22px]">
          <h3 class="flex items-center gap-2 font-display text-base font-extrabold">
            <AppIcon name="lock" :size="17" class="text-accent" />
            Учётные данные вузов
          </h3>
          <div class="mb-4 mt-1 flex items-center gap-1.5 text-[11px] text-accent-dim">
            <AppIcon name="lock" :size="12" />
            Доступ ментора — по согласию студента
          </div>

          <EmptyState
            v-if="credentials.length === 0"
            icon="lock"
            title="Учётных данных нет"
            sub="Студент сохранит доступы к порталам вузов — они появятся здесь"
          />
          <div v-else>
            <div
              v-for="c in credentials"
              :key="c.id"
              class="mb-2.5 rounded-xl border border-line bg-panel2 p-3.5 last:mb-0"
            >
              <div class="mb-2 flex items-center gap-2.5">
                <b class="min-w-0 truncate text-[13px] font-bold">{{ c.portalName }}</b>
                <small v-if="c.universityName" class="min-w-0 truncate text-[11px] text-muted2">
                  {{ c.universityName }}
                </small>
                <button
                  class="ml-auto grid h-7 w-7 flex-none place-items-center rounded-lg border border-line text-muted transition hover:border-accent-dim hover:text-accent disabled:opacity-50"
                  :disabled="revealingId === c.id"
                  :aria-label="revealed[c.id] !== undefined ? 'Скрыть пароль' : 'Показать пароль'"
                  @click="toggleReveal(c)"
                >
                  <AppIcon :name="revealed[c.id] !== undefined ? 'eyeOff' : 'eye'" :size="15" />
                </button>
              </div>
              <div class="flex items-center justify-between gap-3 py-0.5 text-xs">
                <span class="text-muted">Логин</span>
                <span class="min-w-0 truncate font-mono text-ink">{{ c.login }}</span>
              </div>
              <div class="flex items-center justify-between gap-3 py-0.5 text-xs">
                <span class="text-muted">Пароль</span>
                <span class="min-w-0 truncate font-mono text-ink">{{ revealed[c.id] ?? '••••••••••' }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 4. Встречи -->
      <div class="mt-4 rounded-card border border-line bg-panel p-[22px]">
        <h3 class="flex items-center gap-2 font-display text-base font-extrabold">
          <AppIcon name="cal" :size="17" class="text-accent" />
          Встречи
        </h3>
        <div class="mb-4 mt-1 text-xs text-muted">Ближайшие сессии со студентом</div>

        <EmptyState
          v-if="upcomingMeetings.length === 0"
          icon="cal"
          title="Встреч не запланировано"
          sub="Назначь созвон на странице «Встречи» — он появится здесь"
        />
        <div v-else>
          <div
            v-for="m in upcomingMeetings"
            :key="m.id"
            class="mb-2.5 flex items-center gap-3.5 rounded-xl border border-line p-3.5 transition last:mb-0 hover:border-accent-dim"
          >
            <span class="grid h-[34px] w-[34px] flex-none place-items-center rounded-[9px] bg-panel2">
              <AppIcon name="video" :size="17" class="text-accent" />
            </span>
            <span class="min-w-0 flex-1">
              <b class="block truncate text-[13px] font-bold">{{ m.title }}</b>
              <small class="block truncate text-[11.5px] text-muted">{{ fmtDateTime(m.startsAt) }}</small>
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
    </template>

    <!-- Модалка задачи -->
    <TaskModal v-model:open="taskModalOpen" :task="selectedTask" :can-edit="true" @updated="onTaskUpdated" />
  </div>
</template>
