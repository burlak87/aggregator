<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { RouterLink, useRouter } from 'vue-router'
import { fetchTopRankedVacancies, loginTelegramMiniApp, type Vacancy } from '@/api/client'
import { useAuthStore } from '@/stores/auth'
import { applyTelegramTheme, getTelegramWebApp, type TelegramWebApp } from '@/utils/telegramWebApp'

const vacancies = ref<Vacancy[]>([])
const loading = ref(false)
const error = ref('')
const authStatus = ref('Веб-режим')
const auth = useAuthStore()
const router = useRouter()
const app = ref<TelegramWebApp | null>(null)
const inTelegram = computed(() => !!app.value)

const openVacancies = () => {
  router.push('/vacancies?sort_by=rank')
}

const goBack = () => {
  if (window.history.length > 1) {
    router.back()
  } else {
    router.push('/')
  }
}

async function loginFromTelegram() {
  if (!app.value?.initData || auth.isAuthenticated) {
    authStatus.value = app.value ? 'Telegram подключён' : 'Веб-режим'
    return
  }
  try {
    const tokens = await loginTelegramMiniApp(app.value.initData)
    auth.setTokens(tokens.access_token, tokens.refresh_token)
    authStatus.value = 'Вход через Telegram выполнен'
  } catch {
    authStatus.value = 'Telegram открыт, вход не настроен'
  }
}

onMounted(async () => {
  app.value = getTelegramWebApp()
  if (app.value) {
    app.value.ready()
    app.value.expand()
    applyTelegramTheme(app.value)
    app.value.BackButton?.show()
    app.value.BackButton?.onClick(goBack)
    app.value.MainButton?.setText('Открыть вакансии')
    app.value.MainButton?.show()
    app.value.MainButton?.onClick(openVacancies)
    await loginFromTelegram()
  }

  loading.value = true
  try {
    vacancies.value = await fetchTopRankedVacancies(5)
  } catch {
    error.value = 'Не удалось загрузить подборку'
  } finally {
    loading.value = false
  }
})

onBeforeUnmount(() => {
  if (!app.value) return
  app.value.BackButton?.offClick(goBack)
  app.value.BackButton?.hide()
  app.value.MainButton?.offClick(openVacancies)
  app.value.MainButton?.hide()
})
</script>

<template>
  <section class="telegram-cabinet mx-auto max-w-md space-y-4">
    <header class="border border-gray-200 bg-white p-4 dark:border-gray-800 dark:bg-gray-900">
      <div class="flex items-center justify-between gap-3">
        <p class="text-xs font-semibold uppercase text-blue-600 dark:text-blue-400">Telegram Mini App</p>
        <span class="border border-gray-200 px-2 py-1 text-[11px] font-medium text-gray-600 dark:border-gray-700 dark:text-gray-300">
          {{ authStatus }}
        </span>
      </div>
      <h1 class="mt-1 text-2xl font-bold">Кабинет поиска работы</h1>
      <p class="mt-2 text-sm text-gray-600 dark:text-gray-400">
        Быстрый доступ к вакансиям, CV-рерайту, автооткликам и профилю{{ inTelegram ? ' прямо из Telegram.' : '.' }}
      </p>
    </header>

    <div class="grid grid-cols-2 gap-2">
      <RouterLink to="/vacancies" class="border border-gray-200 p-3 text-sm font-medium dark:border-gray-800">Вакансии</RouterLink>
      <RouterLink to="/cv-roast" class="border border-gray-200 p-3 text-sm font-medium dark:border-gray-800">CV + ATS</RouterLink>
      <RouterLink to="/auto-apply" class="border border-gray-200 p-3 text-sm font-medium dark:border-gray-800">Автоотклики</RouterLink>
      <RouterLink to="/profile" class="border border-gray-200 p-3 text-sm font-medium dark:border-gray-800">Профиль</RouterLink>
    </div>

    <div class="border border-gray-200 p-4 dark:border-gray-800">
      <div class="mb-3 flex items-center justify-between gap-3">
        <h2 class="font-semibold">Лучшие вакансии</h2>
        <RouterLink to="/vacancies?sort_by=rank" class="text-sm text-blue-600 hover:underline">Все</RouterLink>
      </div>
      <p v-if="loading" class="text-sm text-gray-500">Загрузка…</p>
      <p v-else-if="error" class="text-sm text-amber-600 dark:text-amber-400">{{ error }}</p>
      <div v-else class="space-y-2">
        <RouterLink
          v-for="v in vacancies"
          :key="v.id"
          :to="`/vacancies/${v.id}`"
          class="block border border-gray-100 p-3 text-sm hover:border-blue-300 dark:border-gray-800"
        >
          <span class="font-medium">{{ v.title }}</span>
          <span class="mt-1 block text-xs text-gray-500">{{ v.company || 'Без компании' }} · рейтинг {{ v.rank }}</span>
        </RouterLink>
      </div>
    </div>
  </section>
</template>

<style scoped>
.telegram-cabinet {
  color: var(--tg-text-color, inherit);
}

.telegram-cabinet header,
.telegram-cabinet > div {
  background: var(--tg-bg-color, transparent);
}

.telegram-cabinet a {
  color: var(--tg-link-color, inherit);
}
</style>
