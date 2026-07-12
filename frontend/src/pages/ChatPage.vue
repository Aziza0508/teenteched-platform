<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { api } from '../api'
import type { Contact, Conversation, Role } from '../api/types'
import { ROLE_TITLES, useAuthStore } from '../stores/auth'
import { useChatStore } from '../stores/chat'
import AppButton from '../components/ui/AppButton.vue'
import AppIcon from '../components/ui/AppIcon.vue'
import AppInput from '../components/ui/AppInput.vue'
import AppModal from '../components/ui/AppModal.vue'
import Avatar from '../components/ui/Avatar.vue'
import EmptyState from '../components/ui/EmptyState.vue'
import SegmentedTabs from '../components/ui/SegmentedTabs.vue'
import { fmtRelative, fmtTime } from '../utils/format'

const auth = useAuthStore()
const chat = useChatStore()

const loading = ref(true)
const error = ref('')

// --- отображение диалогов ---

const ROLE_LOWER: Record<Role, string> = {
  super_admin: 'супер-админ',
  admin: 'админ',
  mentor: 'ментор',
  applicant: 'студент',
}

function otherMember(c: Conversation) {
  return c.members.find((m) => m.id !== auth.user?.id) ?? c.members[0] ?? null
}

function convName(c: Conversation): string {
  if (c.type === 'group') return c.title || 'Группа'
  return otherMember(c)?.name ?? c.title ?? 'Диалог'
}

function convColor(c: Conversation): string {
  if (c.type === 'group') return '#FFD400'
  return otherMember(c)?.avatarColor ?? '#FFD400'
}

function pluralMembers(n: number): string {
  const m10 = n % 10
  const m100 = n % 100
  if (m10 === 1 && m100 !== 11) return `${n} участник`
  if (m10 >= 2 && m10 <= 4 && (m100 < 12 || m100 > 14)) return `${n} участника`
  return `${n} участников`
}

function convSubtitle(c: Conversation): string {
  if (c.type === 'group') return pluralMembers(c.members.length)
  const other = otherMember(c)
  return other ? ROLE_LOWER[other.role] : ''
}

function preview(c: Conversation): string {
  if (!c.lastMessage) return 'Нет сообщений'
  return `${c.lastMessage.senderName}: ${c.lastMessage.body}`
}

function isMine(senderId: string): boolean {
  return senderId === auth.user?.id
}

const activeConv = computed(() => chat.active)

// --- открытие / отправка ---

function openConv(id: string) {
  error.value = ''
  void chat.open(id).catch((e: unknown) => {
    error.value = e instanceof Error ? e.message : 'Не удалось открыть диалог'
  })
}

function backToList() {
  chat.activeId = null
}

const draft = ref('')
const sending = ref(false)
const sendError = ref('')

async function sendCurrent() {
  const body = draft.value.trim()
  if (!body || sending.value || !chat.activeId) return
  sending.value = true
  sendError.value = ''
  try {
    await chat.send(body)
    draft.value = ''
  } catch (e) {
    sendError.value = e instanceof Error ? e.message : 'Сообщение не отправлено'
  } finally {
    sending.value = false
  }
}

// --- автоскролл ленты ---

const msgsEl = ref<HTMLElement | null>(null)

watch(
  () => [chat.activeId, chat.activeMessages.length] as const,
  async () => {
    await nextTick()
    const el = msgsEl.value
    if (el) el.scrollTop = el.scrollHeight
  },
)

// --- новый чат ---

const newChatOpen = ref(false)
const newChatTab = ref('direct')
const NEW_CHAT_TABS = [
  { key: 'direct', label: 'Личный' },
  { key: 'group', label: 'Группа' },
]

const contacts = ref<Contact[]>([])
const contactsLoaded = ref(false)
const contactsLoading = ref(false)
const contactsError = ref('')

const creating = ref(false)
const modalError = ref('')
const groupTitle = ref('')
const selectedIds = ref<string[]>([])

const canCreateGroup = computed(
  () => groupTitle.value.trim().length > 0 && selectedIds.value.length > 0,
)

async function loadContacts() {
  contactsLoading.value = true
  contactsError.value = ''
  try {
    contacts.value = await api.contacts()
    contactsLoaded.value = true
  } catch (e) {
    contactsError.value = e instanceof Error ? e.message : 'Не удалось загрузить контакты'
  } finally {
    contactsLoading.value = false
  }
}

function openNewChat() {
  newChatTab.value = 'direct'
  groupTitle.value = ''
  selectedIds.value = []
  modalError.value = ''
  newChatOpen.value = true
  if (!contactsLoaded.value && !contactsLoading.value) void loadContacts()
}

async function pickDirect(userId: string) {
  if (creating.value) return
  creating.value = true
  modalError.value = ''
  try {
    await chat.startDirect(userId)
    newChatOpen.value = false
  } catch (e) {
    modalError.value = e instanceof Error ? e.message : 'Не удалось создать чат'
  } finally {
    creating.value = false
  }
}

function toggleMember(id: string) {
  const i = selectedIds.value.indexOf(id)
  if (i >= 0) selectedIds.value.splice(i, 1)
  else selectedIds.value.push(id)
}

async function createGroup() {
  if (!canCreateGroup.value || creating.value) return
  creating.value = true
  modalError.value = ''
  try {
    const conv = await api.createConversation({
      type: 'group',
      memberIds: [...selectedIds.value],
      title: groupTitle.value.trim(),
    })
    await chat.load()
    await chat.open(conv.id)
    newChatOpen.value = false
  } catch (e) {
    modalError.value = e instanceof Error ? e.message : 'Не удалось создать группу'
  } finally {
    creating.value = false
  }
}

// --- загрузка ---

async function loadPage() {
  loading.value = true
  error.value = ''
  try {
    if (!chat.loaded) await chat.load()
    // на десктопе сразу открываем первый диалог; на мобильном оставляем список
    if (!chat.activeId && chat.conversations.length > 0 && window.innerWidth >= 768) {
      await chat.open(chat.conversations[0].id)
    }
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Не удалось загрузить чаты'
  } finally {
    loading.value = false
  }
}

onMounted(loadPage)

onUnmounted(() => {
  // сбрасываем активный диалог, чтобы входящие вне страницы чата считались непрочитанными
  chat.activeId = null
})
</script>

<template>
  <div class="fade-in">
    <!-- Заголовок -->
    <div class="mb-2 font-display text-[11px] uppercase tracking-[.24em] text-accent">Общение</div>
    <h2 class="mb-4 font-display text-3xl font-black">Чаты</h2>

    <!-- Плашка про Telegram -->
    <div class="mb-5 flex gap-2.5 rounded-xl border border-accent-dim bg-accent/[.06] px-4 py-3.5 text-[12.5px] text-muted">
      <AppIcon name="send" :size="16" :stroke-width="1.8" class="mt-px flex-none text-accent" />
      <div>
        <b class="text-accent">Синхронизация с Telegram.</b>
        Сообщения доставляются мгновенно; дублирование в Telegram-бота подключается на следующей фазе.
      </div>
    </div>

    <!-- Загрузка -->
    <div
      v-if="loading"
      class="h-[max(480px,calc(100vh-260px))] animate-pulse rounded-card border border-line bg-panel"
    />

    <!-- Ошибка -->
    <div
      v-else-if="error"
      class="fade-in flex flex-wrap items-center gap-3 rounded-card border border-danger/50 bg-danger/10 px-5 py-4"
    >
      <AppIcon name="x" :size="18" class="flex-none text-danger" />
      <div class="min-w-0 text-sm text-danger">
        <b class="font-bold">Не удалось загрузить чаты.</b>
        <span class="text-danger/80"> {{ error }}</span>
      </div>
      <AppButton variant="danger" size="sm" class="ml-auto" @click="loadPage">Повторить</AppButton>
    </div>

    <!-- Каркас чата -->
    <div
      v-else
      class="grid h-[max(480px,calc(100vh-260px))] grid-cols-1 overflow-hidden rounded-card border border-line bg-panel md:grid-cols-[280px_1fr]"
    >
      <!-- Список диалогов -->
      <div
        class="h-full min-h-0 flex-col border-line md:flex md:border-r"
        :class="chat.activeId ? 'hidden' : 'flex'"
      >
        <div class="flex flex-none items-center gap-2 border-b border-line px-4 py-3.5">
          <b class="font-display text-sm font-extrabold">Диалоги</b>
          <small
            v-if="chat.unreadTotal > 0"
            class="rounded-full border border-accent-dim px-2 py-0.5 text-[10px] font-bold text-accent"
          >
            {{ chat.unreadTotal }} новых
          </small>
          <button
            class="ml-auto flex flex-none items-center gap-1 rounded-full border border-line px-2.5 py-1 text-[10.5px] font-bold text-muted transition hover:border-accent-dim hover:text-accent"
            @click="openNewChat"
          >
            <AppIcon name="plus" :size="12" :stroke-width="2.4" />
            Новый чат
          </button>
        </div>

        <div class="min-h-0 flex-1 overflow-y-auto">
          <EmptyState
            v-if="chat.conversations.length === 0"
            icon="chat"
            title="Диалогов пока нет"
            sub="Начни общение — нажми «Новый чат»"
          />
          <button
            v-for="c in chat.conversations"
            :key="c.id"
            class="flex w-full items-start gap-3 border-b border-line px-4 py-3 text-left transition hover:bg-panel2"
            :class="c.id === chat.activeId ? 'bg-panel2 shadow-[inset_3px_0_0_#FFD400]' : ''"
            @click="openConv(c.id)"
          >
            <Avatar :name="convName(c)" :color="convColor(c)" :size="38" />
            <span class="min-w-0 flex-1">
              <span class="flex items-baseline justify-between gap-2">
                <b class="truncate text-[13px] font-bold">{{ convName(c) }}</b>
                <span class="flex-none text-[10px] text-muted2">{{ fmtRelative(c.lastMessage?.createdAt) }}</span>
              </span>
              <small class="mt-0.5 block truncate text-[11.5px] text-muted">{{ preview(c) }}</small>
            </span>
            <span
              v-if="c.unreadCount > 0"
              class="mt-1 grid h-4 min-w-[16px] flex-none place-items-center rounded-full bg-accent px-1.5 text-[10px] font-extrabold text-black"
            >
              {{ c.unreadCount }}
            </span>
          </button>
        </div>
      </div>

      <!-- Тред -->
      <div
        class="h-full min-h-0 flex-col md:flex"
        :class="chat.activeId ? 'flex' : 'hidden'"
      >
        <template v-if="activeConv">
          <!-- Шапка треда -->
          <div class="flex flex-none items-center gap-3 border-b border-line px-4 py-3 md:px-5">
            <button
              class="grid h-8 w-8 flex-none place-items-center rounded-lg border border-line text-muted transition hover:text-ink md:hidden"
              aria-label="К списку диалогов"
              @click="backToList"
            >
              <AppIcon name="arrowRight" :size="15" class="rotate-180" />
            </button>
            <Avatar :name="convName(activeConv)" :color="convColor(activeConv)" :size="34" />
            <div class="min-w-0">
              <b class="block truncate text-sm">{{ convName(activeConv) }}</b>
              <small class="block text-[11px] text-good">{{ convSubtitle(activeConv) }}</small>
            </div>
            <span
              class="ml-auto hidden flex-none items-center gap-1.5 rounded-full border px-2.5 py-1 text-[10px] font-bold sm:flex"
              style="color: #27a7e7; border-color: #1c4a63; background: #0e2430"
            >
              <AppIcon name="send" :size="12" :stroke-width="2" />
              привязка к Telegram скоро
            </span>
          </div>

          <!-- Лента сообщений -->
          <div
            ref="msgsEl"
            class="flex min-h-0 flex-1 flex-col gap-3 overflow-y-auto p-5"
            style="background: radial-gradient(circle at 30% 10%, #161616, #0e0e0e)"
          >
            <EmptyState
              v-if="chat.activeMessages.length === 0"
              icon="chat"
              title="Сообщений пока нет"
              sub="Напиши первым — сообщение доставится мгновенно"
              class="my-auto"
            />
            <div
              v-for="m in chat.activeMessages"
              :key="m.id"
              class="max-w-[74%] rounded-2xl px-[15px] py-[11px] text-[13.5px] leading-normal"
              :class="isMine(m.senderId)
                ? 'self-end rounded-br-[5px] bg-accent font-medium text-black'
                : 'self-start rounded-bl-[5px] border border-line bg-panel2'"
            >
              <b
                v-if="activeConv.type === 'group' && !isMine(m.senderId)"
                class="mb-0.5 block text-[10.5px] font-bold text-accent"
              >
                {{ m.senderName }}
              </b>
              <span class="whitespace-pre-wrap break-words">{{ m.body }}</span>
              <span class="mt-1 block text-[10px] opacity-60">{{ fmtTime(m.createdAt) }}</span>
            </div>
          </div>

          <!-- Инпут -->
          <div class="flex-none border-t border-line px-4 py-3.5">
            <div
              v-if="sendError"
              class="mb-2 rounded-lg border border-danger/50 bg-danger/10 px-3 py-1.5 text-[11.5px] text-danger"
            >
              {{ sendError }}
            </div>
            <div class="flex items-center gap-2.5">
              <input
                v-model="draft"
                placeholder="Написать сообщение…"
                class="min-w-0 flex-1 rounded-xl border border-line bg-panel2 px-4 py-3 text-[13.5px] text-ink placeholder-muted2 transition focus:border-accent-dim focus:outline-none"
                @keydown.enter.prevent="sendCurrent"
              />
              <button
                class="grid h-11 w-11 flex-none place-items-center rounded-xl bg-accent text-black transition hover:-translate-y-px disabled:cursor-not-allowed disabled:opacity-50"
                :disabled="!draft.trim() || sending"
                aria-label="Отправить"
                @click="sendCurrent"
              >
                <AppIcon name="send" :size="19" :stroke-width="2" />
              </button>
            </div>
          </div>
        </template>

        <div v-else class="grid h-full place-items-center">
          <EmptyState
            icon="chat"
            title="Выбери диалог"
            sub="Или начни новый — кнопка «Новый чат» слева"
          />
        </div>
      </div>
    </div>

    <!-- Модалка нового чата -->
    <AppModal v-model:open="newChatOpen" title="Новый чат">
      <SegmentedTabs v-model="newChatTab" :tabs="NEW_CHAT_TABS" class="mb-5" />

      <div
        v-if="modalError"
        class="mb-4 rounded-lg border border-danger/50 bg-danger/10 px-3 py-2 text-[12px] text-danger"
      >
        {{ modalError }}
      </div>

      <!-- Контакты: загрузка / ошибка -->
      <div v-if="contactsLoading" class="flex flex-col gap-1.5">
        <div v-for="i in 4" :key="i" class="h-[58px] animate-pulse rounded-xl border border-line bg-panel2" />
      </div>
      <div
        v-else-if="contactsError"
        class="flex flex-wrap items-center gap-3 rounded-xl border border-danger/50 bg-danger/10 px-4 py-3 text-[12.5px] text-danger"
      >
        <span class="min-w-0">{{ contactsError }}</span>
        <AppButton variant="danger" size="sm" class="ml-auto" @click="loadContacts">Повторить</AppButton>
      </div>
      <EmptyState
        v-else-if="contacts.length === 0"
        icon="users"
        title="Контактов пока нет"
        sub="Доступные собеседники появятся здесь"
      />

      <!-- Личный чат -->
      <div v-else-if="newChatTab === 'direct'" class="flex max-h-80 flex-col gap-1.5 overflow-y-auto">
        <button
          v-for="c in contacts"
          :key="c.id"
          class="flex items-center gap-3 rounded-xl border border-line p-3 text-left transition hover:border-accent-dim hover:bg-panel2 disabled:cursor-not-allowed disabled:opacity-50"
          :disabled="creating"
          @click="pickDirect(c.id)"
        >
          <Avatar :name="c.name" :color="c.avatarColor" :size="34" />
          <span class="min-w-0 flex-1">
            <b class="block truncate text-[13px] font-bold">{{ c.name }}</b>
            <small class="block text-[11px] text-muted">{{ ROLE_TITLES[c.role] }}</small>
          </span>
          <AppIcon name="arrowRight" :size="15" class="flex-none text-muted2" />
        </button>
      </div>

      <!-- Группа -->
      <div v-else>
        <AppInput v-model="groupTitle" label="Название группы" placeholder="Например: Китай 2026" />
        <div class="mb-1.5 mt-4 text-[11px] font-bold uppercase tracking-widest text-muted">Участники</div>
        <div class="flex max-h-64 flex-col gap-1.5 overflow-y-auto">
          <label
            v-for="c in contacts"
            :key="c.id"
            class="flex cursor-pointer items-center gap-3 rounded-xl border p-3 transition"
            :class="selectedIds.includes(c.id) ? 'border-accent-dim bg-accent/[.06]' : 'border-line hover:border-accent-dim'"
          >
            <input
              type="checkbox"
              class="sr-only"
              :checked="selectedIds.includes(c.id)"
              @change="toggleMember(c.id)"
            />
            <span
              class="grid h-[18px] w-[18px] flex-none place-items-center rounded-md border-2"
              :class="selectedIds.includes(c.id) ? 'border-accent bg-accent' : 'border-muted2'"
            >
              <AppIcon
                v-if="selectedIds.includes(c.id)"
                name="check"
                :size="11"
                :stroke-width="3.2"
                class="text-black"
              />
            </span>
            <Avatar :name="c.name" :color="c.avatarColor" :size="30" />
            <span class="min-w-0 flex-1">
              <b class="block truncate text-[13px] font-bold">{{ c.name }}</b>
              <small class="block text-[11px] text-muted">{{ ROLE_TITLES[c.role] }}</small>
            </span>
          </label>
        </div>
      </div>

      <template v-if="newChatTab === 'group'" #footer>
        <AppButton :disabled="!canCreateGroup || creating" @click="createGroup">
          {{ creating ? 'Создаём…' : 'Создать группу' }}
        </AppButton>
      </template>
    </AppModal>
  </div>
</template>
