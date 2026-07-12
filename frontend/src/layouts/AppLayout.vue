<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import { useChatStore } from '../stores/chat'
import { useNotificationsStore } from '../stores/notifications'
import AppIcon from '../components/ui/AppIcon.vue'
import Avatar from '../components/ui/Avatar.vue'
import { fmtRelative } from '../utils/format'

const auth = useAuthStore()
const chat = useChatStore()
const notifications = useNotificationsStore()
const route = useRoute()
const router = useRouter()

type NavItem = { icon: string; label: string; to: string }

const NAV: Record<string, { label: string; items: NavItem[] }> = {
  applicant: {
    label: 'Меню студента',
    items: [
      { icon: 'home', label: 'Главная', to: '/' },
      { icon: 'map', label: 'Roadmap', to: '/roadmap' },
      { icon: 'task', label: 'Задачи', to: '/tasks' },
      { icon: 'cal', label: 'Встречи', to: '/meetings' },
      { icon: 'file', label: 'Вложения', to: '/attachments' },
      { icon: 'chat', label: 'Чаты', to: '/chat' },
      { icon: 'globe', label: 'Университеты', to: '/universities' },
      { icon: 'user', label: 'Профиль', to: '/profile' },
    ],
  },
  mentor: {
    label: 'Меню ментора',
    items: [
      { icon: 'home', label: 'Главная', to: '/' },
      { icon: 'users', label: 'Мои студенты', to: '/students' },
      { icon: 'task', label: 'Задачи', to: '/tasks' },
      { icon: 'cal', label: 'Встречи', to: '/meetings' },
      { icon: 'chat', label: 'Чаты', to: '/chat' },
      { icon: 'globe', label: 'Университеты', to: '/universities' },
      { icon: 'user', label: 'Профиль', to: '/profile' },
    ],
  },
  admin: {
    label: 'Меню администратора',
    items: [
      { icon: 'home', label: 'Главная', to: '/' },
      { icon: 'users', label: 'Пользователи', to: '/admin/users' },
      { icon: 'map', label: 'Шаблоны roadmap', to: '/admin/templates' },
      { icon: 'grad', label: 'Roadmaps', to: '/roadmap' },
      { icon: 'cal', label: 'Встречи', to: '/meetings' },
      { icon: 'chat', label: 'Чаты', to: '/chat' },
      { icon: 'globe', label: 'Университеты', to: '/universities' },
      { icon: 'user', label: 'Профиль', to: '/profile' },
    ],
  },
}

const nav = computed(() => {
  const role = auth.role === 'super_admin' ? 'admin' : (auth.role ?? 'applicant')
  return NAV[role]
})

const crumb = computed(() => {
  const item = nav.value.items.find((i) => i.to === route.path)
  if (item) return item.label
  if (route.path.startsWith('/students')) return 'Мои студенты'
  if (route.path === '/notifications') return 'Уведомления'
  return 'TeenTechEd'
})

const bellOpen = ref(false)
const mobileNavOpen = ref(false)

function isActive(to: string) {
  if (to === '/') return route.path === '/'
  return route.path.startsWith(to)
}

async function openNotifications() {
  bellOpen.value = !bellOpen.value
  if (bellOpen.value && !notifications.loaded) await notifications.load()
}

function goNotification(link: string) {
  bellOpen.value = false
  router.push(link || '/notifications')
}

function logout() {
  auth.logout()
  router.push('/login')
}

onMounted(() => {
  // фоново подтягиваем счётчики для бейджей
  void chat.load()
  void notifications.load()
})
</script>

<template>
  <div class="grid min-h-screen md:grid-cols-[248px_1fr]">
    <!-- SIDEBAR -->
    <aside
      class="fixed inset-y-0 left-0 z-40 flex w-[248px] flex-col gap-1.5 border-r border-line bg-black px-4 py-5 transition-transform md:sticky md:top-0 md:h-screen md:translate-x-0"
      :class="mobileNavOpen ? 'translate-x-0' : '-translate-x-full'"
    >
      <div class="flex items-center gap-2.5 px-2 pb-5">
        <div class="grid h-9 w-9 flex-none place-items-center rounded-[10px] bg-accent">
          <AppIcon name="grad" :size="22" :stroke-width="2.2" class="text-black" />
        </div>
        <div>
          <h1 class="font-display text-base font-black tracking-wider">TEENTECHED</h1>
          <span class="mt-px block text-[10px] uppercase tracking-[.22em] text-muted">Education Hub</span>
        </div>
      </div>

      <div class="px-2.5 pb-1.5 pt-3 text-[10px] uppercase tracking-[.2em] text-muted2">
        {{ nav.label }}
      </div>

      <nav class="flex flex-col gap-1">
        <router-link
          v-for="item in nav.items"
          :key="item.to"
          :to="item.to"
          class="relative flex items-center gap-3 rounded-[11px] px-3 py-2.5 text-sm font-semibold transition"
          :class="isActive(item.to) ? 'bg-accent text-black' : 'text-muted hover:bg-panel hover:text-ink'"
          @click="mobileNavOpen = false"
        >
          <AppIcon :name="item.icon" :size="18" />
          {{ item.label }}
          <span
            v-if="item.to === '/chat' && chat.unreadTotal > 0"
            class="ml-auto rounded-full bg-black px-1.5 py-px text-[11px] font-extrabold text-accent"
          >
            {{ chat.unreadTotal }}
          </span>
        </router-link>
      </nav>

      <div class="mt-auto border-t border-line pt-3.5">
        <button
          class="flex w-full items-center gap-3 rounded-[11px] px-3 py-2.5 text-sm font-semibold text-muted transition hover:bg-panel hover:text-ink"
          @click="logout"
        >
          <AppIcon name="logout" :size="18" />
          Выйти
        </button>
      </div>
    </aside>

    <!-- затемнение под мобильным меню -->
    <div
      v-if="mobileNavOpen"
      class="fixed inset-0 z-30 bg-black/60 md:hidden"
      @click="mobileNavOpen = false"
    />

    <!-- MAIN -->
    <main class="min-w-0 pb-20">
      <div
        class="sticky top-0 z-20 flex items-center gap-4 border-b border-line bg-bg/80 px-5 py-4 backdrop-blur-md md:px-8"
      >
        <button
          class="grid h-9 w-9 place-items-center rounded-[11px] border border-line bg-panel md:hidden"
          aria-label="Меню"
          @click="mobileNavOpen = true"
        >
          <AppIcon name="map" :size="18" />
        </button>
        <div class="truncate text-xs tracking-wide text-muted2">
          TeenTechEd / <b class="text-ink">{{ crumb }}</b>
        </div>
        <div class="ml-auto flex items-center gap-3.5">
          <div class="relative">
            <button
              class="relative grid h-9 w-9 place-items-center rounded-[11px] border border-line bg-panel transition hover:border-accent-dim"
              aria-label="Уведомления"
              @click="openNotifications"
            >
              <span
                v-if="notifications.unreadCount > 0"
                class="absolute right-2 top-2 h-[7px] w-[7px] rounded-full border-2 border-panel bg-accent"
              />
              <AppIcon name="bell" :size="18" />
            </button>
            <div
              v-if="bellOpen"
              class="fade-in absolute right-0 top-11 z-30 w-80 overflow-hidden rounded-card border border-line bg-panel shadow-2xl"
            >
              <div class="flex items-center justify-between border-b border-line px-4 py-3">
                <b class="font-display text-[13px] font-extrabold">Уведомления</b>
                <button class="text-[11px] font-bold text-accent hover:underline" @click="notifications.markAllRead()">
                  Прочитать все
                </button>
              </div>
              <div class="max-h-80 overflow-y-auto">
                <div v-if="notifications.items.length === 0" class="px-4 py-6 text-center text-xs text-muted2">
                  Уведомлений пока нет
                </div>
                <button
                  v-for="n in notifications.items.slice(0, 8)"
                  :key="n.id"
                  class="block w-full border-b border-line px-4 py-3 text-left transition last:border-b-0 hover:bg-panel2"
                  @click="goNotification(n.link)"
                >
                  <div class="flex items-start gap-2.5">
                    <span
                      class="mt-1.5 h-2 w-2 flex-none rounded-full"
                      :class="n.isRead ? 'bg-line' : 'bg-accent'"
                    />
                    <div class="min-w-0">
                      <b class="block truncate text-[12.5px] font-bold">{{ n.title }}</b>
                      <span class="block truncate text-[11.5px] text-muted">{{ n.body }}</span>
                      <span class="text-[10px] text-muted2">{{ fmtRelative(n.createdAt) }}</span>
                    </div>
                  </div>
                </button>
              </div>
            </div>
          </div>
          <router-link
            to="/profile"
            class="flex items-center gap-2.5 rounded-full border border-line bg-panel py-1 pl-3 pr-1.5 transition hover:border-accent-dim"
          >
            <small class="hidden text-xs text-muted sm:block">{{ auth.roleTitle }}</small>
            <Avatar :name="auth.fullName" :color="auth.user?.avatarColor" :size="30" />
          </router-link>
        </div>
      </div>

      <div class="mx-auto max-w-[1180px] px-5 py-7 md:px-8">
        <router-view />
      </div>
    </main>
  </div>
</template>
