<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { api } from '../api'
import type { Roadmap, Stage, Task, TaskAudience, TaskPriority, TaskStatus } from '../api/types'
import { useAuthStore } from '../stores/auth'
import AppButton from '../components/ui/AppButton.vue'
import AppIcon from '../components/ui/AppIcon.vue'
import AppInput from '../components/ui/AppInput.vue'
import AppModal from '../components/ui/AppModal.vue'
import AppSelect from '../components/ui/AppSelect.vue'
import EmptyState from '../components/ui/EmptyState.vue'
import SegmentedTabs from '../components/ui/SegmentedTabs.vue'
import TaskModal from '../components/roadmap/TaskModal.vue'
import TaskRow from '../components/roadmap/TaskRow.vue'

const auth = useAuthStore()

// Ментор и staff могут создавать/редактировать задачи.
const canEdit = computed(() => auth.isStaff || auth.role === 'mentor')
const isApplicant = computed(() => auth.role === 'applicant')

const TABS = [
  { key: 'applicant', label: 'Задачи студентов' },
  { key: 'coordinator', label: 'Задачи МЗК' },
]
const PRIORITY_OPTIONS = [
  { value: 'required', label: 'Обязательно' },
  { value: 'recommended', label: 'Рекомендуется' },
  { value: 'optional', label: 'По желанию' },
]
const AUDIENCE_OPTIONS = [
  { value: 'applicant', label: 'Студент' },
  { value: 'coordinator', label: 'МЗК' },
]

const tab = ref<string>('applicant')
const tasks = ref<Task[]>([])
const loading = ref(true)
const error = ref('')
const query = ref('')

function errMessage(e: unknown, fallback: string): string {
  return e instanceof Error && e.message ? e.message : fallback
}

async function load(silent = false) {
  if (!silent) loading.value = true
  error.value = ''
  try {
    tasks.value = await api.tasks({ audience: tab.value as TaskAudience })
  } catch (e) {
    error.value = errMessage(e, 'Не удалось загрузить задачи')
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  void load()
  // Ментору/staff список плоский по всем студентам — имена студентов нужны для заголовков групп.
  if (canEdit.value) void loadRoadmaps()
})
watch(tab, () => load())

// --- локальный фильтр по названию + группировка по stageId (в порядке прихода) ---
const filtered = computed(() => {
  const q = query.value.trim().toLowerCase()
  if (!q) return tasks.value
  return tasks.value.filter((t) => t.title.toLowerCase().includes(q))
})

// Карта roadmapId → имя студента (для заголовков групп у ментора/staff).
const applicantByRoadmap = computed(() => {
  const map = new Map<string, string>()
  for (const r of roadmaps.value) map.set(r.id, r.applicantName)
  return map
})

const groups = computed<Array<{ id: string; name: string; items: Task[] }>>(() => {
  const map = new Map<string, { id: string; name: string; items: Task[] }>()
  for (const t of filtered.value) {
    const g = map.get(t.stageId)
    if (g) {
      g.items.push(t)
      continue
    }
    // Одноимённые этапы разных студентов — разные группы; ментору показываем, чей этап.
    let name = t.stageName || 'Без этапа'
    if (!isApplicant.value) {
      const applicant = applicantByRoadmap.value.get(t.roadmapId)
      if (applicant) name = `${name} — ${applicant}`
    }
    map.set(t.stageId, { id: t.stageId, name, items: [t] })
  }
  return Array.from(map.values())
})

function taskPlural(n: number): string {
  const mod10 = n % 10
  const mod100 = n % 100
  if (mod10 === 1 && mod100 !== 11) return `${n} задача`
  if (mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14)) return `${n} задачи`
  return `${n} задач`
}

// --- чекбокс в строке: done ↔ planned ---
async function onToggle(t: Task) {
  const next: TaskStatus = t.status === 'done' ? 'planned' : 'done'
  const prev = t.status
  t.status = next // оптимистично
  error.value = ''
  try {
    const updated = await api.updateTask(t.id, { status: next })
    const i = tasks.value.findIndex((x) => x.id === t.id)
    if (i >= 0) tasks.value[i] = updated
  } catch (e) {
    t.status = prev
    error.value = errMessage(e, 'Не удалось обновить статус задачи')
  }
}

// --- модалка задачи ---
const selected = ref<Task | null>(null)
const taskModalOpen = ref(false)

function openTask(t: Task) {
  selected.value = t
  taskModalOpen.value = true
}

function onUpdated() {
  void load(true)
}

// --- создание задачи (mentor/staff) ---
const createOpen = ref(false)
const creating = ref(false)
const createError = ref('')
const roadmaps = ref<Roadmap[]>([])
const roadmapsLoading = ref(false)
const stages = ref<Stage[]>([])
const stagesLoading = ref(false)

const createForm = reactive({
  roadmapId: '',
  stageId: '',
  title: '',
  description: '',
  dueDate: '',
  priority: 'required',
  audience: 'applicant',
})

// Загружается один раз: нужна и модалке создания, и заголовкам групп у ментора/staff.
async function loadRoadmaps() {
  if (roadmaps.value.length > 0 || roadmapsLoading.value) return
  roadmapsLoading.value = true
  try {
    roadmaps.value = await api.roadmaps()
  } catch (e) {
    createError.value = errMessage(e, 'Не удалось загрузить список roadmap')
  } finally {
    roadmapsLoading.value = false
  }
}

async function openCreate() {
  createError.value = ''
  createOpen.value = true
  await loadRoadmaps()
}

watch(
  () => createForm.roadmapId,
  async (id) => {
    createForm.stageId = ''
    stages.value = []
    if (!id) return
    stagesLoading.value = true
    createError.value = ''
    try {
      const detail = await api.roadmap(id)
      stages.value = detail.stages
    } catch (e) {
      createError.value = errMessage(e, 'Не удалось загрузить этапы roadmap')
    } finally {
      stagesLoading.value = false
    }
  },
)

const roadmapOptions = computed(() =>
  roadmaps.value.map((r) => ({ value: r.id, label: `${r.applicantName} — ${r.name}` })),
)
const stageOptions = computed(() => stages.value.map((s) => ({ value: s.id, label: s.name })))
const canSubmitCreate = computed(() => !!createForm.stageId && !!createForm.title.trim() && !creating.value)

function resetCreateForm() {
  createForm.roadmapId = ''
  createForm.stageId = ''
  createForm.title = ''
  createForm.description = ''
  createForm.dueDate = ''
  createForm.priority = 'required'
  createForm.audience = 'applicant'
  stages.value = []
}

async function submitCreate() {
  if (!canSubmitCreate.value) return
  creating.value = true
  createError.value = ''
  try {
    await api.createTask({
      stageId: createForm.stageId,
      title: createForm.title.trim(),
      description: createForm.description.trim() || undefined,
      priority: createForm.priority as TaskPriority,
      audience: createForm.audience as TaskAudience,
      dueDate: createForm.dueDate || null,
    })
    createOpen.value = false
    resetCreateForm()
    await load(true)
  } catch (e) {
    createError.value = errMessage(e, 'Не удалось создать задачу')
  } finally {
    creating.value = false
  }
}
</script>

<template>
  <div class="fade-in">
    <!-- Шапка -->
    <div class="mb-6 flex flex-wrap items-end justify-between gap-5">
      <div>
        <div class="mb-2 font-display text-[11px] uppercase tracking-[.24em] text-accent">Scrum-доска пути</div>
        <h2 class="font-display text-3xl font-black">Задачи</h2>
      </div>
      <AppButton v-if="canEdit" @click="openCreate">
        <AppIcon name="plus" :size="16" :stroke-width="2.2" />
        Новая задача
      </AppButton>
    </div>

    <!-- Табы + поиск -->
    <div class="mb-6 flex flex-wrap items-center gap-3">
      <SegmentedTabs v-if="!isApplicant" v-model="tab" :tabs="TABS" />
      <div class="relative min-w-[200px] flex-1 sm:ml-auto sm:max-w-xs sm:flex-none">
        <AppIcon
          name="search"
          :size="15"
          class="pointer-events-none absolute left-3.5 top-1/2 -translate-y-1/2 text-muted2"
        />
        <input
          v-model="query"
          type="search"
          placeholder="Поиск по названию…"
          class="w-full rounded-xl border border-line bg-panel py-2.5 pl-10 pr-4 text-[13px] text-ink placeholder-muted2 transition focus:border-accent-dim focus:outline-none"
        />
      </div>
    </div>

    <!-- Загрузка -->
    <div v-if="loading">
      <div v-for="g in 2" :key="g" class="mb-5">
        <div class="mb-3 h-6 w-48 animate-pulse rounded-lg bg-panel" />
        <div v-for="i in 3" :key="i" class="mb-[9px] h-[68px] animate-pulse rounded-[13px] border border-line bg-panel" />
      </div>
    </div>

    <template v-else>
      <!-- Ошибка -->
      <div
        v-if="error"
        class="fade-in mb-5 flex flex-wrap items-center gap-3 rounded-card border border-danger/50 bg-danger/10 px-5 py-4"
      >
        <AppIcon name="x" :size="18" class="flex-none text-danger" />
        <div class="min-w-0 text-sm text-danger">
          <b class="font-bold">Что-то пошло не так.</b>
          <span class="text-danger/80"> {{ error }}</span>
        </div>
        <AppButton variant="danger" size="sm" class="ml-auto" @click="load()">Повторить</AppButton>
      </div>

      <!-- Пусто -->
      <div v-if="groups.length === 0 && !error" class="rounded-card border border-line bg-panel">
        <EmptyState
          v-if="query"
          icon="search"
          title="Ничего не найдено"
          :sub="`По запросу «${query.trim()}» задач нет — попробуй изменить поиск`"
        />
        <EmptyState
          v-else
          icon="task"
          title="Задач пока нет"
          :sub="canEdit ? 'Создай первую задачу для студента — она появится здесь' : 'Новые задачи от ментора появятся здесь'"
        />
      </div>

      <!-- Группы по этапам -->
      <section v-for="g in groups" :key="g.id" class="fade-in mb-5 last:mb-0">
        <div class="mb-3 flex items-center gap-3">
          <span class="h-5 w-1 flex-none rounded-[4px] bg-accent" />
          <b class="font-display text-base font-extrabold">{{ g.name }}</b>
          <span class="rounded-full border border-line bg-panel px-[9px] py-0.5 text-[11px] text-muted2">
            {{ taskPlural(g.items.length) }}
          </span>
        </div>
        <TaskRow v-for="t in g.items" :key="t.id" :task="t" @toggle="onToggle(t)" @open="openTask(t)" />
      </section>
    </template>

    <!-- Модалка задачи -->
    <TaskModal v-model:open="taskModalOpen" :task="selected" :can-edit="canEdit" @updated="onUpdated" />

    <!-- Модалка создания -->
    <AppModal v-model:open="createOpen" title="Новая задача">
      <div class="flex flex-col gap-4">
        <div
          v-if="createError"
          class="fade-in flex items-center gap-2.5 rounded-xl border border-danger/50 bg-danger/10 px-4 py-3 text-xs font-semibold text-danger"
        >
          <AppIcon name="x" :size="14" class="flex-none" />
          {{ createError }}
        </div>

        <AppSelect
          v-model="createForm.roadmapId"
          label="Roadmap"
          :options="roadmapOptions"
          :placeholder="roadmapsLoading ? 'Загрузка roadmap…' : 'Выбери roadmap студента'"
        />
        <AppSelect
          v-if="createForm.roadmapId"
          v-model="createForm.stageId"
          label="Этап"
          :options="stageOptions"
          :placeholder="stagesLoading ? 'Загрузка этапов…' : 'Выбери этап'"
        />

        <AppInput v-model="createForm.title" label="Название" placeholder="Например: Мотивационное эссе" required />

        <label class="block">
          <span class="mb-1.5 block text-[11px] font-bold uppercase tracking-widest text-muted">Описание</span>
          <textarea
            v-model="createForm.description"
            rows="3"
            placeholder="Что нужно сделать и на что обратить внимание"
            class="w-full resize-y rounded-xl border border-line bg-panel2 px-4 py-3 text-[13.5px] text-ink placeholder-muted2 transition focus:border-accent-dim focus:outline-none"
          />
        </label>

        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <AppInput v-model="createForm.dueDate" type="date" label="Дедлайн" />
          <AppSelect v-model="createForm.priority" label="Приоритет" :options="PRIORITY_OPTIONS" />
        </div>

        <AppSelect v-model="createForm.audience" label="Аудитория" :options="AUDIENCE_OPTIONS" />
      </div>

      <template #footer>
        <AppButton variant="subtle" size="sm" :disabled="creating" @click="createOpen = false">Отмена</AppButton>
        <AppButton size="sm" :disabled="!canSubmitCreate" @click="submitCreate">
          {{ creating ? 'Создание…' : 'Создать задачу' }}
        </AppButton>
      </template>
    </AppModal>
  </div>
</template>
