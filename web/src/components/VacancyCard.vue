<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import type { Vacancy } from '@/api/client'

const props = defineProps<{ vacancy: Vacancy }>()

const salaryLabel = computed(() => {
  const { salary, salary_max, currency } = props.vacancy
  if (!salary && !salary_max) return 'з/п не указана'
  const cur = currency || ''
  if (salary && salary_max) return `${fmt(salary)} – ${fmt(salary_max)} ${cur}`
  if (salary) return `от ${fmt(salary)} ${cur}`
  return `до ${fmt(salary_max)} ${cur}`
})

const dateLabel = computed(() => {
  if (!props.vacancy.published) return ''
  const d = new Date(props.vacancy.published)
  return Number.isNaN(d.getTime()) ? '' : d.toLocaleDateString('ru-RU')
})

const topSkills = computed(() => props.vacancy.skills?.slice(0, 3) ?? [])

const workFormatLabel: Record<string, string> = {
  remote: 'Удалённо',
  office: 'Офис',
  hybrid: 'Гибрид',
}

function fmt(n: number) {
  return n.toLocaleString('ru-RU')
}
</script>

<template>
  <article
    class="rounded-lg border border-gray-200 dark:border-gray-800 p-4 hover:shadow-sm transition-shadow bg-white dark:bg-gray-900"
  >
    <div class="flex items-start justify-between gap-3">
      <RouterLink
        :to="`/vacancies/${vacancy.id}`"
        class="font-semibold text-base hover:underline"
      >
        <!-- Рейтинг вакансии в заголовке (rank считает shadow-checker) -->
        <span
          v-if="vacancy.rank > 0"
          class="inline-flex items-center gap-0.5 text-amber-500 mr-1"
          :title="`Рейтинг вакансии: ${vacancy.rank}`"
        >★{{ vacancy.rank }}</span>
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
    </div>

    <div class="text-sm font-medium mt-2">{{ salaryLabel }}</div>

    <div v-if="topSkills.length" class="flex flex-wrap gap-1.5 mt-2">
      <span
        v-for="s in topSkills"
        :key="s"
        class="rounded-full bg-gray-100 dark:bg-gray-800 px-2 py-0.5 text-xs"
      >
        {{ s }}
      </span>
    </div>

    <div class="flex items-center justify-between mt-3 text-xs text-gray-500">
      <span>{{ vacancy.source }}</span>
      <span v-if="dateLabel">{{ dateLabel }}</span>
    </div>
  </article>
</template>
