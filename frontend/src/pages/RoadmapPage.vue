<script setup lang="ts">
// Roadmap — главная страница продукта: карточка roadmap с кликабельным
// таймлайном этапов, деталями этапа и группами задач по этапам.
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '../api'
import type { Roadmap, RoadmapDetail, Stage, Task } from '../api/types'
import { useAuthStore } from '../stores/auth'
import { fmtDateShort } from '../utils/format'
import AppIcon from '../components/ui/AppIcon.vue'
import EmptyState from '../components/ui/EmptyState.vue'
import StatusPill from '../components/ui/StatusPill.vue'
import RoadmapCard from '../components/roadmap/RoadmapCard.vue'
import RoadmapTimeline from '../components/roadmap/RoadmapTimeline.vue'
import StageDetail from '../components/roadmap/StageDetail.vue'

const auth = useAuthStore()
const router = useRouter()

const loading = ref(true)
const error = ref<string | null>(null)
const roadmaps = ref<Roadmap[]>([])

const selected = ref<Roadmap | null>(null)
const detail = ref<RoadmapDetail | null>(null)
const detailLoading = ref(false)
const detailError = ref<string | null>(null)
const selectedStageId = ref<string | null>(null)

const isApplicant = computed(() => auth.role === 'applicant')
// Студенту с единственным roadmap возвращаться некуда — кнопку не показываем.
const canGoBack = computed(() => !(isApplicant.value && roadmaps.value.length <= 1))

const selectedStage = computed<Stage | null>(() => {
  if (!detail.value) return null
  return detail.value.stages.find((s) => s.id === selectedStageId.value) ?? null
})

async function load() {
  loading.value = true
  error.value = null
  try {
    roadmaps.value = await api.roadmaps()
    // Студент с единственным roadmap сразу попадает в детальный вид.
    if (isApplicant.value && roadmaps.value.length === 1) {
      await openRoadmap(roadmaps.value[0])
    }
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Не удалось загрузить roadmap'
  } finally {
    loading.value = false
  }
}

async function openRoadmap(rm: Roadmap) {
  selected.value = rm
  detail.value = null
  detailError.value = null
  selectedStageId.value = null
  detailLoading.value = true
  try {
    const d = await api.roadmap(rm.id)
    detail.value = d
    // По умолчанию выбран этап в работе, иначе — первый.
    const current = d.stages.find((s) => s.status === 'in_progress') ?? d.stages[0] ?? null
    selectedStageId.value = current ? current.id : null
  } catch (e) {
    detailError.value = e instanceof Error ? e.message : 'Не удалось загрузить этапы'
  } finally {
    detailLoading.value = false
  }
}

function backToList() {
  selected.value = null
  detail.value = null
  detailError.value = null
  selectedStageId.value = null
}

function onSelectStage(s: Stage) {
  selectedStageId.value = s.id
}

function onTaskClick(_task: Task) {
  void router.push('/tasks')
}

function plural(n: number, forms: [string, string, string]): string {
  const mod10 = n % 10
  const mod100 = n % 100
  if (mod10 === 1 && mod100 !== 11) return forms[0]
  if (mod10 >= 2 && mod10 <= 4 && (mod100 < 10 || mod100 >= 20)) return forms[1]
  return forms[2]
}

onMounted(load)
</script>

<template>
  <section class="fade-in">
    <div class="mb-7">
      <div class="mb-2 font-display text-[11px] uppercase tracking-[.24em] text-accent">
        Твой путь к поступлению
      </div>
      <h2 class="font-display text-3xl font-black">Roadmap</h2>
    </div>

    <!-- загрузка -->
    <div v-if="loading" class="grid grid-cols-1 gap-4 lg:grid-cols-2">
      <div v-for="i in 2" :key="i" class="h-48 animate-pulse rounded-[20px] border border-line bg-panel" />
    </div>

    <!-- ошибка загрузки списка -->
    <div
      v-else-if="error"
      class="flex items-start gap-2.5 rounded-card border border-danger/50 bg-danger/10 px-4 py-3.5 text-[13px] text-danger"
    >
      <AppIcon name="x" :size="16" class="mt-0.5 flex-none" />
      <div>
        <b class="font-bold">Не удалось загрузить roadmap.</b>
        {{ error }}
      </div>
    </div>

    <!-- детальный вид выбранного roadmap -->
    <div v-else-if="selected" :key="selected.id" class="fade-in">
      <button
        v-if="canGoBack"
        type="button"
        class="mb-4 inline-flex items-center gap-2 rounded-xl border border-line bg-panel px-3.5 py-2 text-xs font-extrabold text-muted transition hover:border-accent-dim hover:text-ink"
        @click="backToList"
      >
        ← Все roadmap
      </button>

      <RoadmapCard
        :roadmap="selected"
        :stages-count="detail ? detail.stages.length : null"
        :show-applicant="!isApplicant"
      >
        <div v-if="detailLoading" class="mt-5 h-28 animate-pulse rounded-card bg-panel2/60" />
        <div
          v-else-if="detailError"
          class="mt-5 rounded-card border border-danger/50 bg-danger/10 px-4 py-3 text-[13px] text-danger"
        >
          {{ detailError }}
        </div>
        <template v-else-if="detail">
          <div class="mt-5">
            <RoadmapTimeline
              :stages="detail.stages"
              :selected-id="selectedStageId"
              @select="onSelectStage"
            />
          </div>
          <EmptyState
            v-if="detail.stages.length === 0"
            icon="map"
            title="Этапов пока нет"
            sub="Структура roadmap появится здесь после настройки"
          />
          <StageDetail
            v-else
            :key="selectedStageId ?? 'none'"
            class="fade-in"
            :stage="selectedStage"
            @task-click="onTaskClick"
          />
        </template>
      </RoadmapCard>

      <!-- группы задач по этапам -->
      <div v-if="detail && detail.stages.length > 0" class="mt-6">
        <div v-for="st in detail.stages" :key="st.id" class="mb-5">
          <div class="mb-3 flex items-center gap-3">
            <span class="h-5 w-1 flex-none rounded bg-accent" />
            <b class="font-display text-base font-extrabold">{{ st.name }}</b>
            <span class="rounded-full border border-line bg-panel px-2.5 py-0.5 text-[11px] text-muted2">
              {{ st.tasks.length }} {{ plural(st.tasks.length, ['задача', 'задачи', 'задач']) }}
            </span>
          </div>

          <div
            v-if="st.tasks.length === 0"
            class="rounded-[13px] border border-dashed border-line px-4 py-3.5 text-xs text-muted2"
          >
            В этом этапе пока нет задач
          </div>

          <div
            v-for="t in st.tasks"
            :key="t.id"
            class="mb-2 flex items-center gap-3.5 rounded-[13px] border border-line bg-panel px-[18px] py-[15px] transition hover:translate-x-[3px] hover:border-accent-dim"
          >
            <div class="min-w-0 flex-1">
              <b class="block truncate text-[13.5px] font-bold">{{ t.title }}</b>
              <small class="block truncate text-[11px] text-muted">{{ t.description || '—' }}</small>
            </div>
            <span class="flex flex-none items-center gap-1.5 text-[11px] text-muted2">
              <AppIcon :name="t.status === 'done' ? 'check' : 'clock'" :size="13" />
              {{ t.status === 'done' ? '—' : fmtDateShort(t.dueDate) }}
            </span>
            <StatusPill :status="t.status" />
          </div>
        </div>
      </div>
    </div>

    <!-- пустое состояние -->
    <div v-else-if="roadmaps.length === 0" class="rounded-card border border-line bg-panel">
      <EmptyState
        v-if="isApplicant"
        icon="map"
        title="Roadmap ещё не назначен"
        sub="Администратор назначит тебе план — он появится здесь"
      />
      <EmptyState
        v-else
        icon="map"
        title="Roadmap пока нет"
        sub="Назначьте студенту шаблон — roadmap появится здесь"
      />
    </div>

    <!-- список roadmap (ментор/админ или студент с несколькими) -->
    <div v-else class="grid grid-cols-1 gap-4 lg:grid-cols-2">
      <div
        v-for="rm in roadmaps"
        :key="rm.id"
        role="button"
        tabindex="0"
        class="cursor-pointer transition hover:-translate-y-0.5"
        @click="openRoadmap(rm)"
        @keydown.enter.prevent="openRoadmap(rm)"
      >
        <RoadmapCard
          :roadmap="rm"
          :show-applicant="!isApplicant"
          class="h-full hover:border-accent-dim"
        />
      </div>
    </div>
  </section>
</template>
