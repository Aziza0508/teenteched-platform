<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { api } from '../../api'
import type { Role, User } from '../../api/types'
import { useAuthStore } from '../../stores/auth'
import AppButton from '../../components/ui/AppButton.vue'
import AppIcon from '../../components/ui/AppIcon.vue'
import AppInput from '../../components/ui/AppInput.vue'
import AppModal from '../../components/ui/AppModal.vue'
import AppSelect from '../../components/ui/AppSelect.vue'
import Avatar from '../../components/ui/Avatar.vue'
import EmptyState from '../../components/ui/EmptyState.vue'
import SegmentedTabs from '../../components/ui/SegmentedTabs.vue'
import StatCard from '../../components/ui/StatCard.vue'
import { fmtDate } from '../../utils/format'

const auth = useAuthStore()

// ---------- справочники ----------
const ROLE_LABELS: Record<Role, string> = {
  super_admin: 'Супер-админ',
  admin: 'Админ',
  mentor: 'Ментор',
  applicant: 'Студент',
}
const ROLE_CHIP: Record<Role, string> = {
  super_admin: 'bg-accent text-black',
  admin: 'bg-accent/15 text-accent',
  mentor: 'border border-line bg-panel2 text-ink',
  applicant: 'border border-line bg-panel2 text-muted',
}
const ROLE_TABS = [
  { key: 'all', label: 'Все' },
  { key: 'applicant', label: 'Студенты' },
  { key: 'mentor', label: 'Менторы' },
  { key: 'admin', label: 'Админы' },
]

const isSuperAdmin = computed(() => auth.user?.role === 'super_admin')

function fullName(u: User): string {
  return `${u.firstName} ${u.lastName}`.trim()
}

function errMsg(e: unknown): string {
  return e instanceof Error ? e.message : 'Что-то пошло не так, попробуйте ещё раз'
}

// ---------- данные ----------
const users = ref<User[]>([])
const loading = ref(true)
const loadError = ref('')
const actionError = ref('')

async function load(initial = false): Promise<void> {
  if (initial) loading.value = true
  loadError.value = ''
  try {
    users.value = await api.users()
  } catch (e) {
    loadError.value = errMsg(e)
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  void load(true)
})

// ---------- статистика ----------
const stats = computed(() => {
  const of = (pred: (u: User) => boolean) => users.value.filter(pred)
  const applicants = of((u) => u.role === 'applicant')
  const mentors = of((u) => u.role === 'mentor')
  const admins = of((u) => u.role === 'admin' || u.role === 'super_admin')
  const sub = (list: User[]) => `Активных: ${list.filter((u) => u.isActive).length}`
  return [
    { key: 'applicants', icon: 'grad', label: 'Абитуриенты', value: String(applicants.length), sub: sub(applicants) },
    { key: 'mentors', icon: 'users', label: 'Менторы', value: String(mentors.length), sub: sub(mentors) },
    { key: 'admins', icon: 'star', label: 'Админы', value: String(admins.length), sub: sub(admins) },
  ]
})

// ---------- фильтры ----------
const roleTab = ref('all')
const search = ref('')
const showInactive = ref(false)

const filtered = computed<User[]>(() => {
  const q = search.value.trim().toLowerCase()
  return users.value.filter((u) => {
    if (!showInactive.value && !u.isActive) return false
    if (roleTab.value === 'admin') {
      if (u.role !== 'admin' && u.role !== 'super_admin') return false
    } else if (roleTab.value !== 'all' && u.role !== roleTab.value) {
      return false
    }
    if (q && !`${u.firstName} ${u.lastName} ${u.email}`.toLowerCase().includes(q)) return false
    return true
  })
})

// ---------- приглашение ----------
const inviteOpen = ref(false)
const inviteBusy = ref(false)
const inviteError = ref('')
const invite = reactive({
  firstName: '',
  lastName: '',
  email: '',
  password: '',
  role: 'applicant' as Role,
  phone: '',
})

const inviteRoleOptions = computed(() => {
  const opts = [
    { value: 'applicant', label: 'Студент' },
    { value: 'mentor', label: 'Ментор' },
  ]
  if (isSuperAdmin.value) opts.push({ value: 'admin', label: 'Админ' })
  return opts
})

const canInvite = computed(
  () =>
    invite.firstName.trim().length > 0 &&
    invite.lastName.trim().length > 0 &&
    /\S+@\S+\.\S+/.test(invite.email.trim()) &&
    invite.password.length >= 6,
)

function openInvite(): void {
  invite.firstName = ''
  invite.lastName = ''
  invite.email = ''
  invite.password = ''
  invite.role = 'applicant'
  invite.phone = ''
  inviteError.value = ''
  inviteOpen.value = true
}

async function submitInvite(): Promise<void> {
  if (!canInvite.value || inviteBusy.value) return
  inviteBusy.value = true
  inviteError.value = ''
  try {
    await api.createUser({
      email: invite.email.trim(),
      password: invite.password,
      role: invite.role,
      firstName: invite.firstName.trim(),
      lastName: invite.lastName.trim(),
      phone: invite.phone.trim() || undefined,
    })
    inviteOpen.value = false
    await load()
  } catch (e) {
    inviteError.value = errMsg(e)
  } finally {
    inviteBusy.value = false
  }
}

// ---------- редактирование ----------
const editOpen = ref(false)
const editBusy = ref(false)
const editError = ref('')
const editTarget = ref<User | null>(null)
const editForm = reactive({ firstName: '', lastName: '', phone: '', role: 'applicant' as Role })

const editRoleOptions = [
  { value: 'applicant', label: 'Студент' },
  { value: 'mentor', label: 'Ментор' },
  { value: 'admin', label: 'Админ' },
]

// Роль меняет только супер-админ; роль супер-админа не трогаем.
const canEditRole = computed(() => isSuperAdmin.value && editTarget.value?.role !== 'super_admin')
const canSaveEdit = computed(
  () => editForm.firstName.trim().length > 0 && editForm.lastName.trim().length > 0,
)

function openEdit(u: User): void {
  editTarget.value = u
  editForm.firstName = u.firstName
  editForm.lastName = u.lastName
  editForm.phone = u.phone
  editForm.role = u.role
  editError.value = ''
  editOpen.value = true
}

async function submitEdit(): Promise<void> {
  if (!editTarget.value || !canSaveEdit.value || editBusy.value) return
  editBusy.value = true
  editError.value = ''
  try {
    const data: { firstName: string; lastName: string; phone: string; role?: string } = {
      firstName: editForm.firstName.trim(),
      lastName: editForm.lastName.trim(),
      phone: editForm.phone.trim(),
    }
    if (canEditRole.value) data.role = editForm.role
    await api.updateUser(editTarget.value.id, data)
    editOpen.value = false
    await load()
  } catch (e) {
    editError.value = errMsg(e)
  } finally {
    editBusy.value = false
  }
}

// ---------- назначение ментора ----------
const assignOpen = ref(false)
const assignBusy = ref(false)
const assignError = ref('')
const assignTarget = ref<User | null>(null)
const assignMentorId = ref('')

const mentorOptions = computed(() =>
  users.value
    .filter((u) => u.role === 'mentor' && u.isActive)
    .map((u) => ({ value: u.id, label: fullName(u) })),
)

function openAssign(u: User): void {
  assignTarget.value = u
  assignMentorId.value = ''
  assignError.value = ''
  assignOpen.value = true
}

async function submitAssign(): Promise<void> {
  if (!assignTarget.value || !assignMentorId.value || assignBusy.value) return
  assignBusy.value = true
  assignError.value = ''
  try {
    await api.assignMentor(assignTarget.value.id, assignMentorId.value)
    assignOpen.value = false
    await load()
  } catch (e) {
    assignError.value = errMsg(e)
  } finally {
    assignBusy.value = false
  }
}

// ---------- активация / деактивация ----------
const confirmId = ref<string | null>(null) // инлайн-подтверждение деактивации
const busyId = ref<string | null>(null)

async function setActive(u: User, isActive: boolean): Promise<void> {
  if (busyId.value) return
  busyId.value = u.id
  actionError.value = ''
  try {
    await api.updateUser(u.id, { isActive })
    confirmId.value = null
    await load()
  } catch (e) {
    actionError.value = errMsg(e)
  } finally {
    busyId.value = null
  }
}
</script>

<template>
  <div class="fade-in">
    <!-- Заголовок -->
    <div class="mb-7 flex flex-wrap items-end justify-between gap-5">
      <div>
        <div class="mb-2 font-display text-[11px] uppercase tracking-[.24em] text-accent">Управление</div>
        <h2 class="font-display text-3xl font-black">Пользователи</h2>
        <p class="mt-2 max-w-[440px] text-sm text-muted">
          Приглашайте пользователей, назначайте менторов абитуриентам и управляйте доступами.
        </p>
      </div>
      <AppButton @click="openInvite">
        <AppIcon name="plus" :size="16" :stroke-width="2.4" />
        Пригласить пользователя
      </AppButton>
    </div>

    <!-- Ошибка действия -->
    <div
      v-if="actionError"
      class="fade-in mb-4 flex items-center gap-3 rounded-card border border-danger/50 bg-danger/10 px-5 py-3.5"
    >
      <AppIcon name="x" :size="16" class="flex-none text-danger" />
      <span class="min-w-0 text-sm text-danger">{{ actionError }}</span>
      <button class="ml-auto flex-none text-[11px] font-bold text-danger underline" @click="actionError = ''">
        Скрыть
      </button>
    </div>

    <!-- Загрузка -->
    <div v-if="loading">
      <div class="mb-6 grid grid-cols-1 gap-3.5 sm:grid-cols-3">
        <div v-for="i in 3" :key="i" class="h-[122px] animate-pulse rounded-card border border-line bg-panel" />
      </div>
      <div class="h-96 animate-pulse rounded-card border border-line bg-panel" />
    </div>

    <!-- Ошибка загрузки -->
    <div
      v-else-if="loadError"
      class="fade-in flex flex-wrap items-center gap-3 rounded-card border border-danger/50 bg-danger/10 px-5 py-4"
    >
      <AppIcon name="x" :size="18" class="flex-none text-danger" />
      <div class="min-w-0 text-sm text-danger">
        <b class="font-bold">Не удалось загрузить пользователей.</b>
        <span class="text-danger/80"> {{ loadError }}</span>
      </div>
      <AppButton variant="danger" size="sm" class="ml-auto" @click="load(true)">Повторить</AppButton>
    </div>

    <template v-else>
      <!-- Статистика -->
      <div class="mb-6 grid grid-cols-1 gap-3.5 sm:grid-cols-3">
        <StatCard v-for="s in stats" :key="s.key" :icon="s.icon" :label="s.label" :value="s.value" :sub="s.sub" />
      </div>

      <!-- Фильтры -->
      <div class="mb-4 flex flex-wrap items-center gap-3">
        <div class="max-w-full overflow-x-auto">
          <SegmentedTabs v-model="roleTab" :tabs="ROLE_TABS" />
        </div>
        <div class="min-w-[200px] flex-1 sm:max-w-xs">
          <AppInput v-model="search" placeholder="Поиск по имени или email" />
        </div>
        <button
          class="inline-flex items-center gap-2 rounded-full border px-3.5 py-2 text-[11.5px] font-bold transition"
          :class="showInactive
            ? 'border-accent bg-accent/10 text-accent'
            : 'border-line bg-panel text-muted hover:border-accent-dim hover:text-ink'"
          :aria-pressed="showInactive"
          @click="showInactive = !showInactive"
        >
          <span
            class="grid h-3.5 w-3.5 flex-none place-items-center rounded border"
            :class="showInactive ? 'border-accent bg-accent' : 'border-muted2'"
          >
            <AppIcon v-if="showInactive" name="check" :size="10" :stroke-width="3.5" class="text-black" />
          </span>
          Показывать деактивированных
        </button>
      </div>

      <!-- Пустое состояние -->
      <div v-if="filtered.length === 0" class="rounded-card border border-line bg-panel">
        <EmptyState
          icon="users"
          :title="users.length === 0 ? 'Пользователей пока нет' : 'Никого не нашли'"
          :sub="users.length === 0
            ? 'Пригласите первого пользователя — кнопка сверху справа'
            : 'Попробуйте изменить роль, сбросить поиск или включить деактивированных'"
        />
      </div>

      <template v-else>
        <div class="mb-3 text-[10px] uppercase tracking-[.18em] text-muted2">
          Показано {{ filtered.length }} из {{ users.length }}
        </div>

        <!-- Таблица (desktop) -->
        <div class="hidden overflow-hidden rounded-card border border-line bg-panel md:block">
          <div class="overflow-x-auto">
            <table class="w-full text-left">
              <thead>
                <tr class="border-b border-line text-[10px] uppercase tracking-[.18em] text-muted2">
                  <th class="px-5 py-3.5 font-bold">Пользователь</th>
                  <th class="px-4 py-3.5 font-bold">Роль</th>
                  <th class="px-4 py-3.5 font-bold">Статус</th>
                  <th class="px-4 py-3.5 font-bold">Добавлен</th>
                  <th class="px-5 py-3.5 text-right font-bold">Действия</th>
                </tr>
              </thead>
              <tbody>
                <tr
                  v-for="u in filtered"
                  :key="u.id"
                  class="border-b border-line transition last:border-b-0 hover:bg-panel2/60"
                >
                  <td class="px-5 py-3.5">
                    <div class="flex items-center gap-3" :class="u.isActive ? '' : 'opacity-60'">
                      <Avatar :name="fullName(u)" :color="u.avatarColor" :size="34" />
                      <div class="min-w-0">
                        <b class="block truncate text-[13.5px] font-bold">
                          {{ fullName(u) }}
                          <span v-if="u.id === auth.user?.id" class="font-semibold text-muted2">(вы)</span>
                        </b>
                        <small class="block truncate text-[11.5px] text-muted">{{ u.email }}</small>
                      </div>
                    </div>
                  </td>
                  <td class="px-4 py-3.5">
                    <span class="whitespace-nowrap rounded-full px-3 py-1 text-[11px] font-bold" :class="ROLE_CHIP[u.role]">
                      {{ ROLE_LABELS[u.role] }}
                    </span>
                  </td>
                  <td class="px-4 py-3.5">
                    <span
                      class="inline-flex items-center gap-1.5 whitespace-nowrap text-xs font-bold"
                      :class="u.isActive ? 'text-good' : 'text-muted2'"
                    >
                      <span class="h-1.5 w-1.5 flex-none rounded-full" :class="u.isActive ? 'bg-good' : 'bg-muted2'" />
                      {{ u.isActive ? 'Активен' : 'Деактивирован' }}
                    </span>
                  </td>
                  <td class="whitespace-nowrap px-4 py-3.5 text-xs text-muted">{{ fmtDate(u.createdAt) }}</td>
                  <td class="px-5 py-3.5">
                    <!-- инлайн-подтверждение деактивации -->
                    <div v-if="confirmId === u.id" class="flex items-center justify-end gap-2">
                      <span class="whitespace-nowrap text-[11px] font-bold text-danger">Деактивировать?</span>
                      <button
                        class="rounded-lg bg-danger px-2.5 py-1.5 text-[11px] font-extrabold text-black transition hover:-translate-y-px disabled:opacity-50"
                        :disabled="busyId === u.id"
                        @click="setActive(u, false)"
                      >
                        Да
                      </button>
                      <button
                        class="rounded-lg border border-line px-2.5 py-1.5 text-[11px] font-bold text-muted transition hover:text-ink"
                        :disabled="busyId === u.id"
                        @click="confirmId = null"
                      >
                        Отмена
                      </button>
                    </div>
                    <div v-else class="flex items-center justify-end gap-1.5">
                      <button
                        v-if="u.role === 'applicant'"
                        class="inline-flex h-8 items-center gap-1.5 rounded-lg border border-line bg-panel2 px-2.5 text-[11px] font-bold text-muted transition hover:border-accent-dim hover:text-ink"
                        title="Назначить ментора"
                        @click="openAssign(u)"
                      >
                        <AppIcon name="users" :size="13" />
                        Ментор
                      </button>
                      <button
                        class="grid h-8 w-8 place-items-center rounded-lg border border-line bg-panel2 text-muted transition hover:border-accent-dim hover:text-ink"
                        title="Редактировать"
                        @click="openEdit(u)"
                      >
                        <AppIcon name="edit" :size="14" />
                      </button>
                      <button
                        v-if="u.id !== auth.user?.id && u.isActive"
                        class="grid h-8 w-8 place-items-center rounded-lg border border-line bg-panel2 text-muted transition hover:border-danger/60 hover:text-danger disabled:opacity-50"
                        :disabled="busyId === u.id"
                        title="Деактивировать"
                        @click="confirmId = u.id"
                      >
                        <AppIcon name="x" :size="14" />
                      </button>
                      <button
                        v-else-if="u.id !== auth.user?.id"
                        class="grid h-8 w-8 place-items-center rounded-lg border border-line bg-panel2 text-muted transition hover:border-good/60 hover:text-good disabled:opacity-50"
                        :disabled="busyId === u.id"
                        title="Активировать"
                        @click="setActive(u, true)"
                      >
                        <AppIcon name="check" :size="14" />
                      </button>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <!-- Карточки (mobile) -->
        <div class="grid grid-cols-1 gap-3 md:hidden">
          <div
            v-for="u in filtered"
            :key="u.id"
            class="rounded-card border border-line bg-panel p-4 transition hover:border-accent-dim"
          >
            <div class="flex items-center gap-3" :class="u.isActive ? '' : 'opacity-60'">
              <Avatar :name="fullName(u)" :color="u.avatarColor" :size="38" />
              <div class="min-w-0 flex-1">
                <b class="block truncate text-[13.5px] font-bold">
                  {{ fullName(u) }}
                  <span v-if="u.id === auth.user?.id" class="font-semibold text-muted2">(вы)</span>
                </b>
                <small class="block truncate text-[11.5px] text-muted">{{ u.email }}</small>
              </div>
              <span class="flex-none whitespace-nowrap rounded-full px-3 py-1 text-[11px] font-bold" :class="ROLE_CHIP[u.role]">
                {{ ROLE_LABELS[u.role] }}
              </span>
            </div>

            <div class="mt-3 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs">
              <span class="inline-flex items-center gap-1.5 font-bold" :class="u.isActive ? 'text-good' : 'text-muted2'">
                <span class="h-1.5 w-1.5 flex-none rounded-full" :class="u.isActive ? 'bg-good' : 'bg-muted2'" />
                {{ u.isActive ? 'Активен' : 'Деактивирован' }}
              </span>
              <span class="text-muted2">Добавлен {{ fmtDate(u.createdAt) }}</span>
            </div>

            <div class="mt-3 border-t border-line pt-3">
              <div v-if="confirmId === u.id" class="flex items-center gap-2">
                <span class="text-[11px] font-bold text-danger">Деактивировать?</span>
                <button
                  class="ml-auto rounded-lg bg-danger px-3 py-1.5 text-[11px] font-extrabold text-black transition disabled:opacity-50"
                  :disabled="busyId === u.id"
                  @click="setActive(u, false)"
                >
                  Да
                </button>
                <button
                  class="rounded-lg border border-line px-3 py-1.5 text-[11px] font-bold text-muted transition hover:text-ink"
                  :disabled="busyId === u.id"
                  @click="confirmId = null"
                >
                  Отмена
                </button>
              </div>
              <div v-else class="flex items-center gap-1.5">
                <button
                  v-if="u.role === 'applicant'"
                  class="inline-flex h-8 items-center gap-1.5 rounded-lg border border-line bg-panel2 px-2.5 text-[11px] font-bold text-muted transition hover:border-accent-dim hover:text-ink"
                  title="Назначить ментора"
                  @click="openAssign(u)"
                >
                  <AppIcon name="users" :size="13" />
                  Ментор
                </button>
                <button
                  class="grid h-8 w-8 place-items-center rounded-lg border border-line bg-panel2 text-muted transition hover:border-accent-dim hover:text-ink"
                  title="Редактировать"
                  @click="openEdit(u)"
                >
                  <AppIcon name="edit" :size="14" />
                </button>
                <button
                  v-if="u.id !== auth.user?.id && u.isActive"
                  class="ml-auto grid h-8 w-8 place-items-center rounded-lg border border-line bg-panel2 text-muted transition hover:border-danger/60 hover:text-danger disabled:opacity-50"
                  :disabled="busyId === u.id"
                  title="Деактивировать"
                  @click="confirmId = u.id"
                >
                  <AppIcon name="x" :size="14" />
                </button>
                <button
                  v-else-if="u.id !== auth.user?.id"
                  class="ml-auto grid h-8 w-8 place-items-center rounded-lg border border-line bg-panel2 text-muted transition hover:border-good/60 hover:text-good disabled:opacity-50"
                  :disabled="busyId === u.id"
                  title="Активировать"
                  @click="setActive(u, true)"
                >
                  <AppIcon name="check" :size="14" />
                </button>
              </div>
            </div>
          </div>
        </div>
      </template>
    </template>

    <!-- Модалка: пригласить -->
    <AppModal v-model:open="inviteOpen" title="Пригласить пользователя">
      <div class="grid gap-4">
        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <AppInput v-model="invite.firstName" label="Имя" placeholder="Тина" required />
          <AppInput v-model="invite.lastName" label="Фамилия" placeholder="Ахметова" required />
        </div>
        <AppInput
          v-model="invite.email"
          label="Email"
          type="email"
          placeholder="name@example.com"
          autocomplete="off"
          required
        />
        <div>
          <AppInput
            v-model="invite.password"
            label="Пароль"
            type="password"
            placeholder="••••••••"
            autocomplete="new-password"
            required
          />
          <small class="mt-1.5 block text-[11px] text-muted2">Минимум 6 символов</small>
        </div>
        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <AppSelect v-model="invite.role" label="Роль" :options="inviteRoleOptions" />
          <AppInput v-model="invite.phone" label="Телефон" type="tel" placeholder="+7 700 000 00 00" />
        </div>
        <div v-if="inviteError" class="rounded-xl border border-danger/50 bg-danger/10 px-4 py-3 text-xs text-danger">
          {{ inviteError }}
        </div>
      </div>
      <template #footer>
        <AppButton variant="subtle" @click="inviteOpen = false">Отмена</AppButton>
        <AppButton :disabled="!canInvite || inviteBusy" @click="submitInvite">
          {{ inviteBusy ? 'Отправляем…' : 'Пригласить' }}
        </AppButton>
      </template>
    </AppModal>

    <!-- Модалка: редактировать -->
    <AppModal v-model:open="editOpen" title="Редактировать пользователя">
      <div v-if="editTarget" class="grid gap-4">
        <div class="flex items-center gap-3 rounded-xl border border-line bg-panel2 p-3.5">
          <Avatar :name="fullName(editTarget)" :color="editTarget.avatarColor" :size="34" />
          <div class="min-w-0">
            <b class="block truncate text-[13px] font-bold">{{ fullName(editTarget) }}</b>
            <small class="block truncate text-[11.5px] text-muted">{{ editTarget.email }}</small>
          </div>
          <span
            class="ml-auto flex-none whitespace-nowrap rounded-full px-3 py-1 text-[11px] font-bold"
            :class="ROLE_CHIP[editTarget.role]"
          >
            {{ ROLE_LABELS[editTarget.role] }}
          </span>
        </div>
        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <AppInput v-model="editForm.firstName" label="Имя" required />
          <AppInput v-model="editForm.lastName" label="Фамилия" required />
        </div>
        <AppInput v-model="editForm.phone" label="Телефон" type="tel" placeholder="+7 700 000 00 00" />
        <AppSelect v-if="canEditRole" v-model="editForm.role" label="Роль" :options="editRoleOptions" />
        <div v-if="editError" class="rounded-xl border border-danger/50 bg-danger/10 px-4 py-3 text-xs text-danger">
          {{ editError }}
        </div>
      </div>
      <template #footer>
        <AppButton variant="subtle" @click="editOpen = false">Отмена</AppButton>
        <AppButton :disabled="!canSaveEdit || editBusy" @click="submitEdit">
          {{ editBusy ? 'Сохраняем…' : 'Сохранить' }}
        </AppButton>
      </template>
    </AppModal>

    <!-- Модалка: назначить ментора -->
    <AppModal v-model:open="assignOpen" title="Назначить ментора">
      <div v-if="assignTarget" class="grid gap-4">
        <div class="flex items-center gap-3 rounded-xl border border-line bg-panel2 p-3.5">
          <Avatar :name="fullName(assignTarget)" :color="assignTarget.avatarColor" :size="34" />
          <div class="min-w-0">
            <b class="block truncate text-[13px] font-bold">{{ fullName(assignTarget) }}</b>
            <small class="block truncate text-[11.5px] text-muted">{{ assignTarget.email }}</small>
          </div>
          <span class="ml-auto flex-none whitespace-nowrap rounded-full border border-line bg-panel2 px-3 py-1 text-[11px] font-bold text-muted">
            Студент
          </span>
        </div>
        <AppSelect
          v-if="mentorOptions.length > 0"
          v-model="assignMentorId"
          label="Ментор"
          :options="mentorOptions"
          placeholder="Выберите ментора"
        />
        <div v-else class="rounded-xl border border-accent-dim bg-accent/5 px-4 py-3 text-xs text-muted">
          <b class="text-accent">Активных менторов пока нет.</b>
          Сначала пригласите ментора — он появится в этом списке.
        </div>
        <div v-if="assignError" class="rounded-xl border border-danger/50 bg-danger/10 px-4 py-3 text-xs text-danger">
          {{ assignError }}
        </div>
      </div>
      <template #footer>
        <AppButton variant="subtle" @click="assignOpen = false">Отмена</AppButton>
        <AppButton :disabled="!assignMentorId || assignBusy" @click="submitAssign">
          {{ assignBusy ? 'Назначаем…' : 'Назначить' }}
        </AppButton>
      </template>
    </AppModal>
  </div>
</template>
