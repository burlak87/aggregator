<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import {
  fetchAutoApplySettings,
  fetchAutoApplyStatus,
  runAutoApply,
  saveAutoApplySettings,
  type AutoApplySettings,
  type AutoApplyStatus,
} from '@/api/client'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()

const SPECIALIZATIONS: Record<string, string> = {
  development: 'Разработка',
  qa: 'Тестирование',
  devops: 'DevOps / SRE',
  analytics: 'Аналитика',
  data: 'Data / ML',
  design: 'Дизайн',
  modeling: 'Моделирование / 3D',
  management: 'Менеджмент',
  marketing: 'Маркетинг',
  hr: 'HR / Рекрутинг',
  support: 'Поддержка',
}

const loading = ref(false)
const saving = ref(false)
const running = ref(false)
const error = ref('')
const message = ref('')
const stackInput = ref('')
const status = ref<AutoApplyStatus | null>(null)

const form = reactive<AutoApplySettings>({
  enabled: false,
  daily_limit: 50,
  stacks: [],
  market: 'cis',
  specialization: '',
  salary_min: 0,
  questionnaire: {
    full_name: '',
    phone: '',
    city: '',
    salary_expectation: '',
    about: '',
    cover_template: '',
  },
})

onMounted(load)

async function load() {
  if (!auth.isAuthenticated) {
    error.value = 'Войдите, чтобы настроить автоотклики'
    return
  }
  loading.value = true
  error.value = ''
  try {
    const [settings, currentStatus] = await Promise.all([
      fetchAutoApplySettings(),
      fetchAutoApplyStatus(),
    ])
    Object.assign(form, settings)
    form.questionnaire = { ...form.questionnaire, ...(settings.questionnaire ?? {}) }
    status.value = currentStatus
  } catch (e: any) {
    error.value =
      e?.response?.status === 403
        ? 'Автоотклики доступны на Premium.'
        : 'Не удалось загрузить настройки автооткликов'
  } finally {
    loading.value = false
  }
}

function addStack() {
  const value = stackInput.value.trim().toLowerCase()
  if (value && !form.stacks.includes(value)) {
    form.stacks.push(value)
  }
  stackInput.value = ''
}

function removeStack(stack: string) {
  form.stacks = form.stacks.filter((s) => s !== stack)
}

async function save() {
  saving.value = true
  error.value = ''
  message.value = ''
  try {
    const saved = await saveAutoApplySettings(form)
    Object.assign(form, saved)
    status.value = await fetchAutoApplyStatus()
    message.value = 'Настройки сохранены.'
  } catch (e: any) {
    error.value =
      e?.response?.status === 422
        ? 'Проверьте дневной лимит: от 1 до 200.'
        : 'Не удалось сохранить настройки'
  } finally {
    saving.value = false
  }
}

async function runNow() {
  running.value = true
  error.value = ''
  message.value = ''
  try {
    await runAutoApply()
    status.value = await fetchAutoApplyStatus()
    message.value = 'Прогон запущен. Статус обновится через несколько секунд.'
  } catch (e: any) {
    error.value =
      e?.response?.status === 409
        ? 'Прогон уже выполняется.'
        : 'Не удалось запустить автоотклики'
  } finally {
    running.value = false
  }
}
</script>

<template>
  <section class="max-w-3xl space-y-5">
    <div class="flex items-center justify-between gap-3">
      <h1 class="text-2xl font-bold">Автоотклики</h1>
      <button
        class="rounded-md border border-gray-300 dark:border-gray-700 px-3 py-1 text-sm disabled:opacity-40"
        :disabled="running || loading"
        @click="runNow"
      >
        Запустить
      </button>
    </div>

    <p v-if="loading" class="text-gray-500">Загрузка…</p>
    <p v-else-if="error" class="text-amber-600 dark:text-amber-400">{{ error }}</p>
    <p v-if="message" class="text-sm text-emerald-600 dark:text-emerald-400">{{ message }}</p>

    <div v-if="!loading && !error" class="grid gap-5 md:grid-cols-[1fr_220px]">
      <form class="space-y-5" @submit.prevent="save">
        <div class="rounded-md border border-gray-200 dark:border-gray-800 p-4 space-y-4">
          <label class="flex items-center gap-2 text-sm">
            <input v-model="form.enabled" type="checkbox" />
            Включить периодический подбор вакансий
          </label>

          <div class="grid gap-3 sm:grid-cols-2">
            <label class="text-sm">
              <span class="mb-1 block text-xs font-semibold uppercase text-gray-500">Лимит в день</span>
              <input
                v-model.number="form.daily_limit"
                type="number"
                min="1"
                max="200"
                class="w-full rounded-md border border-gray-300 dark:border-gray-700 bg-transparent px-2 py-1"
              />
            </label>
            <label class="text-sm">
              <span class="mb-1 block text-xs font-semibold uppercase text-gray-500">Зарплата от</span>
              <input
                v-model.number="form.salary_min"
                type="number"
                min="0"
                step="10000"
                class="w-full rounded-md border border-gray-300 dark:border-gray-700 bg-transparent px-2 py-1"
              />
            </label>
            <label class="text-sm">
              <span class="mb-1 block text-xs font-semibold uppercase text-gray-500">Рынок</span>
              <select
                v-model="form.market"
                class="w-full rounded-md border border-gray-300 dark:border-gray-700 bg-transparent px-2 py-1"
              >
                <option value="">Любой</option>
                <option value="cis">СНГ</option>
                <option value="global">Глобальный</option>
              </select>
            </label>
            <label class="text-sm">
              <span class="mb-1 block text-xs font-semibold uppercase text-gray-500">Специализация</span>
              <select
                v-model="form.specialization"
                class="w-full rounded-md border border-gray-300 dark:border-gray-700 bg-transparent px-2 py-1"
              >
                <option value="">Любая</option>
                <option v-for="(label, key) in SPECIALIZATIONS" :key="key" :value="key">{{ label }}</option>
              </select>
            </label>
          </div>

          <div>
            <span class="mb-1 block text-xs font-semibold uppercase text-gray-500">Стек</span>
            <div class="flex gap-2">
              <input
                v-model="stackInput"
                class="min-w-0 flex-1 rounded-md border border-gray-300 dark:border-gray-700 bg-transparent px-2 py-1 text-sm"
                placeholder="golang"
                @keydown.enter.prevent="addStack"
              />
              <button type="button" class="rounded-md border border-gray-300 dark:border-gray-700 px-3 py-1 text-sm" @click="addStack">
                Добавить
              </button>
            </div>
            <div class="mt-2 flex flex-wrap gap-1.5">
              <button
                v-for="stack in form.stacks"
                :key="stack"
                type="button"
                class="rounded-full border border-gray-300 dark:border-gray-700 px-2 py-0.5 text-xs"
                @click="removeStack(stack)"
              >
                {{ stack }} ×
              </button>
            </div>
          </div>
        </div>

        <div class="rounded-md border border-gray-200 dark:border-gray-800 p-4 space-y-3">
          <h2 class="font-semibold">Анкета</h2>
          <div class="grid gap-3 sm:grid-cols-2">
            <input v-model="form.questionnaire.full_name" class="rounded-md border border-gray-300 dark:border-gray-700 bg-transparent px-2 py-1 text-sm" placeholder="Имя" />
            <input v-model="form.questionnaire.phone" class="rounded-md border border-gray-300 dark:border-gray-700 bg-transparent px-2 py-1 text-sm" placeholder="Телефон" />
            <input v-model="form.questionnaire.city" class="rounded-md border border-gray-300 dark:border-gray-700 bg-transparent px-2 py-1 text-sm" placeholder="Город" />
            <input v-model="form.questionnaire.salary_expectation" class="rounded-md border border-gray-300 dark:border-gray-700 bg-transparent px-2 py-1 text-sm" placeholder="Ожидания по зарплате" />
          </div>
          <textarea v-model="form.questionnaire.about" rows="4" class="w-full rounded-md border border-gray-300 dark:border-gray-700 bg-transparent px-2 py-1 text-sm" placeholder="Коротко о себе"></textarea>
          <textarea v-model="form.questionnaire.cover_template" rows="5" class="w-full rounded-md border border-gray-300 dark:border-gray-700 bg-transparent px-2 py-1 text-sm" placeholder="Шаблон сопроводительного письма"></textarea>
        </div>

        <button
          type="submit"
          class="rounded-md bg-blue-600 px-4 py-2 text-sm text-white disabled:opacity-40"
          :disabled="saving"
        >
          Сохранить
        </button>
      </form>

      <aside class="rounded-md border border-gray-200 dark:border-gray-800 p-4 h-max">
        <h2 class="font-semibold mb-3">Сегодня</h2>
        <p class="text-sm text-gray-500">Использовано</p>
        <p class="text-2xl font-bold">{{ status?.used_today ?? 0 }} / {{ status?.daily_limit ?? form.daily_limit }}</p>
        <p class="mt-3 text-sm" :class="status?.running ? 'text-amber-600' : 'text-gray-500'">
          {{ status?.running ? 'Прогон выполняется' : 'Прогон не активен' }}
        </p>
      </aside>
    </div>
  </section>
</template>
