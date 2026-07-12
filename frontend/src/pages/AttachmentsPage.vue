<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '../api'
import type { Attachment, AttachmentCategory, Credential, University } from '../api/types'
import AppButton from '../components/ui/AppButton.vue'
import AppIcon from '../components/ui/AppIcon.vue'
import AppInput from '../components/ui/AppInput.vue'
import AppModal from '../components/ui/AppModal.vue'
import AppSelect from '../components/ui/AppSelect.vue'
import EmptyState from '../components/ui/EmptyState.vue'
import SegmentedTabs from '../components/ui/SegmentedTabs.vue'
import { fmtSize } from '../utils/format'

const route = useRoute()

// Ментор/админ открывают страницу с ?ownerId=<id студента>
const ownerId = computed<string | undefined>(() => {
  const v = route.query.ownerId
  const raw = Array.isArray(v) ? v[0] : v
  return typeof raw === 'string' && raw ? raw : undefined
})

const TABS = [
  { key: 'files', label: 'Файлы и ссылки' },
  { key: 'creds', label: 'Учётные данные вузов' },
]
const tab = ref('files')

const CATEGORY_OPTIONS = [
  { value: 'essay', label: 'Эссе' },
  { value: 'passport', label: 'Паспорт' },
  { value: 'transcript', label: 'Транскрипт' },
  { value: 'motivation', label: 'Мотивационное' },
  { value: 'recommendation', label: 'Рекомендация' },
  { value: 'other', label: 'Другое' },
]

// Повторяющиеся стили кнопок-иконок
const ICON_BTN =
  'grid h-8 w-8 flex-none place-items-center rounded-lg border border-line bg-panel text-muted transition hover:border-accent-dim hover:text-ink disabled:cursor-not-allowed disabled:opacity-50'
const ICON_BTN_DANGER =
  'grid h-8 w-8 flex-none place-items-center rounded-lg border border-line bg-panel text-muted transition hover:border-danger/50 hover:text-danger disabled:cursor-not-allowed disabled:opacity-50'
const COPY_BTN =
  'grid h-6 w-6 flex-none place-items-center rounded-md text-muted2 transition hover:bg-panel hover:text-ink'
const ADD_BTN =
  'flex w-full items-center justify-center gap-2 rounded-[11px] border border-dashed border-line p-3 text-[12.5px] font-bold text-muted transition hover:border-accent hover:text-accent'

// --- данные ---
const attachments = ref<Attachment[]>([])
const credentials = ref<Credential[]>([])
const loading = ref(true)
const error = ref('')
const opError = ref('')

const files = computed(() => attachments.value.filter((a) => a.kind === 'file'))
const links = computed(() => attachments.value.filter((a) => a.kind === 'link'))

function errMsg(e: unknown, fallback: string): string {
  return e instanceof Error && e.message ? e.message : fallback
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    const [atts, creds] = await Promise.all([
      api.attachments(ownerId.value),
      api.credentials(ownerId.value),
    ])
    attachments.value = atts
    credentials.value = creds
  } catch (e) {
    error.value = errMsg(e, 'Не удалось загрузить вложения')
  } finally {
    loading.value = false
  }
}

onMounted(load)

function hostOf(url: string): string {
  try {
    return new URL(url).host
  } catch {
    return ''
  }
}

// --- скачивание / удаление ---
const confirmId = ref('')
const deletingId = ref('')

async function download(a: Attachment) {
  try {
    await api.downloadAttachment(a)
  } catch (e) {
    opError.value = errMsg(e, 'Не удалось скачать файл')
  }
}

async function removeAttachment(a: Attachment) {
  deletingId.value = a.id
  try {
    await api.deleteAttachment(a.id)
    attachments.value = attachments.value.filter((x) => x.id !== a.id)
  } catch (e) {
    opError.value = errMsg(e, 'Не удалось удалить вложение')
  } finally {
    deletingId.value = ''
    confirmId.value = ''
  }
}

async function removeCredential(c: Credential) {
  deletingId.value = c.id
  try {
    await api.deleteCredential(c.id)
    credentials.value = credentials.value.filter((x) => x.id !== c.id)
    delete revealed[c.id]
  } catch (e) {
    opError.value = errMsg(e, 'Не удалось удалить учётные данные')
  } finally {
    deletingId.value = ''
    confirmId.value = ''
  }
}

// --- загрузка документа ---
const fileInput = ref<HTMLInputElement | null>(null)
const uploadOpen = ref(false)
const uploadFile = ref<File | null>(null)
const uploadForm = reactive({ title: '', category: 'other' })
const uploadBusy = ref(false)
const uploadError = ref('')

function onFilePicked(e: Event) {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return
  uploadFile.value = file
  uploadForm.title = file.name
  uploadForm.category = 'other'
  uploadError.value = ''
  uploadOpen.value = true
}

async function submitUpload() {
  if (!uploadFile.value || !uploadForm.title.trim()) return
  uploadBusy.value = true
  uploadError.value = ''
  try {
    const created = await api.uploadAttachment(uploadFile.value, {
      title: uploadForm.title.trim(),
      category: uploadForm.category as AttachmentCategory,
      ownerId: ownerId.value,
    })
    attachments.value.unshift(created)
    uploadOpen.value = false
    uploadFile.value = null
  } catch (e) {
    uploadError.value = errMsg(e, 'Не удалось загрузить файл')
  } finally {
    uploadBusy.value = false
  }
}

// --- добавление ссылки ---
const linkOpen = ref(false)
const linkForm = reactive({ title: '', url: '' })
const linkBusy = ref(false)
const linkError = ref('')

function openLinkModal() {
  linkForm.title = ''
  linkForm.url = ''
  linkError.value = ''
  linkOpen.value = true
}

async function submitLink() {
  const title = linkForm.title.trim()
  let url = linkForm.url.trim()
  if (!title || !url) return
  if (!/^https?:\/\//i.test(url)) url = 'https://' + url
  linkBusy.value = true
  linkError.value = ''
  try {
    const created = await api.addLink({ title, url, ownerId: ownerId.value })
    attachments.value.unshift(created)
    linkOpen.value = false
  } catch (e) {
    linkError.value = errMsg(e, 'Не удалось добавить ссылку')
  } finally {
    linkBusy.value = false
  }
}

// --- пароли: показать / скопировать ---
const revealed = reactive<Record<string, string>>({})
const revealingId = ref('')
const copiedKey = ref('')
let copyTimer: number | undefined

async function toggleReveal(c: Credential) {
  if (revealed[c.id] !== undefined) {
    delete revealed[c.id]
    return
  }
  revealingId.value = c.id
  try {
    const { password } = await api.revealCredential(c.id)
    revealed[c.id] = password
  } catch (e) {
    opError.value = errMsg(e, 'Не удалось показать пароль')
  } finally {
    revealingId.value = ''
  }
}

async function copy(text: string, key: string) {
  try {
    await navigator.clipboard.writeText(text)
  } catch {
    const ta = document.createElement('textarea')
    ta.value = text
    document.body.appendChild(ta)
    ta.select()
    document.execCommand('copy')
    ta.remove()
  }
  copiedKey.value = key
  window.clearTimeout(copyTimer)
  copyTimer = window.setTimeout(() => {
    copiedKey.value = ''
  }, 1600)
}

// --- создание / редактирование учётных данных ---
const universities = ref<University[]>([])
const uniLoaded = ref(false)

async function ensureUniversities() {
  if (uniLoaded.value) return
  try {
    universities.value = await api.universities()
    uniLoaded.value = true
  } catch {
    /* справочник необязателен — селект останется с пунктом «Без университета» */
  }
}

const uniOptions = computed(() => [
  { value: '', label: 'Без университета' },
  ...universities.value.map((u) => ({ value: u.id, label: u.name })),
])

const credOpen = ref(false)
const credMode = ref<'create' | 'edit'>('create')
const credEditId = ref('')
const credForm = reactive({ universityId: '', portalName: '', login: '', password: '', notes: '' })
const credBusy = ref(false)
const credError = ref('')

const credValid = computed(() => {
  const base = credForm.portalName.trim() !== '' && credForm.login.trim() !== ''
  return credMode.value === 'create' ? base && credForm.password !== '' : base
})

function openCredCreate() {
  credMode.value = 'create'
  credEditId.value = ''
  credForm.universityId = ''
  credForm.portalName = ''
  credForm.login = ''
  credForm.password = ''
  credForm.notes = ''
  credError.value = ''
  credOpen.value = true
  void ensureUniversities()
}

function openCredEdit(c: Credential) {
  credMode.value = 'edit'
  credEditId.value = c.id
  credForm.universityId = c.universityId ?? ''
  credForm.portalName = c.portalName
  credForm.login = c.login
  credForm.password = ''
  credForm.notes = c.notes
  credError.value = ''
  credOpen.value = true
  void ensureUniversities()
}

async function submitCred() {
  if (!credValid.value) return
  credBusy.value = true
  credError.value = ''
  try {
    if (credMode.value === 'create') {
      const created = await api.createCredential({
        applicantId: ownerId.value,
        universityId: credForm.universityId || null,
        portalName: credForm.portalName.trim(),
        login: credForm.login.trim(),
        password: credForm.password,
        notes: credForm.notes.trim() || undefined,
      })
      credentials.value.unshift(created)
    } else {
      const data: Parameters<typeof api.updateCredential>[1] = {
        universityId: credForm.universityId || null,
        portalName: credForm.portalName.trim(),
        login: credForm.login.trim(),
        notes: credForm.notes.trim(),
      }
      if (credForm.password !== '') data.password = credForm.password
      const updated = await api.updateCredential(credEditId.value, data)
      credentials.value = credentials.value.map((c) => (c.id === updated.id ? updated : c))
      // пароль мог измениться — прячем ранее раскрытый
      delete revealed[updated.id]
    }
    credOpen.value = false
  } catch (e) {
    credError.value = errMsg(e, 'Не удалось сохранить учётные данные')
  } finally {
    credBusy.value = false
  }
}
</script>

<template>
  <div class="fade-in">
    <!-- Шапка -->
    <div class="mb-5">
      <div class="mb-2 font-display text-[11px] uppercase tracking-[.24em] text-accent">
        Документы и доступы
      </div>
      <div class="flex flex-wrap items-center gap-3">
        <h2 class="font-display text-3xl font-black">Вложения</h2>
        <span
          v-if="ownerId"
          class="inline-flex items-center gap-1.5 rounded-full border border-line bg-panel2 px-3 py-1 text-[11px] font-bold text-muted"
        >
          <AppIcon name="user" :size="12" class="text-accent" />
          Студент
        </span>
      </div>
      <p class="mt-2 max-w-[560px] text-[13px] text-muted">
        Загружай документы и сохраняй учётные данные университетов, чтобы ментор мог подавать
        документы за тебя.
      </p>
    </div>

    <SegmentedTabs v-model="tab" :tabs="TABS" class="mb-5" />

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

    <!-- Загрузка -->
    <div v-if="loading" class="grid grid-cols-1 gap-4 md:grid-cols-2">
      <div class="h-64 animate-pulse rounded-card border border-line bg-panel" />
      <div class="h-64 animate-pulse rounded-card border border-line bg-panel" />
    </div>

    <!-- Ошибка загрузки -->
    <div
      v-else-if="error"
      class="fade-in flex flex-wrap items-center gap-3 rounded-card border border-danger/50 bg-danger/10 px-5 py-4"
    >
      <div class="min-w-0 text-sm text-danger">
        <b class="font-bold">Не удалось загрузить вложения.</b>
        <span class="text-danger/80"> {{ error }}</span>
      </div>
      <AppButton variant="danger" size="sm" class="ml-auto" @click="load">Повторить</AppButton>
    </div>

    <template v-else>
      <!-- ===== Вкладка: файлы и ссылки ===== -->
      <div v-if="tab === 'files'" class="fade-in grid grid-cols-1 items-start gap-4 md:grid-cols-2">
        <!-- Документы -->
        <div class="rounded-card border border-line bg-panel p-5">
          <h4 class="mb-3.5 flex items-center gap-2 font-display text-sm font-extrabold">
            <AppIcon name="file" :size="16" class="text-accent" />
            Документы
          </h4>

          <EmptyState
            v-if="files.length === 0"
            icon="file"
            title="Документов пока нет"
            sub="Загрузи эссе, паспорт или транскрипт — ментор увидит их сразу"
          />
          <div
            v-for="f in files"
            :key="f.id"
            class="mb-2 flex items-center gap-3 rounded-[11px] border border-line p-3 transition hover:border-accent-dim"
          >
            <AppIcon name="file" :size="18" class="flex-none text-muted" />
            <div class="min-w-0 flex-1">
              <b class="block truncate text-[12.5px] font-bold">{{ f.title }}</b>
              <small class="text-[11px] text-muted2">{{ fmtSize(f.sizeBytes) || '—' }}</small>
            </div>
            <template v-if="confirmId === f.id">
              <span class="text-[11px] font-bold text-muted">Удалить?</span>
              <button
                class="rounded-lg border border-danger/50 px-2.5 py-1.5 text-[11px] font-bold text-danger transition hover:bg-danger/10 disabled:opacity-50"
                :disabled="deletingId === f.id"
                @click="removeAttachment(f)"
              >
                Да
              </button>
              <button
                class="rounded-lg border border-line px-2.5 py-1.5 text-[11px] font-bold text-muted transition hover:text-ink"
                @click="confirmId = ''"
              >
                Нет
              </button>
            </template>
            <template v-else>
              <button :class="ICON_BTN" title="Скачать" @click="download(f)">
                <AppIcon name="download" :size="15" />
              </button>
              <button :class="ICON_BTN_DANGER" title="Удалить" @click="confirmId = f.id">
                <AppIcon name="trash" :size="15" />
              </button>
            </template>
          </div>

          <button :class="ADD_BTN" @click="fileInput?.click()">
            <AppIcon name="plus" :size="14" />
            Добавить документ
          </button>
          <input ref="fileInput" type="file" class="hidden" @change="onFilePicked" />
        </div>

        <!-- Полезные ссылки -->
        <div class="rounded-card border border-line bg-panel p-5">
          <h4 class="mb-3.5 flex items-center gap-2 font-display text-sm font-extrabold">
            <AppIcon name="link" :size="16" class="text-accent" />
            Полезные ссылки
          </h4>

          <EmptyState
            v-if="links.length === 0"
            icon="link"
            title="Ссылок пока нет"
            sub="Добавь ссылки на Google Docs, портфолио и другие материалы"
          />
          <div
            v-for="l in links"
            :key="l.id"
            class="mb-2 flex items-center gap-3 rounded-[11px] border border-line p-3 transition hover:border-accent-dim"
          >
            <AppIcon name="link" :size="18" class="flex-none text-muted" />
            <div class="min-w-0 flex-1">
              <a
                :href="l.url"
                target="_blank"
                rel="noopener noreferrer"
                class="block truncate text-[12.5px] font-bold transition hover:text-accent"
              >
                {{ l.title }}
              </a>
              <small v-if="hostOf(l.url)" class="block truncate text-[11px] text-muted2">
                {{ hostOf(l.url) }}
              </small>
            </div>
            <template v-if="confirmId === l.id">
              <span class="text-[11px] font-bold text-muted">Удалить?</span>
              <button
                class="rounded-lg border border-danger/50 px-2.5 py-1.5 text-[11px] font-bold text-danger transition hover:bg-danger/10 disabled:opacity-50"
                :disabled="deletingId === l.id"
                @click="removeAttachment(l)"
              >
                Да
              </button>
              <button
                class="rounded-lg border border-line px-2.5 py-1.5 text-[11px] font-bold text-muted transition hover:text-ink"
                @click="confirmId = ''"
              >
                Нет
              </button>
            </template>
            <button v-else :class="ICON_BTN_DANGER" title="Удалить" @click="confirmId = l.id">
              <AppIcon name="trash" :size="15" />
            </button>
          </div>

          <button :class="ADD_BTN" @click="openLinkModal">
            <AppIcon name="plus" :size="14" />
            Добавить ссылку
          </button>
        </div>
      </div>

      <!-- ===== Вкладка: учётные данные вузов ===== -->
      <div v-else class="fade-in">
        <div
          class="mb-5 flex gap-2.5 rounded-xl border border-accent-dim bg-accent/5 px-4 py-3.5 text-[12.5px] text-muted"
        >
          <AppIcon name="lock" :size="16" class="mt-px flex-none text-accent" />
          <div>
            <b class="text-accent">Данные шифруются в базе (pgcrypto).</b>
            Доступ — только у тебя и назначенного ментора.
          </div>
        </div>

        <EmptyState
          v-if="credentials.length === 0"
          icon="lock"
          title="Учётных данных пока нет"
          sub="Сохрани логины от порталов вузов, чтобы ментор мог подавать документы за тебя"
        />
        <div v-else class="grid grid-cols-1 items-start gap-3 md:grid-cols-2">
          <div
            v-for="c in credentials"
            :key="c.id"
            class="rounded-[11px] border border-line bg-panel2 p-4 transition hover:border-accent-dim"
          >
            <div class="mb-2 flex items-start gap-2.5">
              <div class="min-w-0 flex-1">
                <b class="block truncate text-[13px] font-bold">{{ c.portalName }}</b>
                <small v-if="c.universityName" class="block truncate text-[11px] text-muted">
                  {{ c.universityName }}
                </small>
              </div>
              <span class="flex flex-none items-center gap-1 pt-0.5 text-[10px] text-accent-dim">
                <AppIcon name="lock" :size="12" />
                доступ у ментора
              </span>
            </div>

            <div class="flex items-center justify-between gap-3 py-1 text-xs">
              <span class="flex-none text-muted">Логин</span>
              <span class="flex min-w-0 items-center gap-1.5">
                <span class="truncate font-mono text-ink">{{ c.login }}</span>
                <button
                  :class="COPY_BTN"
                  title="Скопировать логин"
                  @click="copy(c.login, 'login-' + c.id)"
                >
                  <AppIcon
                    v-if="copiedKey === 'login-' + c.id"
                    name="check"
                    :size="13"
                    class="text-good"
                  />
                  <svg
                    v-else
                    width="13"
                    height="13"
                    viewBox="0 0 24 24"
                    fill="none"
                    stroke="currentColor"
                    stroke-width="1.9"
                    stroke-linecap="round"
                    stroke-linejoin="round"
                    aria-hidden="true"
                  >
                    <rect x="9" y="9" width="13" height="13" rx="2" />
                    <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1" />
                  </svg>
                </button>
              </span>
            </div>

            <div class="flex items-center justify-between gap-3 py-1 text-xs">
              <span class="flex-none text-muted">Пароль</span>
              <span class="flex min-w-0 items-center gap-1.5">
                <span class="truncate font-mono text-ink">
                  {{ revealed[c.id] ?? '••••••••' }}
                </span>
                <button
                  v-if="revealed[c.id] !== undefined"
                  :class="COPY_BTN"
                  title="Скопировать пароль"
                  @click="copy(revealed[c.id], 'pass-' + c.id)"
                >
                  <AppIcon
                    v-if="copiedKey === 'pass-' + c.id"
                    name="check"
                    :size="13"
                    class="text-good"
                  />
                  <svg
                    v-else
                    width="13"
                    height="13"
                    viewBox="0 0 24 24"
                    fill="none"
                    stroke="currentColor"
                    stroke-width="1.9"
                    stroke-linecap="round"
                    stroke-linejoin="round"
                    aria-hidden="true"
                  >
                    <rect x="9" y="9" width="13" height="13" rx="2" />
                    <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1" />
                  </svg>
                </button>
                <button
                  :class="COPY_BTN"
                  :title="revealed[c.id] !== undefined ? 'Скрыть пароль' : 'Показать пароль'"
                  :disabled="revealingId === c.id"
                  @click="toggleReveal(c)"
                >
                  <AppIcon
                    :name="revealed[c.id] !== undefined ? 'eyeOff' : 'eye'"
                    :size="14"
                  />
                </button>
              </span>
            </div>

            <p v-if="c.notes" class="mt-1.5 text-[11px] leading-relaxed text-muted2">
              {{ c.notes }}
            </p>

            <div class="mt-3 flex items-center justify-end gap-1.5 border-t border-line pt-3">
              <template v-if="confirmId === c.id">
                <span class="text-[11px] font-bold text-muted">Удалить?</span>
                <button
                  class="rounded-lg border border-danger/50 px-2.5 py-1.5 text-[11px] font-bold text-danger transition hover:bg-danger/10 disabled:opacity-50"
                  :disabled="deletingId === c.id"
                  @click="removeCredential(c)"
                >
                  Да
                </button>
                <button
                  class="rounded-lg border border-line px-2.5 py-1.5 text-[11px] font-bold text-muted transition hover:text-ink"
                  @click="confirmId = ''"
                >
                  Нет
                </button>
              </template>
              <template v-else>
                <button :class="ICON_BTN" title="Изменить" @click="openCredEdit(c)">
                  <AppIcon name="edit" :size="14" />
                </button>
                <button :class="ICON_BTN_DANGER" title="Удалить" @click="confirmId = c.id">
                  <AppIcon name="trash" :size="14" />
                </button>
              </template>
            </div>
          </div>
        </div>

        <button :class="[ADD_BTN, 'mt-3']" @click="openCredCreate">
          <AppIcon name="plus" :size="14" />
          Добавить учётные данные вуза
        </button>
      </div>
    </template>

    <!-- ===== Модалка: загрузка документа ===== -->
    <AppModal v-model:open="uploadOpen" title="Новый документ">
      <div class="space-y-4">
        <div class="flex items-center gap-3 rounded-xl border border-line bg-panel2 px-4 py-3">
          <AppIcon name="file" :size="18" class="flex-none text-accent" />
          <div class="min-w-0">
            <b class="block truncate text-[12.5px] font-bold">{{ uploadFile?.name }}</b>
            <small class="text-[11px] text-muted2">
              {{ uploadFile ? fmtSize(uploadFile.size) || '—' : '' }}
            </small>
          </div>
        </div>
        <AppInput v-model="uploadForm.title" label="Название" placeholder="Название документа" />
        <AppSelect v-model="uploadForm.category" label="Категория" :options="CATEGORY_OPTIONS" />
        <p
          v-if="uploadError"
          class="rounded-lg border border-danger/50 bg-danger/10 px-3.5 py-2.5 text-xs text-danger"
        >
          {{ uploadError }}
        </p>
      </div>
      <template #footer>
        <AppButton variant="subtle" @click="uploadOpen = false">Отмена</AppButton>
        <AppButton :disabled="uploadBusy || !uploadForm.title.trim()" @click="submitUpload">
          {{ uploadBusy ? 'Загрузка…' : 'Загрузить' }}
        </AppButton>
      </template>
    </AppModal>

    <!-- ===== Модалка: добавление ссылки ===== -->
    <AppModal v-model:open="linkOpen" title="Новая ссылка">
      <div class="space-y-4">
        <AppInput
          v-model="linkForm.title"
          label="Название"
          placeholder="Например, портфолио на Behance"
        />
        <AppInput v-model="linkForm.url" label="Ссылка" placeholder="https://…" />
        <p
          v-if="linkError"
          class="rounded-lg border border-danger/50 bg-danger/10 px-3.5 py-2.5 text-xs text-danger"
        >
          {{ linkError }}
        </p>
      </div>
      <template #footer>
        <AppButton variant="subtle" @click="linkOpen = false">Отмена</AppButton>
        <AppButton
          :disabled="linkBusy || !linkForm.title.trim() || !linkForm.url.trim()"
          @click="submitLink"
        >
          {{ linkBusy ? 'Сохранение…' : 'Добавить' }}
        </AppButton>
      </template>
    </AppModal>

    <!-- ===== Модалка: учётные данные вуза ===== -->
    <AppModal
      v-model:open="credOpen"
      :title="credMode === 'create' ? 'Учётные данные вуза' : 'Изменить учётные данные'"
    >
      <div class="space-y-4">
        <AppSelect v-model="credForm.universityId" label="Университет" :options="uniOptions" />
        <AppInput
          v-model="credForm.portalName"
          label="Портал"
          placeholder="Например, CSC Scholarship Portal"
        />
        <AppInput v-model="credForm.login" label="Логин" placeholder="Логин или email" />
        <AppInput
          v-model="credForm.password"
          label="Пароль"
          type="password"
          autocomplete="new-password"
          :placeholder="credMode === 'edit' ? 'Оставь пустым, чтобы не менять' : 'Пароль от портала'"
        />
        <AppInput
          v-model="credForm.notes"
          label="Заметки"
          placeholder="Например, ответ на секретный вопрос"
        />
        <p
          v-if="credError"
          class="rounded-lg border border-danger/50 bg-danger/10 px-3.5 py-2.5 text-xs text-danger"
        >
          {{ credError }}
        </p>
      </div>
      <template #footer>
        <AppButton variant="subtle" @click="credOpen = false">Отмена</AppButton>
        <AppButton :disabled="credBusy || !credValid" @click="submitCred">
          {{ credBusy ? 'Сохранение…' : 'Сохранить' }}
        </AppButton>
      </template>
    </AppModal>
  </div>
</template>
