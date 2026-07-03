<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import {
  fetchResume,
  roastResume,
  uploadResume,
  type ResumeInfo,
  type ResumeRoast,
} from '@/api/client'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()

const resume = ref<ResumeInfo | null>(null)
const resumeLoading = ref(false)
const uploading = ref(false)
const uploadError = ref('')

const roast = ref<ResumeRoast | null>(null)
const roasting = ref(false)
const roastError = ref('')

onMounted(async () => {
  if (!auth.isAuthenticated) return
  resumeLoading.value = true
  try {
    resume.value = await fetchResume()
  } catch {
    // блок загрузки резюме покажет подсказку
  } finally {
    resumeLoading.value = false
  }
})

async function onFileChange(e: Event) {
  const file = (e.target as HTMLInputElement).files?.[0]
  if (!file) return
  uploading.value = true
  uploadError.value = ''
  try {
    resume.value = await uploadResume(file)
    roast.value = null
  } catch {
    uploadError.value = 'Не удалось загрузить резюме (PDF, DOCX или TXT до 10 МБ)'
  } finally {
    uploading.value = false
  }
}

async function onRoast() {
  roastError.value = ''
  roasting.value = true
  roast.value = null
  try {
    roast.value = await roastResume()
  } catch (e: unknown) {
    const status = (e as { response?: { status?: number } })?.response?.status
    roastError.value =
      status === 403
        ? 'AI-прожарка доступна на Premium — оформите подписку в профиле'
        : status === 422
          ? 'Сначала загрузите резюме'
          : status === 503
            ? 'AI не настроен на сервере'
            : 'Не удалось выполнить прожарку, попробуйте ещё раз'
  } finally {
    roasting.value = false
  }
}

function scoreColor(score: number) {
  if (score >= 70) return 'text-green-600 dark:text-green-400'
  if (score >= 40) return 'text-amber-600 dark:text-amber-400'
  return 'text-red-600 dark:text-red-400'
}
</script>

<template>
  <section class="max-w-3xl mx-auto space-y-6">
    <header class="text-center space-y-2">
      <h1 class="text-3xl font-bold">CV-прожарка 🔥</h1>
      <p class="text-gray-600 dark:text-gray-400">
        AI честно разберёт ваше резюме: сильные стороны, провалы, проблемы с
        ATS-парсерами и конкретные шаги, как его улучшить.
      </p>
    </header>

    <!-- Незалогинен -->
    <div
      v-if="!auth.isAuthenticated"
      class="rounded-lg border border-gray-200 dark:border-gray-800 p-6 text-center"
    >
      <p class="mb-3">Войдите, чтобы прожарить своё резюме.</p>
      <RouterLink to="/login" class="rounded-md bg-blue-600 px-4 py-2 text-white text-sm">
        Войти
      </RouterLink>
    </div>

    <template v-else>
      <!-- Резюме: статус + загрузка -->
      <div class="rounded-lg border border-gray-200 dark:border-gray-800 p-4">
        <p v-if="resumeLoading" class="text-gray-500 text-sm">Проверяем резюме…</p>
        <template v-else-if="resume">
          <div class="text-sm">
            Резюме загружено
            <span v-if="resume.parsed_skills?.length" class="text-gray-500">
              · распознано навыков: {{ resume.parsed_skills.length }}
            </span>
          </div>
        </template>
        <template v-else>
          <p class="text-sm text-gray-600 dark:text-gray-400 mb-2">
            Резюме ещё нет — загрузите PDF, DOCX или TXT.
          </p>
        </template>

        <label class="inline-block mt-2">
          <span
            class="rounded-md border border-gray-300 dark:border-gray-700 px-3 py-1.5 text-sm cursor-pointer inline-block"
          >
            {{ uploading ? 'Загрузка…' : resume ? 'Заменить резюме' : 'Загрузить резюме' }}
          </span>
          <input type="file" accept=".pdf,.docx,.txt" class="hidden" :disabled="uploading" @change="onFileChange" />
        </label>
        <p v-if="uploadError" class="text-sm text-amber-600 dark:text-amber-400 mt-2">{{ uploadError }}</p>
      </div>

      <!-- Кнопка прожарки -->
      <div class="text-center">
        <button
          class="rounded-md bg-orange-600 hover:bg-orange-700 px-6 py-3 text-white font-semibold disabled:opacity-50"
          :disabled="roasting || !resume"
          @click="onRoast"
        >
          {{ roasting ? 'Жарим… 🔥' : 'Прожарить резюме' }}
        </button>
        <p v-if="roastError" class="text-sm text-amber-600 dark:text-amber-400 mt-3">{{ roastError }}</p>
      </div>

      <!-- Результат -->
      <div v-if="roast" class="rounded-lg border border-orange-200 dark:border-orange-900 p-5 space-y-4">
        <template v-if="roast.raw">
          <p class="text-sm whitespace-pre-line">{{ roast.raw }}</p>
        </template>
        <template v-else>
          <div class="flex items-center gap-4">
            <div class="text-4xl font-bold" :class="scoreColor(roast.score)">{{ roast.score }}</div>
            <div>
              <div class="text-xs uppercase text-gray-500">Оценка из 100</div>
              <p class="font-medium">{{ roast.verdict }}</p>
            </div>
          </div>

          <div v-if="roast.strengths?.length">
            <h2 class="font-semibold mb-1 text-green-600 dark:text-green-400">Что хорошо</h2>
            <ul class="list-disc pl-5 text-sm space-y-1">
              <li v-for="(s, i) in roast.strengths" :key="i">{{ s }}</li>
            </ul>
          </div>

          <div v-if="roast.problems?.length">
            <h2 class="font-semibold mb-1 text-red-600 dark:text-red-400">Главные проблемы</h2>
            <ul class="list-disc pl-5 text-sm space-y-1">
              <li v-for="(p, i) in roast.problems" :key="i">{{ p }}</li>
            </ul>
          </div>

          <div v-if="roast.ats_issues?.length">
            <h2 class="font-semibold mb-1 text-amber-600 dark:text-amber-400">Проблемы для ATS</h2>
            <ul class="list-disc pl-5 text-sm space-y-1">
              <li v-for="(a, i) in roast.ats_issues" :key="i">{{ a }}</li>
            </ul>
          </div>

          <div v-if="roast.recommendations?.length">
            <h2 class="font-semibold mb-1 text-blue-600 dark:text-blue-400">Что делать</h2>
            <ol class="list-decimal pl-5 text-sm space-y-1">
              <li v-for="(r, i) in roast.recommendations" :key="i">{{ r }}</li>
            </ol>
          </div>
        </template>
      </div>
    </template>
  </section>
</template>
