<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { fetchSourceStatus, type SourceStatus } from '@/api/client'

const sources = ref<SourceStatus[]>([])
const loading = ref(false)
const error = ref('')

const summary = computed(() => ({
  total: sources.value.length,
  active: sources.value.filter((s) => s.is_active).length,
  parsed: sources.value.filter((s) => s.parser_status === 'parsed').length,
  stale: sources.value.filter((s) => s.parser_status === 'stale').length,
  noData: sources.value.filter((s) => s.parser_status === 'no_data').length,
  blocked: sources.value.filter((s) => s.parser_status === 'blocked').length,
  needsSetup: sources.value.filter((s) => s.parser_status === 'needs_setup').length,
  visible: sources.value.reduce((sum, s) => sum + s.visible_vacancies, 0),
}))

const attentionSources = computed(() =>
  sources.value.filter((s) => ['needs_setup', 'no_data', 'stale', 'blocked'].includes(s.parser_status)),
)

onMounted(load)

async function load() {
  loading.value = true
  error.value = ''
  try {
    sources.value = await fetchSourceStatus()
  } catch {
    error.value = 'Не удалось загрузить статус источников'
  } finally {
    loading.value = false
  }
}

function statusLabel(status: SourceStatus['parser_status']) {
  if (status === 'parsed') return 'парсится'
  if (status === 'stale') return 'устарел'
  if (status === 'blocked') return 'заблокирован'
  if (status === 'no_data') return 'нет данных'
  if (status === 'disabled') return 'выключен'
  return 'нужен парсер'
}

function statusClass(status: SourceStatus['parser_status']) {
  if (status === 'parsed') return 'bg-green-100 text-green-700 dark:bg-green-950 dark:text-green-300'
  if (status === 'stale') return 'bg-blue-100 text-blue-700 dark:bg-blue-950 dark:text-blue-300'
  if (status === 'blocked') return 'bg-red-100 text-red-700 dark:bg-red-950 dark:text-red-300'
  if (status === 'disabled') return 'bg-gray-100 text-gray-600 dark:bg-gray-800 dark:text-gray-300'
  return 'bg-amber-100 text-amber-700 dark:bg-amber-950 dark:text-amber-300'
}

function dateLabel(value?: string) {
  if (!value) return 'нет данных'
  return new Date(value).toLocaleString('ru-RU')
}
</script>

<template>
  <section class="space-y-5">
    <header class="border border-gray-200 bg-white p-5 dark:border-gray-800 dark:bg-gray-900">
      <p class="text-xs font-semibold uppercase text-emerald-600 dark:text-emerald-400">Source coverage</p>
      <h1 class="mt-1 text-3xl font-bold">Статус источников вакансий</h1>
      <p class="mt-2 max-w-2xl text-sm text-gray-600 dark:text-gray-400">
        Контроль покрытия агрегатора: какие площадки активны, где есть рабочий парсер, сколько вакансий пришло и когда источник обновлялся.
      </p>
    </header>

    <div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-7">
      <div class="border border-gray-200 p-3 dark:border-gray-800">
        <div class="text-xs text-gray-500">Всего</div>
        <div class="text-2xl font-bold">{{ summary.total }}</div>
      </div>
      <div class="border border-gray-200 p-3 dark:border-gray-800">
        <div class="text-xs text-gray-500">Активны</div>
        <div class="text-2xl font-bold">{{ summary.active }}</div>
      </div>
      <div class="border border-gray-200 p-3 dark:border-gray-800">
        <div class="text-xs text-gray-500">С парсером</div>
        <div class="text-2xl font-bold">{{ summary.parsed }}</div>
      </div>
      <div class="border border-gray-200 p-3 dark:border-gray-800">
        <div class="text-xs text-gray-500">Устарели</div>
        <div class="text-2xl font-bold">{{ summary.stale }}</div>
      </div>
      <div class="border border-gray-200 p-3 dark:border-gray-800">
        <div class="text-xs text-gray-500">Без данных</div>
        <div class="text-2xl font-bold">{{ summary.noData }}</div>
      </div>
      <div class="border border-gray-200 p-3 dark:border-gray-800">
        <div class="text-xs text-gray-500">Блокируют</div>
        <div class="text-2xl font-bold">{{ summary.blocked }}</div>
      </div>
      <div class="border border-gray-200 p-3 dark:border-gray-800">
        <div class="text-xs text-gray-500">Нужен парсер</div>
        <div class="text-2xl font-bold">{{ summary.needsSetup }}</div>
      </div>
      <div class="border border-gray-200 p-3 dark:border-gray-800">
        <div class="text-xs text-gray-500">Видимых вакансий</div>
        <div class="text-2xl font-bold">{{ summary.visible.toLocaleString('ru-RU') }}</div>
      </div>
    </div>

    <div v-if="attentionSources.length" class="border border-amber-200 bg-amber-50 p-4 text-sm dark:border-amber-900 dark:bg-amber-950/30">
      <div class="font-semibold text-amber-800 dark:text-amber-200">Источники для проверки</div>
      <div class="mt-2 flex flex-wrap gap-2">
        <span
          v-for="source in attentionSources"
          :key="source.id"
          class="border border-amber-200 bg-white px-2 py-1 text-xs dark:border-amber-900 dark:bg-gray-950"
        >
          {{ source.name }} · {{ statusLabel(source.parser_status) }}
        </span>
      </div>
    </div>

    <p v-if="loading" class="text-gray-500">Загрузка…</p>
    <p v-else-if="error" class="text-amber-600 dark:text-amber-400">{{ error }}</p>

    <div v-else class="overflow-x-auto border border-gray-200 dark:border-gray-800">
      <table class="min-w-full text-left text-sm">
        <thead class="bg-gray-50 text-xs uppercase text-gray-500 dark:bg-gray-900">
          <tr>
            <th class="px-3 py-2">Источник</th>
            <th class="px-3 py-2">Статус</th>
            <th class="px-3 py-2">Рынок</th>
            <th class="px-3 py-2">Вакансий</th>
            <th class="px-3 py-2">Последний парсинг</th>
            <th class="px-3 py-2">Свежая вакансия</th>
            <th class="px-3 py-2">Диагностика</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="source in sources" :key="source.id" class="border-t border-gray-100 dark:border-gray-800">
            <td class="px-3 py-2">
              <a :href="source.url" target="_blank" rel="noopener" class="font-medium hover:text-emerald-600">
                {{ source.name }}
              </a>
              <div class="text-xs text-gray-500">{{ source.type }}</div>
            </td>
            <td class="px-3 py-2">
              <span class="rounded px-2 py-1 text-xs" :class="statusClass(source.parser_status)">
                {{ statusLabel(source.parser_status) }}
              </span>
            </td>
            <td class="px-3 py-2">{{ source.market }}</td>
            <td class="px-3 py-2">
              {{ source.visible_vacancies.toLocaleString('ru-RU') }}
              <span class="text-xs text-gray-500">/ {{ source.total_vacancies.toLocaleString('ru-RU') }}</span>
            </td>
            <td class="px-3 py-2">{{ dateLabel(source.last_parsed_at) }}</td>
            <td class="px-3 py-2">{{ dateLabel(source.latest_vacancy_at) }}</td>
            <td class="px-3 py-2 text-xs text-gray-500">{{ source.status_reason }}</td>
          </tr>
        </tbody>
      </table>
    </div>
  </section>
</template>
