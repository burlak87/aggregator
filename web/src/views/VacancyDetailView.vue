<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import {
  fetchVacancy,
  fetchMatch,
  addToTracker,
  type Vacancy,
  type SkillMatch,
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
</script>

<template>
  <section>
    <p v-if="loading" class="text-gray-500">Загрузка…</p>
    <p v-else-if="error" class="text-amber-600 dark:text-amber-400">{{ error }}</p>

    <article v-else-if="vacancy" class="space-y-4">
      <header>
        <h1 class="text-2xl font-bold">{{ vacancy.title }}</h1>
        <div class="text-gray-600 dark:text-gray-400 mt-1">
          {{ vacancy.company || 'Без компании' }}
          <span v-if="vacancy.location"> · {{ vacancy.location }}</span>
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
        <span v-if="trackerMsg" class="text-sm text-gray-500">{{ trackerMsg }}</span>
      </div>
    </article>
  </section>
</template>
