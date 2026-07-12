<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { api } from '../../api'
import type { Subtask, Task, TaskPriority, TaskStatus } from '../../api/types'
import AppButton from '../ui/AppButton.vue'
import AppIcon from '../ui/AppIcon.vue'
import AppInput from '../ui/AppInput.vue'
import AppModal from '../ui/AppModal.vue'
import AppSelect from '../ui/AppSelect.vue'
import Avatar from '../ui/Avatar.vue'
import PriorityPill from '../ui/PriorityPill.vue'
import { daysUntil, fmtDate } from '../../utils/format'

const props = defineProps<{ task: Task | null; canEdit: boolean }>()
const open = defineModel<boolean>('open', { default: false })
const emit = defineEmits<{ (e: 'updated'): void }>()

const STATUS_OPTIONS = [
  { value: 'planned', label: 'Запланировано' },
  { value: 'in_progress', label: 'В работе' },
  { value: 'done', label: 'Готово' },
]
const PRIORITY_OPTIONS = [
  { value: 'required', label: 'Обязательно' },
  { value: 'recommended', label: 'Рекомендуется' },
  { value: 'optional', label: 'По желанию' },
]

// Локальная копия задачи — чтобы мгновенно отражать изменения в модалке.
const local = ref<Task | null>(null)
const error = ref('')
const editMode = ref(false)
const confirmDelete = ref(false)
const saving = ref(false)
const deleting = ref(false)
const addingSubtask = ref(false)
const newSubtask = ref('')

const form = reactive({
  title: '',
  description: '',
  dueDate: '',
  priority: 'required',
})

function syncFromProps() {
  const t = props.task
  local.value = t ? { ...t, subtasks: t.subtasks.map((s) => ({ ...s })) } : null
  error.value = ''
  editMode.value = false
  confirmDelete.value = false
  newSubtask.value = ''
}

watch(() => props.task, syncFromProps, { immediate: true })
watch(open, (v) => {
  if (v) syncFromProps()
})

function applyUpdated(t: Task) {
  local.value = { ...t, subtasks: t.subtasks.map((s) => ({ ...s })) }
}

function errMessage(e: unknown, fallback: string): string {
  return e instanceof Error && e.message ? e.message : fallback
}

const overdue = computed(() => {
  const t = local.value
  if (!t || t.status === 'done' || !t.dueDate) return false
  const d = daysUntil(t.dueDate)
  return d !== null && d < 0
})

const doneCount = computed(() => local.value?.subtasks.filter((s) => s.isDone).length ?? 0)

// --- статус ---
const statusModel = computed<string>({
  get: () => local.value?.status ?? 'planned',
  set: (v) => {
    void changeStatus(v as TaskStatus)
  },
})

async function changeStatus(s: TaskStatus) {
  const t = local.value
  if (!t || t.status === s) return
  const prev = t.status
  t.status = s // оптимистично, чтобы селект не «прыгал»
  error.value = ''
  try {
    const updated = await api.updateTask(t.id, { status: s })
    applyUpdated(updated)
    emit('updated')
  } catch (e) {
    t.status = prev
    error.value = errMessage(e, 'Не удалось обновить статус задачи')
  }
}

// --- подзадачи ---
async function toggleSubtask(st: Subtask) {
  const next = !st.isDone
  st.isDone = next
  error.value = ''
  try {
    await api.updateSubtask(st.id, { isDone: next })
    emit('updated')
  } catch (e) {
    st.isDone = !next
    error.value = errMessage(e, 'Не удалось обновить подзадачу')
  }
}

async function addSubtask() {
  const t = local.value
  const title = newSubtask.value.trim()
  if (!t || !title || addingSubtask.value) return
  addingSubtask.value = true
  error.value = ''
  try {
    const st = await api.createSubtask(t.id, title)
    t.subtasks.push(st)
    newSubtask.value = ''
    emit('updated')
  } catch (e) {
    error.value = errMessage(e, 'Не удалось добавить подзадачу')
  } finally {
    addingSubtask.value = false
  }
}

// --- редактирование (только canEdit) ---
function startEdit() {
  const t = local.value
  if (!t) return
  form.title = t.title
  form.description = t.description
  form.dueDate = t.dueDate ? t.dueDate.slice(0, 10) : ''
  form.priority = t.priority
  confirmDelete.value = false
  error.value = ''
  editMode.value = true
}

async function saveEdit() {
  const t = local.value
  if (!t || saving.value) return
  const title = form.title.trim()
  if (!title) {
    error.value = 'Название задачи не может быть пустым'
    return
  }
  saving.value = true
  error.value = ''
  try {
    const updated = await api.updateTask(t.id, {
      title,
      description: form.description.trim(),
      dueDate: form.dueDate || null,
      priority: form.priority as TaskPriority,
    })
    applyUpdated(updated)
    editMode.value = false
    emit('updated')
  } catch (e) {
    error.value = errMessage(e, 'Не удалось сохранить изменения')
  } finally {
    saving.value = false
  }
}

// --- удаление (confirm-состояние внутри модалки) ---
async function doDelete() {
  const t = local.value
  if (!t || deleting.value) return
  deleting.value = true
  error.value = ''
  try {
    await api.deleteTask(t.id)
    open.value = false
    emit('updated')
  } catch (e) {
    error.value = errMessage(e, 'Не удалось удалить задачу')
  } finally {
    deleting.value = false
  }
}
</script>

<template>
  <AppModal v-model:open="open" :title="editMode ? 'Редактирование задачи' : (local?.title ?? 'Задача')">
    <div v-if="local" class="flex flex-col gap-5">
      <!-- Ошибка -->
      <div
        v-if="error"
        class="fade-in flex items-center gap-2.5 rounded-xl border border-danger/50 bg-danger/10 px-4 py-3 text-xs font-semibold text-danger"
      >
        <AppIcon name="x" :size="14" class="flex-none" />
        {{ error }}
      </div>

      <!-- РЕЖИМ РЕДАКТИРОВАНИЯ -->
      <template v-if="editMode">
        <AppInput v-model="form.title" label="Название" placeholder="Название задачи" required />
        <label class="block">
          <span class="mb-1.5 block text-[11px] font-bold uppercase tracking-widest text-muted">Описание</span>
          <textarea
            v-model="form.description"
            rows="4"
            placeholder="Что нужно сделать и на что обратить внимание"
            class="w-full resize-y rounded-xl border border-line bg-panel2 px-4 py-3 text-[13.5px] text-ink placeholder-muted2 transition focus:border-accent-dim focus:outline-none"
          />
        </label>
        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <AppInput v-model="form.dueDate" type="date" label="Дедлайн" />
          <AppSelect v-model="form.priority" label="Приоритет" :options="PRIORITY_OPTIONS" />
        </div>
      </template>

      <!-- РЕЖИМ ПРОСМОТРА -->
      <template v-else>
        <p v-if="local.description" class="whitespace-pre-line text-[13.5px] leading-relaxed text-muted">
          {{ local.description }}
        </p>

        <!-- Мета -->
        <div class="grid grid-cols-1 gap-x-4 gap-y-3.5 rounded-xl border border-line bg-panel2 p-4 sm:grid-cols-2">
          <div>
            <span class="mb-1 block text-[10px] uppercase tracking-[.18em] text-muted2">Этап</span>
            <b class="text-[13px] font-bold">{{ local.stageName || '—' }}</b>
          </div>
          <div>
            <span class="mb-1 block text-[10px] uppercase tracking-[.18em] text-muted2">Дедлайн</span>
            <b class="text-[13px] font-bold" :class="overdue ? 'text-danger' : ''">
              {{ fmtDate(local.dueDate) }}<span v-if="overdue"> · просрочено</span>
            </b>
          </div>
          <div>
            <span class="mb-1 block text-[10px] uppercase tracking-[.18em] text-muted2">Исполнитель</span>
            <div v-if="local.assigneeName" class="flex items-center gap-2">
              <Avatar :name="local.assigneeName" :size="22" />
              <b class="truncate text-[13px] font-bold">{{ local.assigneeName }}</b>
            </div>
            <b v-else class="text-[13px] font-bold text-muted2">Не назначен</b>
          </div>
          <div>
            <span class="mb-1 block text-[10px] uppercase tracking-[.18em] text-muted2">Приоритет</span>
            <PriorityPill :priority="local.priority" />
          </div>
        </div>

        <!-- Статус -->
        <AppSelect v-model="statusModel" label="Статус" :options="STATUS_OPTIONS" />

        <!-- Чек-лист подзадач -->
        <div>
          <div class="mb-2 flex items-center justify-between">
            <span class="text-[11px] font-bold uppercase tracking-widest text-muted">Чек-лист</span>
            <span v-if="local.subtasks.length > 0" class="text-[11px] font-semibold text-muted2">
              {{ doneCount }}/{{ local.subtasks.length }}
            </span>
          </div>

          <div v-if="local.subtasks.length > 0" class="mb-3 flex flex-col gap-1.5">
            <button
              v-for="st in local.subtasks"
              :key="st.id"
              class="flex w-full items-center gap-3 rounded-xl border border-line px-3.5 py-2.5 text-left transition hover:border-accent-dim hover:bg-panel2"
              @click="toggleSubtask(st)"
            >
              <span
                class="grid h-[18px] w-[18px] flex-none place-items-center rounded-[5px] border-2 transition"
                :class="st.isDone ? 'border-accent bg-accent' : 'border-muted2'"
              >
                <AppIcon v-if="st.isDone" name="check" :size="11" :stroke-width="3" class="text-black" />
              </span>
              <span class="min-w-0 flex-1 truncate text-[13px]" :class="st.isDone ? 'text-muted2 line-through' : ''">
                {{ st.title }}
              </span>
            </button>
          </div>
          <p v-else class="mb-3 text-xs text-muted2">Подзадач пока нет — добавь первый пункт чек-листа.</p>

          <form class="flex gap-2" @submit.prevent="addSubtask">
            <input
              v-model="newSubtask"
              placeholder="Новая подзадача…"
              class="min-w-0 flex-1 rounded-xl border border-line bg-panel2 px-4 py-2.5 text-[13px] text-ink placeholder-muted2 transition focus:border-accent-dim focus:outline-none"
            />
            <button
              type="submit"
              class="grid h-10 w-10 flex-none place-items-center rounded-xl bg-accent text-black transition hover:-translate-y-px disabled:cursor-not-allowed disabled:opacity-50"
              :disabled="addingSubtask || !newSubtask.trim()"
              aria-label="Добавить подзадачу"
            >
              <AppIcon name="plus" :size="16" :stroke-width="2.4" />
            </button>
          </form>
        </div>
      </template>
    </div>

    <template v-if="canEdit" #footer>
      <!-- редактирование -->
      <template v-if="editMode">
        <AppButton variant="subtle" size="sm" :disabled="saving" @click="editMode = false">Отмена</AppButton>
        <AppButton size="sm" :disabled="saving || !form.title.trim()" @click="saveEdit">
          {{ saving ? 'Сохранение…' : 'Сохранить' }}
        </AppButton>
      </template>
      <!-- подтверждение удаления -->
      <template v-else-if="confirmDelete">
        <span class="mr-auto self-center text-xs font-semibold text-danger">Удалить задачу безвозвратно?</span>
        <AppButton variant="subtle" size="sm" :disabled="deleting" @click="confirmDelete = false">Отмена</AppButton>
        <AppButton variant="danger" size="sm" :disabled="deleting" @click="doDelete">
          {{ deleting ? 'Удаление…' : 'Да, удалить' }}
        </AppButton>
      </template>
      <!-- обычные действия -->
      <template v-else>
        <AppButton variant="danger" size="sm" class="mr-auto" @click="confirmDelete = true">
          <AppIcon name="trash" :size="14" />
          Удалить
        </AppButton>
        <AppButton variant="subtle" size="sm" @click="startEdit">
          <AppIcon name="edit" :size="14" />
          Редактировать
        </AppButton>
      </template>
    </template>
  </AppModal>
</template>
