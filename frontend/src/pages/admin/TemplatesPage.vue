<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { api } from '../../api'
import type {
  Country, Degree, RoadmapTemplate, TaskAudience, TaskPriority,
  TemplateDetail, TemplateStage, User,
} from '../../api/types'
import AppButton from '../../components/ui/AppButton.vue'
import AppIcon from '../../components/ui/AppIcon.vue'
import AppInput from '../../components/ui/AppInput.vue'
import AppModal from '../../components/ui/AppModal.vue'
import AppSelect from '../../components/ui/AppSelect.vue'
import EmptyState from '../../components/ui/EmptyState.vue'

// --- справочники подписей ---
const DEGREE_OPTIONS = [
  { value: 'bachelors', label: 'Бакалавриат' },
  { value: 'masters', label: 'Магистратура' },
]
const PRIORITY_OPTIONS = [
  { value: 'required', label: 'Обязательно' },
  { value: 'recommended', label: 'Рекомендуется' },
  { value: 'optional', label: 'Опционально' },
]
const AUDIENCE_OPTIONS = [
  { value: 'applicant', label: 'Студент' },
  { value: 'coordinator', label: 'МЗК' },
]

function degreeLabel(d: Degree): string {
  return d === 'bachelors' ? 'Бакалавриат' : 'Магистратура'
}

// «1 этап», «2 этапа», «5 этапов»
function plural(n: number, forms: [string, string, string]): string {
  const m10 = n % 10
  const m100 = n % 100
  if (m10 === 1 && m100 !== 11) return forms[0]
  if (m10 >= 2 && m10 <= 4 && (m100 < 12 || m100 > 14)) return forms[1]
  return forms[2]
}

function fullName(u: User): string {
  return `${u.firstName} ${u.lastName}`.trim()
}

function errMsg(e: unknown, fallback: string): string {
  return e instanceof Error && e.message ? e.message : fallback
}

// --- повторяющиеся стили ---
const ICON_BTN_DANGER =
  'grid h-8 w-8 flex-none place-items-center rounded-lg border border-line bg-panel text-muted transition hover:border-danger/50 hover:text-danger'
const ADD_BTN =
  'flex w-full items-center justify-center gap-2 rounded-[11px] border border-dashed border-line p-3 text-[12.5px] font-bold text-muted transition hover:border-accent hover:text-accent'
const FIELD =
  'w-full rounded-lg border border-line bg-panel2 px-3 py-2.5 text-[13px] text-ink placeholder-muted2 transition focus:border-accent-dim focus:outline-none'
const FIELD_SELECT = FIELD + ' appearance-none'
const DANGER_PLATE =
  'rounded-lg border border-danger/50 bg-danger/10 px-3.5 py-2.5 text-xs text-danger'
const CHIP =
  'rounded-full border border-line bg-panel2 px-3 py-1 text-[11px] font-bold text-muted'
const CHIP_Y = 'rounded-full border border-accent bg-accent px-3 py-1 text-[11px] font-bold text-black'
const TASK_GRID_COLS =
  'grid-cols-2 items-center gap-2 md:grid-cols-[minmax(0,1fr)_140px_112px_112px_32px]'

// --- список шаблонов ---
const templates = ref<RoadmapTemplate[]>([])
const loading = ref(true)
const error = ref('')
const opError = ref('')

async function load() {
  loading.value = true
  error.value = ''
  try {
    templates.value = await api.templates()
  } catch (e) {
    error.value = errMsg(e, 'Не удалось загрузить шаблоны')
  } finally {
    loading.value = false
  }
}

onMounted(load)

// --- создание шаблона ---
const countries = ref<Country[]>([])
const countriesLoaded = ref(false)

async function ensureCountries() {
  if (countriesLoaded.value) return
  try {
    countries.value = await api.countries()
    countriesLoaded.value = true
  } catch (e) {
    createError.value = errMsg(e, 'Не удалось загрузить справочник стран')
  }
}

const countryOptions = computed(() =>
  countries.value.map((c) => ({ value: c.id, label: `${c.flagEmoji} ${c.name}` })),
)

const createOpen = ref(false)
const createForm = reactive({ name: '', countryId: '', degree: 'bachelors', year: '', description: '' })
const createBusy = ref(false)
const createError = ref('')

const createValid = computed(() => {
  const year = Number(createForm.year)
  return (
    createForm.name.trim() !== '' &&
    createForm.countryId !== '' &&
    Number.isInteger(year) &&
    year >= 2000 &&
    year <= 2100
  )
})

function openCreate() {
  createForm.name = ''
  createForm.countryId = ''
  createForm.degree = 'bachelors'
  createForm.year = String(new Date().getFullYear() + 1)
  createForm.description = ''
  createError.value = ''
  createOpen.value = true
  void ensureCountries()
}

async function submitCreate() {
  if (!createValid.value) return
  createBusy.value = true
  createError.value = ''
  try {
    const created = await api.createTemplate({
      name: createForm.name.trim(),
      countryId: createForm.countryId,
      degree: createForm.degree as Degree,
      year: Number(createForm.year),
      description: createForm.description.trim() || undefined,
    })
    templates.value.unshift(created)
    createOpen.value = false
  } catch (e) {
    createError.value = errMsg(e, 'Не удалось создать шаблон')
  } finally {
    createBusy.value = false
  }
}

// --- назначение шаблона студенту ---
const applicants = ref<User[]>([])
const mentors = ref<User[]>([])
const usersLoaded = ref(false)
const usersLoading = ref(false)

async function ensureUsers() {
  if (usersLoaded.value || usersLoading.value) return
  usersLoading.value = true
  try {
    const [apps, ments] = await Promise.all([
      api.users({ role: 'applicant' }),
      api.users({ role: 'mentor' }),
    ])
    applicants.value = apps
    mentors.value = ments
    usersLoaded.value = true
  } catch (e) {
    assignError.value = errMsg(e, 'Не удалось загрузить список пользователей')
  } finally {
    usersLoading.value = false
  }
}

const applicantOptions = computed(() =>
  applicants.value.map((u) => ({ value: u.id, label: fullName(u) })),
)
const mentorOptions = computed(() => [
  { value: '', label: 'Ментор студента по умолчанию' },
  ...mentors.value.map((u) => ({ value: u.id, label: fullName(u) })),
])

const assignOpen = ref(false)
const assignTarget = ref<RoadmapTemplate | null>(null)
const assignForm = reactive({ applicantId: '', mentorId: '' })
const assignBusy = ref(false)
const assignError = ref('')
const assignSuccess = ref('')

function openAssign(t: RoadmapTemplate) {
  assignTarget.value = t
  assignForm.applicantId = ''
  assignForm.mentorId = ''
  assignError.value = ''
  assignOpen.value = true
  void ensureUsers()
}

async function submitAssign() {
  const target = assignTarget.value
  if (!target || !assignForm.applicantId) return
  assignBusy.value = true
  assignError.value = ''
  try {
    await api.assignTemplate(target.id, {
      applicantId: assignForm.applicantId,
      mentorId: assignForm.mentorId || undefined,
    })
    const student = applicants.value.find((u) => u.id === assignForm.applicantId)
    assignSuccess.value = student
      ? `Студент ${fullName(student)} получил путь по шаблону «${target.name}».`
      : `Путь по шаблону «${target.name}» назначен студенту.`
    assignOpen.value = false
  } catch (e) {
    assignError.value = errMsg(e, 'Не удалось назначить roadmap')
  } finally {
    assignBusy.value = false
  }
}

// --- детальный вид: редактор структуры ---
interface EditTask {
  key: number
  title: string
  description: string
  priority: string
  audience: string
  dueOffsetDays: string
}
interface EditStage {
  key: number
  name: string
  description: string
  tasks: EditTask[]
}
let keySeq = 1

const selectedId = ref('')
const detail = ref<TemplateDetail | null>(null)
const detailLoading = ref(false)
const detailError = ref('')
const editStages = ref<EditStage[]>([])

function toEdit(stages: TemplateStage[]): EditStage[] {
  return stages.map((s) => ({
    key: keySeq++,
    name: s.name,
    description: s.description,
    tasks: s.tasks.map((t) => ({
      key: keySeq++,
      title: t.title,
      description: t.description,
      priority: t.priority,
      audience: t.audience,
      dueOffsetDays: t.dueOffsetDays === null ? '' : String(t.dueOffsetDays),
    })),
  }))
}

async function loadDetail(id: string) {
  detailLoading.value = true
  detailError.value = ''
  try {
    const d = await api.template(id)
    detail.value = d
    editStages.value = toEdit(d.stages)
  } catch (e) {
    detailError.value = errMsg(e, 'Не удалось загрузить шаблон')
  } finally {
    detailLoading.value = false
  }
}

function openTemplate(t: RoadmapTemplate) {
  selectedId.value = t.id
  detail.value = null
  editStages.value = []
  confirmDelete.value = false
  saveError.value = ''
  savedFlash.value = false
  void loadDetail(t.id)
  window.scrollTo({ top: 0 })
}

function closeDetail() {
  selectedId.value = ''
  detail.value = null
  window.scrollTo({ top: 0 })
}

const stageCount = computed(() => editStages.value.length)
const taskCount = computed(() => editStages.value.reduce((sum, s) => sum + s.tasks.length, 0))

function addStage() {
  editStages.value.push({ key: keySeq++, name: '', description: '', tasks: [] })
}
function removeStage(index: number) {
  editStages.value.splice(index, 1)
}
function addTask(stage: EditStage) {
  stage.tasks.push({
    key: keySeq++,
    title: '',
    description: '',
    priority: 'required',
    audience: 'applicant',
    dueOffsetDays: '',
  })
}
function removeTask(stage: EditStage, index: number) {
  stage.tasks.splice(index, 1)
}

const structureValid = computed(() =>
  editStages.value.every(
    (s) => s.name.trim() !== '' && s.tasks.every((t) => t.title.trim() !== ''),
  ),
)

function parseOffset(v: string): number | null {
  const s = String(v).trim()
  if (s === '') return null
  const n = Number(s)
  return Number.isFinite(n) ? Math.round(n) : null
}

const saving = ref(false)
const saveError = ref('')
const savedFlash = ref(false)
let flashTimer: number | undefined

async function saveStructure() {
  if (!selectedId.value || !structureValid.value || saving.value) return
  saving.value = true
  saveError.value = ''
  try {
    const res = await api.putTemplateStructure(
      selectedId.value,
      editStages.value.map((s) => ({
        name: s.name.trim(),
        description: s.description.trim() || undefined,
        tasks: s.tasks.map((t) => ({
          title: t.title.trim(),
          description: t.description.trim() || undefined,
          priority: t.priority as TaskPriority,
          audience: t.audience as TaskAudience,
          dueOffsetDays: parseOffset(t.dueOffsetDays),
        })),
      })),
    )
    detail.value = res
    editStages.value = toEdit(res.stages)
    templates.value = templates.value.map((t) => (t.id === res.template.id ? res.template : t))
    savedFlash.value = true
    window.clearTimeout(flashTimer)
    flashTimer = window.setTimeout(() => {
      savedFlash.value = false
    }, 3000)
  } catch (e) {
    saveError.value = errMsg(e, 'Не удалось сохранить структуру')
  } finally {
    saving.value = false
  }
}

// --- удаление шаблона ---
const confirmDelete = ref(false)
const deleting = ref(false)

async function removeTemplate() {
  if (!selectedId.value || deleting.value) return
  deleting.value = true
  try {
    await api.deleteTemplate(selectedId.value)
    templates.value = templates.value.filter((t) => t.id !== selectedId.value)
    closeDetail()
  } catch (e) {
    opError.value = errMsg(e, 'Не удалось удалить шаблон')
  } finally {
    deleting.value = false
    confirmDelete.value = false
  }
}
</script>

<template>
  <div class="fade-in">
    <!-- Шапка -->
    <div class="mb-6 flex flex-wrap items-end justify-between gap-4">
      <div>
        <div class="mb-2 font-display text-[11px] uppercase tracking-[.24em] text-accent">
          Конструктор пути
        </div>
        <h2 class="font-display text-3xl font-black">Шаблоны roadmap</h2>
        <p class="mt-2 max-w-[520px] text-[13px] text-muted">
          Готовые пути поступления по странам: настрой этапы и задачи один раз — и назначай
          студентам в один клик.
        </p>
      </div>
      <AppButton @click="openCreate">
        <AppIcon name="plus" :size="15" />
        Создать шаблон
      </AppButton>
    </div>

    <!-- Зелёная плашка: roadmap назначен -->
    <div
      v-if="assignSuccess"
      class="fade-in mb-4 flex items-center gap-3 rounded-card border border-good/50 bg-good/10 px-5 py-3.5"
    >
      <AppIcon name="check" :size="16" class="flex-none text-good" />
      <span class="min-w-0 flex-1 text-[13px] text-good">
        <b class="font-bold">Roadmap назначен.</b> {{ assignSuccess }}
      </span>
      <button
        class="grid h-7 w-7 flex-none place-items-center rounded-lg text-good transition hover:bg-good/10"
        aria-label="Скрыть"
        @click="assignSuccess = ''"
      >
        <AppIcon name="x" :size="14" />
      </button>
    </div>

    <!-- Ошибка операции -->
    <div
      v-if="opError"
      class="fade-in mb-4 flex items-center gap-3 rounded-card border border-danger/50 bg-danger/10 px-5 py-3.5"
    >
      <span class="min-w-0 flex-1 text-[13px] text-danger">{{ opError }}</span>
      <button
        class="grid h-7 w-7 flex-none place-items-center rounded-lg text-danger transition hover:bg-danger/10"
        aria-label="Скрыть"
        @click="opError = ''"
      >
        <AppIcon name="x" :size="14" />
      </button>
    </div>

    <!-- Загрузка списка -->
    <div v-if="loading" class="grid grid-cols-1 gap-4 md:grid-cols-2">
      <div class="h-56 animate-pulse rounded-card border border-line bg-panel" />
      <div class="h-56 animate-pulse rounded-card border border-line bg-panel" />
    </div>

    <!-- Ошибка загрузки -->
    <div
      v-else-if="error"
      class="fade-in flex flex-wrap items-center gap-3 rounded-card border border-danger/50 bg-danger/10 px-5 py-4"
    >
      <div class="min-w-0 text-sm text-danger">
        <b class="font-bold">Не удалось загрузить шаблоны.</b>
        <span class="text-danger/80"> {{ error }}</span>
      </div>
      <AppButton variant="danger" size="sm" class="ml-auto" @click="load">Повторить</AppButton>
    </div>

    <template v-else>
      <!-- ===== Сетка шаблонов ===== -->
      <div v-if="!selectedId">
        <div v-if="templates.length === 0" class="rounded-card border border-line bg-panel">
          <EmptyState
            icon="map"
            title="Шаблонов пока нет"
            sub="Создай первый шаблон roadmap — его можно будет назначать студентам"
          />
        </div>
        <div v-else class="grid grid-cols-1 gap-4 md:grid-cols-2">
          <div
            v-for="t in templates"
            :key="t.id"
            class="fade-in relative overflow-hidden rounded-[20px] border border-line bg-gradient-to-b from-[#161616] to-[#111111] p-6 transition hover:border-accent-dim"
          >
            <!-- полупрозрачный флаг страны -->
            <div
              v-if="t.country.flagUrl"
              class="pointer-events-none absolute -right-8 -top-8 h-44 w-44 rounded-full bg-cover bg-center opacity-[.14] grayscale-[.2]"
              :style="{ backgroundImage: `url(${t.country.flagUrl})` }"
            />
            <div class="relative">
              <h3 class="font-display text-xl font-black">{{ t.name }}</h3>
              <div class="mt-3 flex flex-wrap items-center gap-2">
                <span :class="CHIP_Y">{{ t.year }}</span>
                <span :class="CHIP">{{ t.country.flagEmoji }} {{ t.country.name }}</span>
                <span :class="CHIP">{{ degreeLabel(t.degree) }}</span>
              </div>
              <div class="mt-3 text-xs font-bold text-muted">
                {{ t.stagesCount }} {{ plural(t.stagesCount, ['этап', 'этапа', 'этапов']) }}
                ·
                {{ t.tasksCount }} {{ plural(t.tasksCount, ['задача', 'задачи', 'задач']) }}
              </div>
              <p v-if="t.description" class="mt-2 text-[12.5px] leading-relaxed text-muted">
                {{ t.description }}
              </p>
              <div class="mt-5 flex flex-wrap gap-2.5">
                <AppButton size="sm" @click="openTemplate(t)">
                  Открыть
                  <AppIcon name="arrowRight" :size="14" />
                </AppButton>
                <AppButton variant="ghost" size="sm" @click="openAssign(t)">
                  <AppIcon name="users" :size="14" />
                  Назначить студенту
                </AppButton>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- ===== Детальный вид: редактор структуры ===== -->
      <div v-else class="fade-in">
        <button
          class="mb-4 inline-flex items-center gap-1.5 text-[12.5px] font-bold text-muted transition hover:text-accent"
          @click="closeDetail"
        >
          ← Все шаблоны
        </button>

        <!-- Загрузка деталей -->
        <div v-if="detailLoading" class="space-y-4">
          <div class="h-44 animate-pulse rounded-card border border-line bg-panel" />
          <div class="h-64 animate-pulse rounded-card border border-line bg-panel" />
        </div>

        <!-- Ошибка деталей -->
        <div
          v-else-if="detailError"
          class="fade-in flex flex-wrap items-center gap-3 rounded-card border border-danger/50 bg-danger/10 px-5 py-4"
        >
          <div class="min-w-0 text-sm text-danger">
            <b class="font-bold">Не удалось загрузить шаблон.</b>
            <span class="text-danger/80"> {{ detailError }}</span>
          </div>
          <AppButton variant="danger" size="sm" class="ml-auto" @click="loadDetail(selectedId)">
            Повторить
          </AppButton>
        </div>

        <template v-else-if="detail">
          <!-- Карточка шаблона -->
          <div
            class="relative overflow-hidden rounded-[20px] border border-line bg-gradient-to-b from-[#161616] to-[#111111] p-6"
          >
            <div
              v-if="detail.template.country.flagUrl"
              class="pointer-events-none absolute -right-8 -top-8 h-52 w-52 rounded-full bg-cover bg-center opacity-[.14] grayscale-[.2]"
              :style="{ backgroundImage: `url(${detail.template.country.flagUrl})` }"
            />
            <div class="relative">
              <div class="flex flex-wrap items-center gap-2.5">
                <h3 class="font-display text-2xl font-black">{{ detail.template.name }}</h3>
                <span :class="CHIP_Y">{{ detail.template.year }}</span>
                <span :class="CHIP">
                  {{ detail.template.country.flagEmoji }} {{ detail.template.country.name }}
                </span>
                <span :class="CHIP">{{ degreeLabel(detail.template.degree) }}</span>
              </div>
              <p
                v-if="detail.template.description"
                class="mt-2 max-w-[560px] text-[13px] text-muted"
              >
                {{ detail.template.description }}
              </p>
              <div class="mt-4 flex flex-wrap gap-7">
                <div>
                  <b class="font-display text-xl font-black text-accent">{{ stageCount }}</b>
                  <small class="block text-[11px] tracking-wide text-muted">
                    {{ plural(stageCount, ['этап', 'этапа', 'этапов']) }}
                  </small>
                </div>
                <div>
                  <b class="font-display text-xl font-black text-accent">{{ taskCount }}</b>
                  <small class="block text-[11px] tracking-wide text-muted">
                    {{ plural(taskCount, ['задача', 'задачи', 'задач']) }}
                  </small>
                </div>
              </div>
              <div class="mt-5 flex flex-wrap items-center gap-2.5">
                <AppButton variant="ghost" size="sm" @click="openAssign(detail.template)">
                  <AppIcon name="users" :size="14" />
                  Назначить студенту
                </AppButton>
                <template v-if="confirmDelete">
                  <span class="text-xs font-bold text-muted">Удалить шаблон навсегда?</span>
                  <AppButton
                    variant="danger"
                    size="sm"
                    :disabled="deleting"
                    @click="removeTemplate"
                  >
                    {{ deleting ? 'Удаление…' : 'Да, удалить' }}
                  </AppButton>
                  <AppButton variant="subtle" size="sm" @click="confirmDelete = false">
                    Отмена
                  </AppButton>
                </template>
                <AppButton v-else variant="danger" size="sm" @click="confirmDelete = true">
                  <AppIcon name="trash" :size="14" />
                  Удалить шаблон
                </AppButton>
              </div>
            </div>
          </div>

          <!-- Редактор структуры -->
          <div class="mb-3 mt-7">
            <h3 class="flex items-center gap-2 font-display text-base font-extrabold">
              <AppIcon name="task" :size="17" class="text-accent" />
              Структура шаблона
            </h3>
            <p class="mt-1 max-w-[640px] text-xs text-muted">
              Этапы и задачи, которые получит студент при назначении. «День от старта» — через
              сколько дней после назначения наступит дедлайн задачи.
            </p>
          </div>

          <div v-if="editStages.length === 0" class="rounded-card border border-line bg-panel">
            <EmptyState
              icon="map"
              title="В шаблоне пока нет этапов"
              sub="Добавь первый этап — с него начнётся путь студента"
            />
          </div>

          <div v-else class="space-y-4">
            <div
              v-for="(s, si) in editStages"
              :key="s.key"
              class="rounded-card border border-line bg-panel p-5"
            >
              <div class="mb-4 flex items-center justify-between gap-3">
                <div class="flex items-center gap-2.5">
                  <span
                    class="grid h-7 w-7 flex-none place-items-center rounded-lg bg-accent font-display text-[13px] font-black text-black"
                  >
                    {{ si + 1 }}
                  </span>
                  <b class="font-display text-[12px] font-extrabold uppercase tracking-wider text-muted">
                    Этап {{ si + 1 }}
                  </b>
                </div>
                <button :class="ICON_BTN_DANGER" title="Удалить этап" @click="removeStage(si)">
                  <AppIcon name="trash" :size="15" />
                </button>
              </div>

              <div class="grid grid-cols-1 gap-3 md:grid-cols-2">
                <AppInput
                  v-model="s.name"
                  label="Название этапа"
                  placeholder="Например, Pre-Admission"
                />
                <AppInput
                  v-model="s.description"
                  label="Описание"
                  placeholder="Коротко о содержании этапа"
                />
              </div>

              <div class="mb-2 mt-5 text-[11px] font-bold uppercase tracking-widest text-muted">
                Задачи этапа
              </div>

              <!-- заголовки колонок (md+) -->
              <div v-if="s.tasks.length > 0" :class="['mb-1.5 hidden md:grid', TASK_GRID_COLS]">
                <span class="text-[10px] font-bold uppercase tracking-wider text-muted2">Задача</span>
                <span class="text-[10px] font-bold uppercase tracking-wider text-muted2">Приоритет</span>
                <span class="text-[10px] font-bold uppercase tracking-wider text-muted2">Кому</span>
                <span class="text-[10px] font-bold uppercase leading-tight tracking-wider text-muted2">
                  День от старта
                </span>
                <span />
              </div>

              <p
                v-if="s.tasks.length === 0"
                class="rounded-lg border border-dashed border-line px-3 py-3 text-center text-xs text-muted2"
              >
                В этапе пока нет задач
              </p>

              <div v-else class="space-y-2">
                <div v-for="(t, ti) in s.tasks" :key="t.key" :class="['grid', TASK_GRID_COLS]">
                  <input
                    v-model="t.title"
                    :class="FIELD"
                    class="col-span-2 md:col-span-1"
                    type="text"
                    placeholder="Название задачи"
                  />
                  <select v-model="t.priority" :class="FIELD_SELECT" title="Приоритет">
                    <option v-for="o in PRIORITY_OPTIONS" :key="o.value" :value="o.value">
                      {{ o.label }}
                    </option>
                  </select>
                  <select v-model="t.audience" :class="FIELD_SELECT" title="Кому адресована задача">
                    <option v-for="o in AUDIENCE_OPTIONS" :key="o.value" :value="o.value">
                      {{ o.label }}
                    </option>
                  </select>
                  <input
                    v-model="t.dueOffsetDays"
                    :class="FIELD"
                    type="number"
                    min="0"
                    placeholder="День"
                    title="День от старта"
                  />
                  <button
                    :class="ICON_BTN_DANGER"
                    class="justify-self-end md:justify-self-auto"
                    title="Удалить задачу"
                    @click="removeTask(s, ti)"
                  >
                    <AppIcon name="trash" :size="14" />
                  </button>
                </div>
              </div>

              <button
                class="mt-3 flex w-full items-center justify-center gap-2 rounded-[11px] border border-dashed border-line p-2.5 text-xs font-bold text-muted transition hover:border-accent hover:text-accent"
                @click="addTask(s)"
              >
                <AppIcon name="plus" :size="13" />
                Добавить задачу
              </button>
            </div>
          </div>

          <button :class="[ADD_BTN, 'mt-4']" @click="addStage">
            <AppIcon name="plus" :size="14" />
            Добавить этап
          </button>

          <div class="mt-5 flex flex-wrap items-center gap-3">
            <AppButton :disabled="saving || !structureValid" @click="saveStructure">
              {{ saving ? 'Сохранение…' : 'Сохранить структуру' }}
            </AppButton>
            <span v-if="!structureValid" class="text-xs text-muted2">
              Заполни названия всех этапов и задач
            </span>
            <span
              v-else-if="savedFlash"
              class="fade-in flex items-center gap-1.5 text-xs font-bold text-good"
            >
              <AppIcon name="check" :size="14" />
              Структура сохранена
            </span>
          </div>
          <p v-if="saveError" :class="[DANGER_PLATE, 'mt-3']">{{ saveError }}</p>
        </template>
      </div>
    </template>

    <!-- ===== Модалка: новый шаблон ===== -->
    <AppModal v-model:open="createOpen" title="Новый шаблон">
      <div class="space-y-4">
        <AppInput
          v-model="createForm.name"
          label="Название"
          placeholder="Например, Китай · Бакалавриат"
        />
        <AppSelect
          v-model="createForm.countryId"
          label="Страна"
          :options="countryOptions"
          placeholder="Выбери страну"
        />
        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <AppSelect v-model="createForm.degree" label="Степень" :options="DEGREE_OPTIONS" />
          <AppInput v-model="createForm.year" label="Год поступления" type="number" placeholder="2027" />
        </div>
        <label class="block">
          <span class="mb-1.5 block text-[11px] font-bold uppercase tracking-widest text-muted">
            Описание
          </span>
          <textarea
            v-model="createForm.description"
            rows="3"
            placeholder="Для кого этот путь и что в него входит"
            class="w-full resize-none rounded-xl border border-line bg-panel2 px-4 py-3 text-[13.5px] text-ink placeholder-muted2 transition focus:border-accent-dim focus:outline-none"
          />
        </label>
        <p v-if="createError" :class="DANGER_PLATE">{{ createError }}</p>
      </div>
      <template #footer>
        <AppButton variant="subtle" @click="createOpen = false">Отмена</AppButton>
        <AppButton :disabled="createBusy || !createValid" @click="submitCreate">
          {{ createBusy ? 'Создание…' : 'Создать шаблон' }}
        </AppButton>
      </template>
    </AppModal>

    <!-- ===== Модалка: назначить студенту ===== -->
    <AppModal v-model:open="assignOpen" title="Назначить roadmap">
      <div class="space-y-4">
        <div class="flex items-center gap-3 rounded-xl border border-line bg-panel2 px-4 py-3">
          <AppIcon name="map" :size="18" class="flex-none text-accent" />
          <div class="min-w-0">
            <b class="block truncate text-[12.5px] font-bold">{{ assignTarget?.name }}</b>
            <small v-if="assignTarget" class="text-[11px] text-muted2">
              {{ assignTarget.country.flagEmoji }} {{ assignTarget.country.name }}
              · {{ degreeLabel(assignTarget.degree) }} · {{ assignTarget.year }}
            </small>
          </div>
        </div>

        <p v-if="usersLoading" class="text-xs text-muted2">
          Загружаем списки студентов и менторов…
        </p>
        <p
          v-else-if="usersLoaded && applicants.length === 0"
          class="rounded-lg border border-dashed border-line px-3 py-3 text-center text-xs text-muted2"
        >
          Нет студентов для назначения
        </p>

        <AppSelect
          v-model="assignForm.applicantId"
          label="Студент"
          :options="applicantOptions"
          placeholder="Выбери студента"
        />
        <div>
          <AppSelect v-model="assignForm.mentorId" label="Ментор" :options="mentorOptions" />
          <p class="mt-1.5 text-[11px] text-muted2">
            Если ментора не выбрать, roadmap получит ментор студента по умолчанию.
          </p>
        </div>
        <p v-if="assignError" :class="DANGER_PLATE">{{ assignError }}</p>
      </div>
      <template #footer>
        <AppButton variant="subtle" @click="assignOpen = false">Отмена</AppButton>
        <AppButton :disabled="assignBusy || !assignForm.applicantId" @click="submitAssign">
          {{ assignBusy ? 'Назначение…' : 'Назначить' }}
        </AppButton>
      </template>
    </AppModal>
  </div>
</template>
