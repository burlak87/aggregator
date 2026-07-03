<script setup lang="ts">
import { RouterLink, RouterView, useRouter } from 'vue-router'
import { useThemeStore } from './stores/theme'
import { useAuthStore } from './stores/auth'

const theme = useThemeStore()
const auth = useAuthStore()
const router = useRouter()

function logout() {
  auth.logout()
  router.push('/login')
}
</script>

<template>
  <div class="min-h-screen flex flex-col">
    <header class="border-b border-gray-200 dark:border-gray-800">
      <nav class="mx-auto max-w-5xl px-4 py-3 flex items-center gap-4">
        <RouterLink to="/" class="font-bold text-lg">Job Aggregator</RouterLink>
        <div class="flex gap-3 text-sm">
          <RouterLink to="/" class="hover:underline">Вакансии</RouterLink>
          <RouterLink to="/tracker" class="hover:underline">Трекер</RouterLink>
          <RouterLink to="/analytics" class="hover:underline">Аналитика</RouterLink>
          <RouterLink to="/cv-roast" class="hover:underline">CV-прожарка</RouterLink>
          <RouterLink to="/profile" class="hover:underline">Профиль</RouterLink>
        </div>
        <div class="ml-auto flex items-center gap-3">
          <RouterLink v-if="!auth.isAuthenticated" to="/login" class="text-sm hover:underline">Войти</RouterLink>
          <button v-else class="text-sm hover:underline" @click="logout">Выйти</button>
          <button
            class="rounded-md border border-gray-300 dark:border-gray-700 px-3 py-1 text-sm leading-none"
            aria-label="Переключить тему"
            @click="theme.toggle()"
          >
            {{ theme.theme === 'dark' ? 'Светлая' : 'Тёмная' }}
          </button>
        </div>
      </nav>
    </header>

    <main class="mx-auto w-full max-w-5xl flex-1 px-4 py-6">
      <!-- VacanciesView держим живой: при возврате не перезапрашиваем список
           (иначе каждое возвращение тратит дневной лимit просмотров Free). -->
      <RouterView v-slot="{ Component }">
        <KeepAlive include="VacanciesView">
          <component :is="Component" />
        </KeepAlive>
      </RouterView>
    </main>
  </div>
</template>
