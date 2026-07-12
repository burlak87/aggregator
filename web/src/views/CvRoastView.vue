<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { RouterLink } from 'vue-router'
import {
  activateResumeAdaptation,
  adaptResumeToVacancy,
  deleteResumeAdaptation,
  fetchResumeAdaptations,
  fetchResume,
  roastResume,
  uploadResume,
  type ResumeAdaptation,
  type ResumeAdaptTarget,
  type ResumeInfo,
  type ResumeRoast,
} from '@/api/client'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()
const route = useRoute()

const resume = ref<ResumeInfo | null>(null)
const resumeLoading = ref(false)
const uploading = ref(false)
const uploadError = ref('')

const roast = ref<ResumeRoast | null>(null)
const roasting = ref(false)
const roastError = ref('')

const adaptations = ref<ResumeAdaptation[]>([])
const adaptationText = ref('')
const adapting = ref(false)
const adaptError = ref('')
const adaptForm = ref({
  vacancy_id: '',
  profile_label: 'A',
  target: 'ats' as ResumeAdaptTarget,
})

onMounted(async () => {
  if (!auth.isAuthenticated) return
  if (typeof route.query.vacancy_id === 'string') {
    adaptForm.value.vacancy_id = route.query.vacancy_id
    adaptForm.value.target = 'vacancy'
  }
  resumeLoading.value = true
  try {
    const [currentResume, versions] = await Promise.all([fetchResume(), fetchResumeAdaptations().catch(() => [])])
    resume.value = currentResume
    adaptations.value = versions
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
    adaptations.value = []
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

async function onAdaptResume() {
  adaptError.value = ''
  adaptationText.value = ''
  if (!adaptForm.value.vacancy_id.trim()) {
    adaptError.value = 'Укажите ID вакансии со страницы вакансии'
    return
  }
  adapting.value = true
  try {
    const res = await adaptResumeToVacancy({
      vacancy_id: adaptForm.value.vacancy_id.trim(),
      profile_label: adaptForm.value.profile_label.trim() || 'A',
      target: adaptForm.value.target,
      activate: true,
    })
    adaptationText.value = res.adapted_text
    adaptations.value = await fetchResumeAdaptations()
  } catch (e: unknown) {
    const status = (e as { response?: { status?: number } })?.response?.status
    adaptError.value =
      status === 403
        ? 'ATS-рерайт доступен на Premium'
        : status === 422
          ? 'Проверьте ID вакансии и загруженное резюме'
          : status === 503
            ? 'AI не настроен на сервере'
            : 'Не удалось адаптировать резюме'
  } finally {
    adapting.value = false
  }
}

async function onActivateAdaptation(id: string) {
  await activateResumeAdaptation(id)
  adaptations.value = await fetchResumeAdaptations()
}

async function onDeleteAdaptation(id: string) {
  await deleteResumeAdaptation(id)
  adaptations.value = adaptations.value.filter((item) => item.id !== id)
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
      <h1 class="text-3xl font-bold">CV-прожарка</h1>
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
          {{ roasting ? 'Жарим…' : 'Прожарить резюме' }}
        </button>
        <p v-if="roastError" class="text-sm text-amber-600 dark:text-amber-400 mt-3">{{ roastError }}</p>
      </div>

      <!-- ATS-рерайт -->
      <div class="rounded-lg border border-blue-200 dark:border-blue-900 p-5 space-y-4">
        <div>
          <h2 class="font-semibold">ATS/HH-рерайт под вакансию</h2>
          <p class="text-sm text-gray-600 dark:text-gray-400">
            После прожарки перепишите резюме под конкретную вакансию, сохраните A/B-профиль и откатывайтесь между версиями.
          </p>
        </div>

        <div class="grid gap-3 md:grid-cols-[1fr_120px_160px]">
          <input
            v-model.trim="adaptForm.vacancy_id"
            type="text"
            placeholder="ID вакансии"
            class="rounded-md border border-gray-300 dark:border-gray-700 bg-transparent px-3 py-2 text-sm"
          />
          <select
            v-model="adaptForm.profile_label"
            class="rounded-md border border-gray-300 dark:border-gray-700 bg-transparent px-3 py-2 text-sm"
          >
            <option value="A">Профиль A</option>
            <option value="B">Профиль B</option>
            <option value="C">Профиль C</option>
          </select>
          <select
            v-model="adaptForm.target"
            class="rounded-md border border-gray-300 dark:border-gray-700 bg-transparent px-3 py-2 text-sm"
          >
            <option value="ats">ATS</option>
            <option value="hh">HH</option>
            <option value="vacancy">Вакансия</option>
          </select>
        </div>

        <div class="flex flex-wrap items-center gap-3">
          <button
            class="rounded-md bg-blue-600 hover:bg-blue-700 px-5 py-2 text-white text-sm font-semibold disabled:opacity-50"
            :disabled="adapting || !resume"
            @click="onAdaptResume"
          >
            {{ adapting ? 'Переписываем…' : 'Переписать резюме' }}
          </button>
          <p v-if="adaptError" class="text-sm text-amber-600 dark:text-amber-400">{{ adaptError }}</p>
        </div>

        <textarea
          v-if="adaptationText"
          v-model="adaptationText"
          rows="12"
          class="w-full rounded-md border border-gray-300 dark:border-gray-700 bg-white dark:bg-gray-950 p-3 text-sm leading-6"
        />

        <div v-if="adaptations.length" class="space-y-2">
          <h3 class="text-sm font-semibold">Версии и A/B-профили</h3>
          <div
            v-for="item in adaptations"
            :key="item.id"
            class="rounded-md border border-gray-200 dark:border-gray-800 p-3 text-sm"
          >
            <div class="flex flex-wrap items-center gap-2">
              <span class="font-medium">Профиль {{ item.profile_label }}</span>
              <span class="rounded bg-gray-100 dark:bg-gray-800 px-2 py-0.5 text-xs">{{ item.target }}</span>
              <span v-if="item.is_active" class="rounded bg-green-100 dark:bg-green-950 px-2 py-0.5 text-xs text-green-700 dark:text-green-300">активная</span>
              <span class="text-gray-500">{{ new Date(item.created_at).toLocaleString('ru-RU') }}</span>
            </div>
            <div v-if="item.vacancy_title" class="mt-1 text-gray-600 dark:text-gray-400">
              {{ item.vacancy_title }} <span v-if="item.vacancy_company">· {{ item.vacancy_company }}</span>
            </div>
            <div class="mt-2 flex flex-wrap gap-2">
              <button
                class="rounded-md border border-gray-300 dark:border-gray-700 px-3 py-1 text-xs"
                @click="adaptationText = item.content"
              >
                Открыть
              </button>
              <button
                class="rounded-md border border-gray-300 dark:border-gray-700 px-3 py-1 text-xs"
                :disabled="item.is_active"
                @click="onActivateAdaptation(item.id)"
              >
                Откатиться сюда
              </button>
              <a
                v-if="item.download_url"
                :href="item.download_url"
                target="_blank"
                class="rounded-md border border-gray-300 dark:border-gray-700 px-3 py-1 text-xs"
              >
                PDF
              </a>
              <button class="rounded-md border border-red-300 px-3 py-1 text-xs text-red-600" @click="onDeleteAdaptation(item.id)">
                Удалить
              </button>
            </div>
          </div>
        </div>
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
