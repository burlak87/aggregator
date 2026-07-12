<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import type { Vacancy } from '@/api/client'
import SalaryCurrencyConverter from '@/components/SalaryCurrencyConverter.vue'

const props = defineProps<{ vacancy: Vacancy; featured?: boolean }>()

const dateLabel = computed(() => {
  if (!props.vacancy.published) return ''
  const d = new Date(props.vacancy.published)
  return Number.isNaN(d.getTime()) ? '' : d.toLocaleDateString('ru-RU')
})

const shortDescription = computed(() => excerpt(props.vacancy.description, 180))
const shortSummary = computed(() => shortDescription.value || excerpt(props.vacancy.requirements, 180))
const markerTags = computed(() => buildMarkers(props.vacancy))

const workFormatLabel: Record<string, string> = {
  remote: 'Удалённо',
  office: 'Офис',
  hybrid: 'Гибрид',
}

const levelLabel: Record<string, string> = {
  intern: 'Intern',
  junior: 'Junior',
  middle: 'Middle',
  senior: 'Senior',
  lead: 'Lead',
}

const marketLabel: Record<string, string> = {
  cis: 'СНГ',
  global: 'Глобальный',
}

const technologyMarkers: Array<[string, string]> = [
  ['Go', 'go|golang'],
  ['Python', 'python'],
  ['JavaScript', 'javascript|js'],
  ['TypeScript', 'typescript|ts'],
  ['Java', 'java'],
  ['Kotlin', 'kotlin'],
  ['PHP', 'php'],
  ['Ruby', 'ruby'],
  ['Rust', 'rust'],
  ['C#', 'c#|csharp|\\.net'],
  ['C++', 'c\\+\\+'],
  ['React', 'react'],
  ['Vue', 'vue'],
  ['Angular', 'angular'],
  ['Node.js', 'node\\.js|nodejs'],
  ['PostgreSQL', 'postgresql|postgres'],
  ['MySQL', 'mysql'],
  ['ClickHouse', 'clickhouse'],
  ['Redis', 'redis'],
  ['MongoDB', 'mongodb|mongo'],
  ['Kafka', 'kafka'],
  ['RabbitMQ', 'rabbitmq'],
  ['Docker', 'docker'],
  ['Kubernetes', 'kubernetes|k8s'],
  ['AWS', 'aws|amazon web services'],
  ['GCP', 'gcp|google cloud'],
  ['Azure', 'azure'],
  ['Linux', 'linux'],
  ['GraphQL', 'graphql'],
  ['REST', 'rest api|rest'],
  ['gRPC', 'grpc'],
  ['CI/CD', 'ci/cd|gitlab ci|github actions'],
  ['Airflow', 'airflow'],
  ['Spark', 'spark'],
  ['Pandas', 'pandas'],
  ['ML', 'machine learning|ml'],
  ['Figma', 'figma'],
  ['Playwright', 'playwright'],
  ['Selenium', 'selenium'],
]

function rankClass(rank: number) {
  if (rank >= 75) return 'bg-green-100 text-green-800 dark:bg-green-950 dark:text-green-300'
  if (rank >= 45) return 'bg-amber-100 text-amber-800 dark:bg-amber-950 dark:text-amber-300'
  return 'bg-red-100 text-red-800 dark:bg-red-950 dark:text-red-300'
}

function excerpt(text: string, limit: number) {
  const clean = text?.replace(/\s+/g, ' ').trim()
  if (!clean) return ''
  return clean.length > limit ? `${clean.slice(0, limit).trim()}…` : clean
}

function buildMarkers(vacancy: Vacancy) {
  const markers = [
    vacancy.level ? (levelLabel[vacancy.level] ?? vacancy.level) : '',
    vacancy.source,
    vacancy.market ? (marketLabel[vacancy.market] ?? vacancy.market) : '',
    vacancy.work_format ? (workFormatLabel[vacancy.work_format] ?? vacancy.work_format) : '',
    vacancy.industry,
    vacancy.relocation ? 'Релокация' : '',
    ...(vacancy.skills ?? []),
  ]

  const text = `${vacancy.title} ${vacancy.description} ${vacancy.requirements} ${(vacancy.skills ?? []).join(' ')}`.toLowerCase()
  for (const [label, pattern] of technologyMarkers) {
    if (new RegExp(`(^|[^a-zа-я0-9+#.])(${pattern})([^a-zа-я0-9+#.]|$)`, 'i').test(text)) {
      markers.push(label)
    }
  }

  return [...new Map(markers.filter(Boolean).map((marker) => [marker.toLowerCase(), marker])).values()].slice(0, 18)
}
</script>

<template>
  <article
    class="rounded-lg border border-gray-200 dark:border-gray-800 p-4 hover:shadow-sm transition-shadow bg-white dark:bg-gray-900"
    :class="{ 'sm:col-span-2': featured }"
  >
    <div class="flex items-start justify-between gap-3">
      <RouterLink
        :to="`/vacancies/${vacancy.id}`"
        class="font-semibold text-base hover:underline"
      >
        <span
          class="inline-flex items-center rounded px-1.5 py-0.5 text-xs font-semibold mr-1 align-middle"
          :class="rankClass(vacancy.rank)"
          :title="`Рейтинг вакансии: ${vacancy.rank}`"
        >{{ vacancy.rank }}</span>
        {{ vacancy.title }}
      </RouterLink>
      <span
        v-if="vacancy.work_format"
        class="shrink-0 rounded-full bg-blue-50 dark:bg-blue-950 text-blue-700 dark:text-blue-300 px-2 py-0.5 text-xs"
      >
        {{ workFormatLabel[vacancy.work_format] ?? vacancy.work_format }}
      </span>
    </div>

    <div class="text-sm text-gray-600 dark:text-gray-400 mt-1">
      {{ vacancy.company || 'Без компании' }}
      <span v-if="vacancy.location"> · {{ vacancy.location }}</span>
      <span v-if="vacancy.relocation"> · релокация</span>
    </div>

    <SalaryCurrencyConverter
      v-if="vacancy.salary || vacancy.salary_max"
      :salary="vacancy.salary"
      :salary-max="vacancy.salary_max"
      :currency="vacancy.currency"
      compact
    />
    <div v-else class="text-sm font-medium mt-2">з/п не указана</div>

    <p v-if="shortSummary" class="mt-3 text-sm text-gray-700 dark:text-gray-300">{{ shortSummary }}</p>

    <div v-if="markerTags.length" class="flex flex-wrap gap-1.5 mt-2">
      <span
        v-for="marker in markerTags"
        :key="marker"
        class="rounded-full bg-gray-100 dark:bg-gray-800 px-2 py-0.5 text-xs"
      >
        {{ marker }}
      </span>
    </div>

    <div class="flex items-center justify-between gap-3 mt-3 text-xs text-gray-500">
      <span class="min-w-0 truncate whitespace-nowrap">{{ vacancy.source }}</span>
      <span v-if="dateLabel" class="shrink-0 whitespace-nowrap">{{ dateLabel }}</span>
    </div>
  </article>
</template>
