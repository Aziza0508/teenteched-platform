<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { api } from '../api'
import type { Country, University } from '../api/types'
import AppButton from '../components/ui/AppButton.vue'
import AppIcon from '../components/ui/AppIcon.vue'
import AppInput from '../components/ui/AppInput.vue'
import EmptyState from '../components/ui/EmptyState.vue'

const countries = ref<Country[]>([])
const universities = ref<University[]>([])
const loading = ref(true)
const error = ref('')

// Фильтры: '' — все страны
const countryId = ref('')
const q = ref('')
const grantsOnly = ref(false)

const countryById = computed(() => {
  const map = new Map<string, Country>()
  for (const c of countries.value) map.set(c.id, c)
  return map
})

function flagUrl(id: string): string {
  return countryById.value.get(id)?.flagUrl ?? ''
}

function flagEmoji(id: string): string {
  return countryById.value.get(id)?.flagEmoji ?? ''
}

// Защита от гонок запросов: применяем только ответ последнего запроса
let reqId = 0

async function load() {
  const current = ++reqId
  loading.value = true
  error.value = ''
  try {
    const list = await api.universities({
      countryId: countryId.value || undefined,
      q: q.value.trim() || undefined,
      grants: grantsOnly.value,
    })
    if (current !== reqId) return
    universities.value = list
  } catch (e) {
    if (current !== reqId) return
    error.value = e instanceof Error ? e.message : 'Не удалось загрузить университеты'
  } finally {
    if (current === reqId) loading.value = false
  }
}

let searchTimer: ReturnType<typeof setTimeout> | undefined

watch([countryId, grantsOnly], () => void load())
watch(q, () => {
  clearTimeout(searchTimer)
  searchTimer = setTimeout(() => void load(), 300)
})

onBeforeUnmount(() => clearTimeout(searchTimer))

onMounted(async () => {
  try {
    countries.value = await api.countries()
  } catch {
    // чипы стран не отобразятся; ошибку списка покажет load()
  }
  await load()
})
</script>

<template>
  <div class="fade-in">
    <!-- Заголовок -->
    <div class="mb-6">
      <div class="mb-2 font-display text-[11px] uppercase tracking-[.24em] text-accent">База знаний</div>
      <h2 class="font-display text-3xl font-black">Университеты</h2>
      <p class="mt-2 max-w-[480px] text-sm text-muted">
        Каталог вузов: рейтинги, стоимость обучения и доступные гранты по странам.
      </p>
    </div>

    <!-- Фильтры -->
    <div class="mb-6 flex flex-col gap-3.5">
      <!-- Чипы стран -->
      <div class="flex flex-wrap gap-2">
        <button
          class="rounded-full border px-4 py-1.5 text-xs font-bold transition"
          :class="countryId === ''
            ? 'border-accent bg-accent text-black'
            : 'border-line bg-panel text-muted hover:border-accent-dim hover:text-ink'"
          @click="countryId = ''"
        >
          Все
        </button>
        <button
          v-for="c in countries"
          :key="c.id"
          class="rounded-full border px-4 py-1.5 text-xs font-bold transition"
          :class="countryId === c.id
            ? 'border-accent bg-accent text-black'
            : 'border-line bg-panel text-muted hover:border-accent-dim hover:text-ink'"
          @click="countryId = c.id"
        >
          {{ c.flagEmoji }} {{ c.name }}
        </button>
      </div>

      <!-- Поиск + чекбокс-чип -->
      <div class="flex flex-col gap-3 sm:flex-row sm:items-center">
        <div class="relative w-full sm:max-w-xs">
          <AppInput v-model="q" placeholder="Поиск по названию или городу…" />
          <AppIcon
            name="search"
            :size="16"
            class="pointer-events-none absolute right-3.5 top-1/2 -translate-y-1/2 text-muted2"
          />
        </div>
        <button
          class="inline-flex items-center gap-2.5 self-start rounded-full border px-4 py-2.5 text-xs font-bold transition sm:self-auto"
          :class="grantsOnly
            ? 'border-accent bg-accent/15 text-accent'
            : 'border-line bg-panel text-muted hover:border-accent-dim hover:text-ink'"
          :aria-pressed="grantsOnly"
          @click="grantsOnly = !grantsOnly"
        >
          <span
            class="grid h-4 w-4 flex-none place-items-center rounded border-2"
            :class="grantsOnly ? 'border-accent bg-accent' : 'border-muted2'"
          >
            <AppIcon v-if="grantsOnly" name="check" :size="11" :stroke-width="3.2" class="text-black" />
          </span>
          Только с грантами
        </button>
      </div>
    </div>

    <!-- Загрузка -->
    <div v-if="loading" class="grid grid-cols-1 gap-4 md:grid-cols-2">
      <div v-for="i in 4" :key="i" class="h-52 animate-pulse rounded-[20px] border border-line bg-panel" />
    </div>

    <!-- Ошибка -->
    <div
      v-else-if="error"
      class="fade-in flex flex-wrap items-center gap-3 rounded-card border border-danger/50 bg-danger/10 px-5 py-4"
    >
      <AppIcon name="x" :size="18" class="flex-none text-danger" />
      <div class="min-w-0 text-sm text-danger">
        <b class="font-bold">Не удалось загрузить университеты.</b>
        <span class="text-danger/80"> {{ error }}</span>
      </div>
      <AppButton variant="danger" size="sm" class="ml-auto" @click="load">Повторить</AppButton>
    </div>

    <!-- Пусто -->
    <div v-else-if="universities.length === 0" class="rounded-card border border-line bg-panel">
      <EmptyState
        icon="globe"
        title="Ничего не найдено"
        sub="Попробуй изменить страну, поисковый запрос или снять фильтр грантов"
      />
    </div>

    <!-- Сетка карточек -->
    <template v-else>
      <div class="mb-3 text-xs text-muted2">Найдено: {{ universities.length }}</div>
      <div class="grid grid-cols-1 gap-4 md:grid-cols-2">
        <article
          v-for="u in universities"
          :key="u.id"
          class="fade-in relative overflow-hidden rounded-[20px] border border-line bg-gradient-to-b from-[#161616] to-[#111111] p-[22px] transition hover:border-accent-dim"
        >
          <!-- Полупрозрачный флаг страны -->
          <div
            v-if="flagUrl(u.countryId)"
            class="pointer-events-none absolute -right-8 -top-8 h-44 w-44 rounded-full bg-cover bg-center opacity-[.14] grayscale-[.2]"
            :style="{ backgroundImage: `url('${flagUrl(u.countryId)}')` }"
            aria-hidden="true"
          />

          <div class="relative">
            <h3 class="font-display text-xl font-extrabold leading-snug">{{ u.name }}</h3>

            <div class="mt-2 flex flex-wrap items-center gap-2">
              <span class="text-xs text-muted">{{ flagEmoji(u.countryId) }} {{ u.city }}</span>
              <span
                v-if="u.worldRanking"
                class="whitespace-nowrap rounded-full border border-line bg-panel2 px-2.5 py-0.5 text-[10.5px] font-bold text-accent"
              >
                #{{ u.worldRanking }} в мире
              </span>
            </div>

            <p class="mt-3 line-clamp-2 min-h-[38px] text-[12.5px] leading-relaxed text-muted">
              {{ u.description }}
            </p>

            <div class="mt-4 flex items-center gap-3 border-t border-line pt-3.5">
              <div class="min-w-0">
                <span class="block text-[10px] uppercase tracking-widest text-muted2">Обучение</span>
                <b class="block truncate text-[12.5px] font-bold text-ink">{{ u.tuitionRange || '—' }}</b>
              </div>
              <span
                v-if="u.hasGrants"
                class="whitespace-nowrap rounded-full bg-good/15 px-3 py-1 text-[10.5px] font-bold text-good"
              >
                Гранты
              </span>
              <a
                v-if="u.website"
                :href="u.website"
                target="_blank"
                rel="noopener noreferrer"
                class="ml-auto grid h-9 w-9 flex-none place-items-center rounded-[10px] border border-line bg-panel2 text-muted transition hover:border-accent-dim hover:text-accent"
                :aria-label="`Сайт университета ${u.name}`"
                title="Открыть сайт университета"
              >
                <AppIcon name="globe" :size="17" />
              </a>
            </div>
          </div>
        </article>
      </div>
    </template>
  </div>
</template>
