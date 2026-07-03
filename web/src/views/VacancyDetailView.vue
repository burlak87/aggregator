<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import {
  fetchVacancy,
  fetchMatch,
  addToTracker,
  analyzeVacancy,
  type Vacancy,
  type SkillMatch,
  type VacancyAnalysis,
} from '@/api/client'
import { useAuthStore } from '@/stores/auth'

const route = useRoute()
const auth = useAuthStore()

const vacancy = ref<Vacancy | null>(null)
const loading = ref(false)
const error = ref('')

const match = ref<SkillMatch | null>(null)
const matchError = ref('')

const trackerMsg = ref('')

const analysis = ref<VacancyAnalysis | null>(null)
const analyzing = ref(false)
const analyzeError = ref('')

const salaryLabel = computed(() => {
  if (!vacancy.value) return ''
  const { salary, salary_max, currency } = vacancy.value
  if (!salary && !salary_max) return 'з/п не указана'
  if (salary && salary_max) return `${salary} – ${salary_max} ${currency}`
  return `${salary || salary_max} ${currency}`
})

onMounted(async () => {
  loading.value = true
  try {
    vacancy.value = await fetchVacancy(String(route.params.id))
    if (auth.isAuthenticated) loadMatch()
  } catch {
    error.value = 'Вакансия не найдена'
  } finally {
    loading.value = false
  }
})

async function loadMatch() {
  try {
    match.value = await fetchMatch(String(route.params.id))
  } catch (e: unknown) {
    // 422 — резюме не загружено; иное — молча скрываем блок
    const status = (e as { response?: { status?: number } })?.response?.status
    if (status === 422) matchError.value = 'Загрузите резюме в профиле, чтобы увидеть совпадение'
  }
}

async function onAddToTracker() {
  trackerMsg.value = ''
  try {
    await addToTracker(String(route.params.id))
    trackerMsg.value = 'Добавлено в трекер'
  } catch (e: unknown) {
    const status = (e as { response?: { status?: number } })?.response?.status
    trackerMsg.value =
      status === 409 ? 'Уже в трекере' : status === 429 ? 'Достигнут лимит трекера' : 'Не удалось добавить'
  }
}

async function onAnalyze() {
  analyzeError.value = ''
  analyzing.value = true
  try {
    analysis.value = await analyzeVacancy(String(route.params.id))
  } catch (e: unknown) {
    const status = (e as { response?: { status?: number } })?.response?.status
    analyzeError.value =
      status === 403
        ? 'AI-анализ доступен на Premium'
        : status === 503
          ? 'AI не настроен на сервере'
          : 'Не удалось выполнить AI-анализ'
  } finally {
    analyzing.value = false
  }
}
</script>

<template>
  <section>
    <p v-if="loading" class="text-gray-500">Загрузка…</p>
    <p v-else-if="error" class="text-amber-600 dark:text-amber-400">{{ error }}</p>

    <article v-else-if="vacancy" class="space-y-4">
      <header>
        <h1 class="text-2xl font-bold">
          <!-- Рейтинг вакансии рядом с названием (rank считает shadow-checker) -->
          <span
            v-if="vacancy.rank > 0"
            class="inline-flex items-center text-amber-500 mr-1"
            :title="`Рейтинг вакансии: ${vacancy.rank}`"
          >★{{ vacancy.rank }}</span>
          {{ vacancy.title }}
        </h1>
        <div class="text-gray-600 dark:text-gray-400 mt-1">
          {{ vacancy.company || 'Без компании' }}
          <span v-if="vacancy.location"> · {{ vacancy.location }}</span>
          <span v-if="vacancy.relocation" class="ml-2 rounded-full bg-green-50 dark:bg-green-950 text-green-700 dark:text-green-300 px-2 py-0.5 text-xs">Релокация</span>
        </div>
        <div class="text-sm font-medium mt-1">{{ salaryLabel }}</div>
        <div class="text-xs text-gray-500 mt-1">
          Источник: {{ vacancy.source }}
          <span v-if="vacancy.published"> · {{ new Date(vacancy.published).toLocaleDateString('ru-RU') }}</span>
        </div>
      </header>

      <!-- Блок матчинга навыков (для авторизованного пользователя) -->
      <div
        v-if="auth.isAuthenticated && (match || matchError)"
        class="rounded-lg border border-gray-200 dark:border-gray-800 p-4"
      >
        <div class="font-semibold mb-2">Совпадение с резюме</div>
        <template v-if="match">
          <div class="text-2xl font-bold text-blue-600 dark:text-blue-400">{{ match.score }}%</div>
          <div v-if="match.matched_skills.length" class="mt-2 text-sm">
            Есть: <span class="text-green-600 dark:text-green-400">{{ match.matched_skills.join(', ') }}</span>
          </div>
          <div v-if="match.missing_skills.length" class="text-sm">
            Не хватает: <span class="text-amber-600 dark:text-amber-400">{{ match.missing_skills.join(', ') }}</span>
          </div>
        </template>
        <p v-else class="text-sm text-gray-500">{{ matchError }}</p>
      </div>

      <div v-if="vacancy.skills?.length" class="flex flex-wrap gap-2">
        <span
          v-for="s in vacancy.skills"
          :key="s"
          class="rounded-full bg-gray-100 dark:bg-gray-800 px-3 py-1 text-xs"
        >
          {{ s }}
        </span>
      </div>

      <div v-if="vacancy.description">
        <h2 class="font-semibold mb-1">Описание</h2>
        <p class="whitespace-pre-line text-sm">{{ vacancy.description }}</p>
      </div>

      <div v-if="vacancy.requirements">
        <h2 class="font-semibold mb-1">Требования</h2>
        <p class="whitespace-pre-line text-sm">{{ vacancy.requirements }}</p>
      </div>

      <div class="flex flex-wrap items-center gap-3 pt-2">
        <a
          v-if="vacancy.url"
          :href="vacancy.url"
          target="_blank"
          rel="noopener"
          class="rounded-md bg-blue-600 px-4 py-2 text-white text-sm"
        >
          Открыть оригинал
        </a>
        <button
          v-if="auth.isAuthenticated"
          class="rounded-md border border-gray-300 dark:border-gray-700 px-4 py-2 text-sm"
          @click="onAddToTracker"
        >
          Добавить в трекер
        </button>
        <button
          v-if="auth.isAuthenticated"
          :disabled="analyzing"
          class="rounded-md border border-purple-400 text-purple-700 dark:text-purple-300 px-4 py-2 text-sm disabled:opacity-50"
          @click="onAnalyze"
        >
          {{ analyzing ? 'AI-анализ…' : 'AI-анализ' }}
        </button>
        <span v-if="trackerMsg" class="text-sm text-gray-500">{{ trackerMsg }}</span>
      </div>

      <!-- Результат AI-анализа вакансии -->
      <div
        v-if="analysis || analyzeError"
        class="rounded-lg border border-purple-200 dark:border-purple-900 p-4"
      >
        <div class="font-semibold mb-2">AI-анализ вакансии</div>
        <p v-if="analyzeError" class="text-sm text-amber-600 dark:text-amber-400">{{ analyzeError }}</p>
        <template v-else-if="analysis">
          <p v-if="analysis.raw" class="text-sm whitespace-pre-line">{{ analysis.raw }}</p>
          <template v-else>
            <p v-if="analysis.summary" class="text-sm mb-2">{{ analysis.summary }}</p>
            <div class="text-sm">
              <b>Соответствие резюме:</b>
              <span class="text-blue-600 dark:text-blue-400"> {{ analysis.fit_score }}%</span>
              <span v-if="analysis.fit_explanation"> — {{ analysis.fit_explanation }}</span>
            </div>
            <div v-if="analysis.required_level" class="text-sm">Уровень: {{ analysis.required_level }}</div>
            <div v-if="analysis.pros?.length" class="text-sm mt-2">
              Плюсы: <span class="text-green-600 dark:text-green-400">{{ analysis.pros.join('; ') }}</span>
            </div>
            <div v-if="analysis.red_flags?.length" class="text-sm">
              Риски: <span class="text-amber-600 dark:text-amber-400">{{ analysis.red_flags.join('; ') }}</span>
            </div>
            <div v-if="analysis.missing_skills?.length" class="text-sm">
              Не хватает: <span class="text-amber-600 dark:text-amber-400">{{ analysis.missing_skills.join(', ') }}</span>
            </div>
          </template>
        </template>
      </div>
    </article>
  </section>
</template>
