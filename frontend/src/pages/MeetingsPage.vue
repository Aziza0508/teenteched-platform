<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { api } from '../api'
import type { Meeting } from '../api/types'
import { useAuthStore } from '../stores/auth'
import { fmtTime } from '../utils/format'
import MonthCalendar from '../components/calendar/MonthCalendar.vue'
import AppButton from '../components/ui/AppButton.vue'
import AppIcon from '../components/ui/AppIcon.vue'
import AppInput from '../components/ui/AppInput.vue'
import AppModal from '../components/ui/AppModal.vue'
import AppSelect from '../components/ui/AppSelect.vue'
import EmptyState from '../components/ui/EmptyState.vue'
import SegmentedTabs from '../components/ui/SegmentedTabs.vue'

const auth = useAuthStore()
const canManage = computed(() => auth.role === 'mentor' || auth.isStaff)

// ---------- данные ----------
const meetings = ref<Meeting[]>([])
const loading = ref(true)
const error = ref('')
const nowTs = ref(Date.now())

async function load() {
  loading.value = true
  error.value = ''
  try {
    meetings.value = await api.meetings()
    nowTs.value = Date.now()
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Не удалось загрузить встречи'
  } finally {
    loading.value = false
  }
}

onMounted(load)

// ---------- вкладки ----------
const TABS = [
  { key: 'list', label: 'Список' },
  { key: 'calendar', label: 'Календарь' },
]
const view = ref('list')

// ---------- форматирование ----------
const MONTH_SHORT = new Intl.DateTimeFormat('ru-RU', { month: 'short' })
const DAY_LONG = new Intl.DateTimeFormat('ru-RU', { weekday: 'long', day: 'numeric', month: 'long' })

function toLocalISO(d: Date): string {
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  return `${d.getFullYear()}-${m}-${day}`
}

function dayOf(iso: string): number {
  return new Date(iso).getDate()
}
function monthOf(iso: string): string {
  return MONTH_SHORT.format(new Date(iso)).replace('.', '')
}

const STATUS_META: Record<Meeting['status'], { label: string; cls: string }> = {
  scheduled: { label: 'Запланирована', cls: 'bg-accent/15 text-accent' },
  completed: { label: 'Прошла', cls: 'bg-good/15 text-good' },
  cancelled: { label: 'Отменена', cls: 'bg-[#232323] text-muted' },
}

// ---------- список: предстоящие / прошедшие ----------
function isUpcoming(m: Meeting): boolean {
  return new Date(m.endsAt).getTime() >= nowTs.value
}

const upcoming = computed(() =>
  meetings.value.filter(isUpcoming).sort((a, b) => a.startsAt.localeCompare(b.startsAt)),
)
const past = computed(() =>
  meetings.value.filter((m) => !isUpcoming(m)).sort((a, b) => b.startsAt.localeCompare(a.startsAt)),
)

// ---------- календарь: выбранный день ----------
const selectedDay = ref('')

const dayMeetings = computed(() =>
  meetings.value
    .filter((m) => toLocalISO(new Date(m.startsAt)) === selectedDay.value)
    .sort((a, b) => a.startsAt.localeCompare(b.startsAt)),
)

const selectedDayLabel = computed(() => {
  if (!selectedDay.value) return ''
  const s = DAY_LONG.format(new Date(selectedDay.value + 'T00:00'))
  return s.charAt(0).toUpperCase() + s.slice(1)
})

// ---------- секции (общий рендер карточек для обеих вкладок) ----------
interface Section {
  key: string
  title: string
  count: number
  items: Meeting[]
  emptyTitle: string
  emptySub: string
}

const sections = computed<Section[]>(() => {
  if (view.value === 'calendar') {
    if (!selectedDay.value) return []
    return [{
      key: 'day',
      title: selectedDayLabel.value,
      count: dayMeetings.value.length,
      items: dayMeetings.value,
      emptyTitle: 'В этот день встреч нет',
      emptySub: 'Выберите другой день в календаре',
    }]
  }
  if (meetings.value.length === 0) return []
  const out: Section[] = [{
    key: 'upcoming',
    title: 'Предстоящие',
    count: upcoming.value.length,
    items: upcoming.value,
    emptyTitle: 'Нет предстоящих встреч',
    emptySub: canManage.value
      ? 'Назначьте новую встречу — она появится здесь'
      : 'Ментор назначит созвон и он появится здесь',
  }]
  if (past.value.length > 0) {
    out.push({
      key: 'past',
      title: 'Прошедшие',
      count: past.value.length,
      items: past.value,
      emptyTitle: '',
      emptySub: '',
    })
  }
  return out
})

// ---------- студенты для модалок ----------
const studentOptions = ref<Array<{ value: string; label: string }>>([])
const studentsLoaded = ref(false)
const studentsLoading = ref(false)

async function loadStudents() {
  if (studentsLoaded.value || studentsLoading.value) return
  studentsLoading.value = true
  try {
    if (auth.isStaff) {
      const users = await api.users({ role: 'applicant' })
      studentOptions.value = users.map((u) => ({
        value: u.id,
        label: `${u.firstName} ${u.lastName}`.trim(),
      }))
    } else {
      const students = await api.mentorStudents()
      studentOptions.value = students.map((s) => ({
        value: s.student.id,
        label: `${s.student.firstName} ${s.student.lastName}`.trim(),
      }))
    }
    studentsLoaded.value = true
  } catch (e) {
    modalError.value = e instanceof Error ? e.message : 'Не удалось загрузить список студентов'
  } finally {
    studentsLoading.value = false
  }
}

// ---------- создание встречи ----------
const DURATIONS = [
  { value: '30', label: '30 минут' },
  { value: '45', label: '45 минут' },
  { value: '60', label: '60 минут' },
  { value: '90', label: '90 минут' },
]

const createOpen = ref(false)
const saving = ref(false)
const modalError = ref('')

const createForm = reactive({
  applicantId: '',
  title: '',
  date: '',
  time: '',
  duration: '60',
  meetingLink: '',
})

const createValid = computed(
  () => !!createForm.applicantId && !!createForm.title.trim() && !!createForm.date && !!createForm.time,
)

function openCreate() {
  createForm.applicantId = ''
  createForm.title = ''
  createForm.date = toLocalISO(new Date())
  createForm.time = ''
  createForm.duration = '60'
  createForm.meetingLink = ''
  modalError.value = ''
  createOpen.value = true
  void loadStudents()
}

async function submitCreate() {
  if (!createValid.value || saving.value) return
  saving.value = true
  modalError.value = ''
  try {
    const startsAt = new Date(`${createForm.date}T${createForm.time}`)
    const endsAt = new Date(startsAt.getTime() + Number(createForm.duration) * 60000)
    const created = await api.createMeeting({
      applicantId: createForm.applicantId,
      title: createForm.title.trim(),
      startsAt: startsAt.toISOString(),
      endsAt: endsAt.toISOString(),
      meetingLink: createForm.meetingLink.trim() || undefined,
    })
    meetings.value.push(created)
    createOpen.value = false
  } catch (e) {
    modalError.value = e instanceof Error ? e.message : 'Не удалось создать встречу'
  } finally {
    saving.value = false
  }
}

// ---------- редактирование встречи ----------
const STATUS_OPTIONS = [
  { value: 'scheduled', label: 'Запланирована' },
  { value: 'completed', label: 'Прошла' },
  { value: 'cancelled', label: 'Отменена' },
]

const editOpen = ref(false)
const editId = ref('')

const editForm = reactive({
  title: '',
  date: '',
  time: '',
  duration: '60',
  status: 'scheduled',
  meetingLink: '',
  recordingUrl: '',
  transcriptUrl: '',
})

const editDurations = computed(() => {
  if (DURATIONS.some((d) => d.value === editForm.duration)) return DURATIONS
  return [...DURATIONS, { value: editForm.duration, label: `${editForm.duration} минут` }]
})

const editValid = computed(() => !!editForm.title.trim() && !!editForm.date && !!editForm.time)

function openEdit(m: Meeting) {
  const s = new Date(m.startsAt)
  editId.value = m.id
  editForm.title = m.title
  editForm.date = toLocalISO(s)
  editForm.time = `${String(s.getHours()).padStart(2, '0')}:${String(s.getMinutes()).padStart(2, '0')}`
  const dur = Math.round((new Date(m.endsAt).getTime() - s.getTime()) / 60000)
  editForm.duration = String(Math.max(dur, 5))
  editForm.status = m.status
  editForm.meetingLink = m.meetingLink
  editForm.recordingUrl = m.recordingUrl
  editForm.transcriptUrl = m.transcriptUrl
  modalError.value = ''
  editOpen.value = true
}

async function submitEdit() {
  if (!editValid.value || saving.value) return
  saving.value = true
  modalError.value = ''
  try {
    const startsAt = new Date(`${editForm.date}T${editForm.time}`)
    const endsAt = new Date(startsAt.getTime() + Number(editForm.duration) * 60000)
    const updated = await api.updateMeeting(editId.value, {
      title: editForm.title.trim(),
      startsAt: startsAt.toISOString(),
      endsAt: endsAt.toISOString(),
      status: editForm.status as Meeting['status'],
      meetingLink: editForm.meetingLink.trim(),
      recordingUrl: editForm.recordingUrl.trim(),
      transcriptUrl: editForm.transcriptUrl.trim(),
    })
    const i = meetings.value.findIndex((m) => m.id === updated.id)
    if (i !== -1) meetings.value[i] = updated
    editOpen.value = false
  } catch (e) {
    modalError.value = e instanceof Error ? e.message : 'Не удалось сохранить изменения'
  } finally {
    saving.value = false
  }
}

// ---------- удаление встречи ----------
const deleteOpen = ref(false)
const deleteTarget = ref<Meeting | null>(null)
const deleting = ref(false)
const deleteError = ref('')

function askDelete(m: Meeting) {
  deleteTarget.value = m
  deleteError.value = ''
  deleteOpen.value = true
}

async function confirmDelete() {
  if (!deleteTarget.value || deleting.value) return
  deleting.value = true
  deleteError.value = ''
  try {
    await api.deleteMeeting(deleteTarget.value.id)
    meetings.value = meetings.value.filter((m) => m.id !== deleteTarget.value!.id)
    deleteOpen.value = false
    deleteTarget.value = null
  } catch (e) {
    deleteError.value = e instanceof Error ? e.message : 'Не удалось удалить встречу'
  } finally {
    deleting.value = false
  }
}
</script>

<template>
  <div class="fade-in">
    <!-- Шапка -->
    <div class="mb-6 flex flex-wrap items-end justify-between gap-5">
      <div>
        <div class="mb-2 font-display text-[11px] uppercase tracking-[.24em] text-accent">
          Календарь сопровождения
        </div>
        <h2 class="font-display text-3xl font-black">Встречи</h2>
        <p class="mt-2 max-w-[440px] text-sm text-muted">
          Созвоны с ментором: планируйте, подключайтесь и возвращайтесь к записям.
        </p>
      </div>
      <AppButton v-if="canManage" @click="openCreate">
        <AppIcon name="plus" :size="16" :stroke-width="2.4" />
        Назначить встречу
      </AppButton>
    </div>

    <SegmentedTabs v-model="view" :tabs="TABS" class="mb-5" />

    <!-- Загрузка -->
    <div v-if="loading" class="flex flex-col gap-2.5">
      <div v-for="i in 4" :key="i" class="h-[86px] animate-pulse rounded-card border border-line bg-panel" />
    </div>

    <!-- Ошибка -->
    <div
      v-else-if="error"
      class="fade-in flex flex-wrap items-center gap-3 rounded-card border border-danger/50 bg-danger/10 px-5 py-4"
    >
      <AppIcon name="x" :size="18" class="flex-none text-danger" />
      <div class="min-w-0 text-sm text-danger">
        <b class="font-bold">Не удалось загрузить встречи.</b>
        <span class="text-danger/80"> {{ error }}</span>
      </div>
      <AppButton variant="danger" size="sm" class="ml-auto" @click="load">Повторить</AppButton>
    </div>

    <template v-else>
      <!-- Календарь -->
      <div v-if="view === 'calendar'" class="fade-in mb-6">
        <MonthCalendar :meetings="meetings" @select-day="selectedDay = $event" />
        <p v-if="!selectedDay" class="mt-4 text-center text-xs text-muted2">
          Нажмите на день, чтобы увидеть встречи
        </p>
      </div>

      <!-- Пустое состояние всего списка -->
      <div
        v-if="view === 'list' && meetings.length === 0"
        class="fade-in rounded-card border border-line bg-panel"
      >
        <EmptyState
          icon="cal"
          title="Пока встреч не запланировано"
          :sub="canManage
            ? 'Нажмите «Назначить встречу», чтобы создать первую'
            : 'Ментор назначит созвон и он появится здесь'"
        />
      </div>

      <!-- Секции с карточками (список / встречи выбранного дня) -->
      <section v-for="sec in sections" :key="sec.key" class="fade-in mb-7 last:mb-0">
        <div class="mb-3 flex items-center gap-3">
          <span class="h-5 w-1 flex-none rounded bg-accent" />
          <b class="font-display text-base font-extrabold">{{ sec.title }}</b>
          <span class="rounded-full border border-line bg-panel px-2.5 py-0.5 text-[11px] text-muted2">
            {{ sec.count }}
          </span>
        </div>

        <div v-if="sec.items.length === 0" class="rounded-card border border-line bg-panel">
          <EmptyState icon="cal" :title="sec.emptyTitle" :sub="sec.emptySub" />
        </div>

        <div v-else class="flex flex-col gap-2.5">
          <div
            v-for="m in sec.items"
            :key="m.id"
            class="flex flex-wrap items-center gap-3.5 rounded-card border border-line bg-panel p-4 transition hover:border-accent-dim sm:gap-4"
          >
            <!-- Блок даты -->
            <div class="flex h-[54px] w-[54px] flex-none flex-col items-center justify-center rounded-xl border border-line bg-panel2">
              <span
                class="font-display text-2xl font-black leading-none"
                :class="isUpcoming(m) && m.status !== 'cancelled' ? 'text-accent' : 'text-muted'"
              >
                {{ dayOf(m.startsAt) }}
              </span>
              <span class="mt-0.5 text-[10px] font-bold uppercase tracking-wider text-muted2">
                {{ monthOf(m.startsAt) }}
              </span>
            </div>

            <!-- Тема + участники + время -->
            <div class="min-w-0 flex-1">
              <b class="block truncate text-sm font-bold">{{ m.title }}</b>
              <small class="block truncate text-[11.5px] text-muted">
                {{ m.applicantName }} · {{ m.mentorName }}
              </small>
              <small class="flex items-center gap-1 text-[11.5px] text-muted2">
                <AppIcon name="clock" :size="12" class="flex-none" />
                {{ fmtTime(m.startsAt) }}–{{ fmtTime(m.endsAt) }}
              </small>
            </div>

            <!-- Статус -->
            <span
              class="whitespace-nowrap rounded-full px-3 py-1 text-[11px] font-bold"
              :class="STATUS_META[m.status].cls"
            >
              {{ STATUS_META[m.status].label }}
            </span>

            <!-- Действия -->
            <div class="flex flex-none flex-wrap items-center gap-2">
              <a
                v-if="isUpcoming(m) && m.status !== 'cancelled' && m.meetingLink"
                :href="m.meetingLink"
                target="_blank"
                rel="noopener noreferrer"
                class="whitespace-nowrap rounded-[9px] bg-accent px-3.5 py-2 text-[11.5px] font-bold text-black transition hover:-translate-y-px"
              >
                Подключиться
              </a>
              <template v-if="!isUpcoming(m)">
                <a
                  v-if="m.recordingUrl"
                  :href="m.recordingUrl"
                  target="_blank"
                  rel="noopener noreferrer"
                  class="inline-flex items-center gap-1.5 whitespace-nowrap rounded-[9px] border border-accent-dim px-3 py-2 text-[11.5px] font-bold text-accent transition hover:bg-accent/10"
                >
                  <AppIcon name="video" :size="14" />
                  Запись
                </a>
                <a
                  v-if="m.transcriptUrl"
                  :href="m.transcriptUrl"
                  target="_blank"
                  rel="noopener noreferrer"
                  class="inline-flex items-center gap-1.5 whitespace-nowrap rounded-[9px] border border-accent-dim px-3 py-2 text-[11.5px] font-bold text-accent transition hover:bg-accent/10"
                >
                  <AppIcon name="file" :size="14" />
                  Транскрипт
                </a>
              </template>
              <template v-if="canManage">
                <button
                  class="grid h-8 w-8 place-items-center rounded-[9px] border border-line bg-panel2 text-muted transition hover:border-accent-dim hover:text-ink"
                  aria-label="Редактировать встречу"
                  @click="openEdit(m)"
                >
                  <AppIcon name="edit" :size="15" />
                </button>
                <button
                  class="grid h-8 w-8 place-items-center rounded-[9px] border border-line bg-panel2 text-muted transition hover:border-danger/60 hover:text-danger"
                  aria-label="Удалить встречу"
                  @click="askDelete(m)"
                >
                  <AppIcon name="trash" :size="15" />
                </button>
              </template>
            </div>
          </div>
        </div>
      </section>
    </template>

    <!-- Модалка: назначить встречу -->
    <AppModal v-model:open="createOpen" title="Назначить встречу">
      <div class="flex flex-col gap-4">
        <div
          v-if="modalError"
          class="rounded-xl border border-danger/50 bg-danger/10 px-4 py-3 text-xs text-danger"
        >
          {{ modalError }}
        </div>
        <div>
          <AppSelect
            v-model="createForm.applicantId"
            label="Студент"
            :options="studentOptions"
            :placeholder="studentsLoading ? 'Загрузка студентов…' : 'Выберите студента'"
          />
          <p v-if="studentsLoaded && studentOptions.length === 0" class="mt-1.5 text-[11px] text-muted2">
            Нет доступных студентов
          </p>
        </div>
        <AppInput
          v-model="createForm.title"
          label="Тема встречи"
          placeholder="Например: Разбор мотивационного эссе"
          required
        />
        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <AppInput v-model="createForm.date" label="Дата" type="date" required />
          <AppInput v-model="createForm.time" label="Время" type="time" required />
        </div>
        <AppSelect v-model="createForm.duration" label="Длительность" :options="DURATIONS" />
        <AppInput
          v-model="createForm.meetingLink"
          label="Ссылка на созвон"
          type="url"
          placeholder="https://meet.google.com/…"
        />
      </div>
      <template #footer>
        <AppButton variant="subtle" @click="createOpen = false">Отмена</AppButton>
        <AppButton :disabled="!createValid || saving" @click="submitCreate">
          {{ saving ? 'Сохранение…' : 'Назначить' }}
        </AppButton>
      </template>
    </AppModal>

    <!-- Модалка: редактировать встречу -->
    <AppModal v-model:open="editOpen" title="Редактировать встречу">
      <div class="flex flex-col gap-4">
        <div
          v-if="modalError"
          class="rounded-xl border border-danger/50 bg-danger/10 px-4 py-3 text-xs text-danger"
        >
          {{ modalError }}
        </div>
        <AppInput v-model="editForm.title" label="Тема встречи" required />
        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <AppInput v-model="editForm.date" label="Дата" type="date" required />
          <AppInput v-model="editForm.time" label="Время" type="time" required />
        </div>
        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <AppSelect v-model="editForm.duration" label="Длительность" :options="editDurations" />
          <AppSelect v-model="editForm.status" label="Статус" :options="STATUS_OPTIONS" />
        </div>
        <AppInput
          v-model="editForm.meetingLink"
          label="Ссылка на созвон"
          type="url"
          placeholder="https://meet.google.com/…"
        />
        <AppInput
          v-model="editForm.recordingUrl"
          label="Ссылка на запись"
          type="url"
          placeholder="https://…"
        />
        <AppInput
          v-model="editForm.transcriptUrl"
          label="Ссылка на транскрипт"
          type="url"
          placeholder="https://…"
        />
      </div>
      <template #footer>
        <AppButton variant="subtle" @click="editOpen = false">Отмена</AppButton>
        <AppButton :disabled="!editValid || saving" @click="submitEdit">
          {{ saving ? 'Сохранение…' : 'Сохранить' }}
        </AppButton>
      </template>
    </AppModal>

    <!-- Модалка: удалить встречу -->
    <AppModal v-model:open="deleteOpen" title="Удалить встречу">
      <div class="flex flex-col gap-4">
        <div
          v-if="deleteError"
          class="rounded-xl border border-danger/50 bg-danger/10 px-4 py-3 text-xs text-danger"
        >
          {{ deleteError }}
        </div>
        <p class="text-sm text-muted">
          Встреча «<b class="text-ink">{{ deleteTarget?.title }}</b>» будет удалена без возможности
          восстановления.
        </p>
      </div>
      <template #footer>
        <AppButton variant="subtle" @click="deleteOpen = false">Отмена</AppButton>
        <AppButton variant="danger" :disabled="deleting" @click="confirmDelete">
          {{ deleting ? 'Удаление…' : 'Удалить' }}
        </AppButton>
      </template>
    </AppModal>
  </div>
</template>
