<script setup lang="ts">
// Карточка roadmap в стиле .rm-card прототипа: градиент, полупрозрачный флаг
// страны справа сверху, чипы, метрики и жёлтый прогресс-бар.
import type { Degree, Roadmap } from '../../api/types'

withDefaults(defineProps<{
  roadmap: Roadmap
  /** Кол-во этапов (известно только в детальном виде) — метрика скрыта, если null. */
  stagesCount?: number | null
  /** Показывать чип «Студент: Имя» (для ментора/админа). */
  showApplicant?: boolean
}>(), {
  stagesCount: null,
  showApplicant: false,
})

const DEGREE_LABELS: Record<Degree, string> = {
  bachelors: 'Бакалавриат',
  masters: 'Магистратура',
}
</script>

<template>
  <article
    class="relative overflow-hidden rounded-[20px] border border-line bg-gradient-to-b from-[#161616] to-[#111111] p-6 transition"
  >
    <!-- полупрозрачный круглый флаг страны -->
    <div
      class="pointer-events-none absolute right-[-30px] top-[-30px] h-[220px] w-[220px] rounded-full bg-cover bg-center opacity-[.16] [filter:grayscale(.2)]"
      :style="{ backgroundImage: `url('${roadmap.country.flagUrl}')` }"
      aria-hidden="true"
    />

    <div class="relative flex flex-wrap items-center gap-3">
      <h3 class="font-display text-2xl font-black leading-tight">{{ roadmap.name }}</h3>
      <span class="rounded-full border border-accent bg-accent px-3 py-1 text-[11px] font-bold text-black">
        {{ roadmap.year }}
      </span>
      <span class="rounded-full border border-line bg-panel2 px-3 py-1 text-[11px] font-bold text-muted">
        {{ roadmap.country.name }} {{ roadmap.country.flagEmoji }}
      </span>
      <span class="rounded-full border border-line bg-panel2 px-3 py-1 text-[11px] font-bold text-muted">
        {{ DEGREE_LABELS[roadmap.degree] }}
      </span>
      <span
        v-if="showApplicant"
        class="rounded-full border border-line bg-panel2 px-3 py-1 text-[11px] font-bold text-muted"
      >
        Студент: {{ roadmap.applicantName }}
      </span>
      <span class="ml-auto rounded-full border border-line bg-panel2 px-3 py-1 text-[11px] font-bold text-muted">
        {{ roadmap.mentorName ? `Ментор: ${roadmap.mentorName}` : 'Ментор не назначен' }}
      </span>
    </div>

    <div class="relative mt-4 flex flex-wrap gap-x-6 gap-y-3">
      <div v-if="stagesCount !== null">
        <b class="font-display text-xl font-black text-accent">{{ stagesCount }}</b>
        <small class="block text-[11px] tracking-wide text-muted">этапов</small>
      </div>
      <div>
        <b class="font-display text-xl font-black text-accent">{{ roadmap.progress.total }}</b>
        <small class="block text-[11px] tracking-wide text-muted">задач</small>
      </div>
      <div>
        <b class="font-display text-xl font-black text-accent">{{ roadmap.progress.done }}</b>
        <small class="block text-[11px] tracking-wide text-muted">выполнено</small>
      </div>
      <div>
        <b class="font-display text-xl font-black text-accent">{{ roadmap.progress.percent }}%</b>
        <small class="block text-[11px] tracking-wide text-muted">прогресс</small>
      </div>
    </div>

    <div class="relative mt-[18px] h-2 overflow-hidden rounded-full bg-panel2">
      <i
        class="absolute inset-y-0 left-0 rounded-full bg-gradient-to-r from-accent-dim to-accent"
        :style="{ width: `${roadmap.progress.percent}%` }"
      />
    </div>

    <div class="relative">
      <slot />
    </div>
  </article>
</template>
