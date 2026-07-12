<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import {
  fetchVacancy,
  fetchMatch,
  addToTracker,
  analyzeVacancy,
  generateCoverLetter,
  type CoverLetterStyle,
  type Vacancy,
  type SkillMatch,
  type VacancyAnalysis,
} from '@/api/client'
import { useAuthStore } from '@/stores/auth'
import SalaryCurrencyConverter from '@/components/SalaryCurrencyConverter.vue'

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

const coverLetterStyle = ref<CoverLetterStyle>('friendly')
const coverLetter = ref('')
const coverLetterLoading = ref(false)
const coverLetterError = ref('')
const coverLetterCopied = ref(false)
const coverLetterStyles: Array<{ value: CoverLetterStyle; label: string }> = [
  { value: 'friendly', label: 'Тёплое' },
  { value: 'formal', label: 'Деловое' },
  { value: 'brief', label: 'Короткое' },
]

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

async function onGenerateCoverLetter() {
  coverLetterError.value = ''
  coverLetterCopied.value = false
  coverLetterLoading.value = true
  try {
    const res = await generateCoverLetter(String(route.params.id), coverLetterStyle.value)
    coverLetter.value = res.cover_letter_text
  } catch (e: unknown) {
    const status = (e as { response?: { status?: number } })?.response?.status
    coverLetterError.value =
      status === 403
        ? 'Генератор писем доступен на Premium'
        : status === 503
          ? 'AI не настроен на сервере'
          : status === 404
            ? 'Вакансия не найдена'
            : 'Не удалось сгенерировать письмо'
  } finally {
    coverLetterLoading.value = false
  }
}

async function copyCoverLetter() {
  if (!coverLetter.value) return
  try {
    await navigator.clipboard.writeText(coverLetter.value)
  } catch {
    return
  }
  coverLetterCopied.value = true
  window.setTimeout(() => {
    coverLetterCopied.value = false
  }, 1800)
}

function rankClass(rank: number) {
  if (rank >= 75) return 'bg-green-100 text-green-800 dark:bg-green-950 dark:text-green-300'
  if (rank >= 45) return 'bg-amber-100 text-amber-800 dark:bg-amber-950 dark:text-amber-300'
  return 'bg-red-100 text-red-800 dark:bg-red-950 dark:text-red-300'
}
</script>

<template>
  <section>
    <p v-if="loading" class="text-gray-500">Загрузка…</p>
    <p v-else-if="error" class="text-amber-600 dark:text-amber-400">{{ error }}</p>

    <article v-else-if="vacancy" class="space-y-4">
      <header>
        <h1 class="text-2xl font-bold">
          <span
            class="inline-flex align-middle rounded px-2 py-0.5 text-sm font-semibold mr-2"
            :class="rankClass(vacancy.rank)"
            :title="`Рейтинг вакансии: ${vacancy.rank}`"
          >{{ vacancy.rank }}</span>
          {{ vacancy.title }}
        </h1>
        <div class="text-gray-600 dark:text-gray-400 mt-1">
          {{ vacancy.company || 'Без компании' }}
          <span v-if="vacancy.location"> · {{ vacancy.location }}</span>
          <span v-if="vacancy.relocation" class="ml-2 rounded-full bg-green-50 dark:bg-green-950 text-green-700 dark:text-green-300 px-2 py-0.5 text-xs">Релокация</span>
        </div>
        <SalaryCurrencyConverter
          v-if="vacancy.salary || vacancy.salary_max"
          :salary="vacancy.salary"
          :salary-max="vacancy.salary_max"
          :currency="vacancy.currency"
        />
        <div v-else class="text-sm font-medium mt-1">з/п не указана</div>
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
        <button
          v-if="auth.isAuthenticated"
          :disabled="coverLetterLoading"
          class="rounded-md border border-blue-400 text-blue-700 dark:text-blue-300 px-4 py-2 text-sm disabled:opacity-50"
          @click="onGenerateCoverLetter"
        >
          {{ coverLetterLoading ? 'Пишем письмо…' : 'Cover letter' }}
        </button>
        <RouterLink
          v-if="auth.isAuthenticated"
          :to="`/cv-roast?vacancy_id=${vacancy.id}`"
          class="rounded-md border border-emerald-400 px-4 py-2 text-sm text-emerald-700 dark:text-emerald-300"
        >
          Адаптировать резюме
        </RouterLink>
        <span v-if="trackerMsg" class="text-sm text-gray-500">{{ trackerMsg }}</span>
      </div>

      <!-- Генератор сопроводительного письма -->
      <div
        v-if="auth.isAuthenticated"
        class="rounded-lg border border-blue-200 dark:border-blue-900 p-4 space-y-3"
      >
        <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <div class="font-semibold">Сопроводительное письмо</div>
            <p class="text-sm text-gray-600 dark:text-gray-400">
              Персональный текст под вакансию, компанию и навыки из резюме.
            </p>
          </div>
          <div class="flex flex-wrap gap-2">
            <button
              v-for="option in coverLetterStyles"
              :key="option.value"
              type="button"
              class="rounded-md border px-3 py-1.5 text-sm"
              :class="coverLetterStyle === option.value
                ? 'border-blue-600 bg-blue-50 text-blue-700 dark:bg-blue-950 dark:text-blue-300'
                : 'border-gray-300 dark:border-gray-700'"
              @click="coverLetterStyle = option.value"
            >
              {{ option.label }}
            </button>
          </div>
        </div>

        <div class="flex flex-wrap items-center gap-2">
          <button
            :disabled="coverLetterLoading"
            class="rounded-md bg-blue-600 px-4 py-2 text-white text-sm disabled:opacity-50"
            @click="onGenerateCoverLetter"
          >
            {{ coverLetterLoading ? 'Генерируем…' : coverLetter ? 'Сгенерировать заново' : 'Сгенерировать' }}
          </button>
          <button
            v-if="coverLetter"
            class="rounded-md border border-gray-300 dark:border-gray-700 px-4 py-2 text-sm"
            @click="copyCoverLetter"
          >
            {{ coverLetterCopied ? 'Скопировано' : 'Копировать' }}
          </button>
        </div>

        <p v-if="coverLetterError" class="text-sm text-amber-600 dark:text-amber-400">{{ coverLetterError }}</p>
        <textarea
          v-if="coverLetter"
          v-model="coverLetter"
          rows="10"
          class="w-full rounded-md border border-gray-300 dark:border-gray-700 bg-white dark:bg-gray-950 p-3 text-sm leading-6"
        />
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
