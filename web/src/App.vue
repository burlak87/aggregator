<script setup lang="ts">
import { RouterLink, RouterView, useRoute, useRouter } from 'vue-router'
import { useThemeStore } from './stores/theme'
import { useAuthStore } from './stores/auth'
import { footerGroups } from './data/seoCategories'
import { brand } from './config/brand'

const theme = useThemeStore()
const auth = useAuthStore()
const route = useRoute()
const router = useRouter()

function logout() {
  auth.logout()
  router.push('/')
}
</script>

<template>
  <div class="min-h-screen flex flex-col">
    <header class="border-b border-[#d8d0c1] bg-[#fbf7ed] dark:border-[#243447] dark:bg-[#101820]">
      <nav class="mx-auto max-w-5xl px-4 py-3 flex items-center gap-4">
        <RouterLink to="/" class="font-bold text-lg text-[#123b73] dark:text-[#7fb7e8]">{{ brand.name }}</RouterLink>
        <div class="flex flex-wrap items-center gap-2 text-sm">
          <RouterLink
            to="/ai"
            class="inline-flex min-h-8 items-center rounded-full border border-[#64c7e8] bg-[#123b73] px-3 font-semibold text-white shadow-sm hover:bg-[#0d2d57] dark:border-[#7dd7f2]/50 dark:bg-[#1d4f86] dark:hover:bg-[#24629f]"
          >
            {{ route.path === '/ai' ? 'ИИ-разбор вакансии' : 'ИИ-разбор' }}
          </RouterLink>
          <RouterLink :to="auth.isAuthenticated ? '/' : '/vacancies'" class="inline-flex min-h-8 items-center hover:underline">Вакансии</RouterLink>
          <RouterLink to="/sources" class="inline-flex min-h-8 items-center hover:underline">Источники</RouterLink>
          <RouterLink v-if="auth.isAuthenticated" to="/tracker" class="inline-flex min-h-8 items-center hover:underline">Трекер</RouterLink>
          <RouterLink to="/analytics" class="inline-flex min-h-8 items-center hover:underline">Аналитика</RouterLink>
          <RouterLink v-if="auth.isAuthenticated" to="/auto-apply" class="inline-flex min-h-8 items-center hover:underline">Автоотклики</RouterLink>
          <RouterLink to="/telegram" class="inline-flex min-h-8 items-center hover:underline">Telegram</RouterLink>
          <RouterLink to="/cv-roast" class="inline-flex min-h-8 items-center hover:underline">CV-прожарка</RouterLink>
          <RouterLink v-if="auth.isAuthenticated" to="/profile" class="inline-flex min-h-8 items-center hover:underline">Профиль</RouterLink>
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

    <main class="mx-auto w-full max-w-5xl flex-1 px-4 py-6 min-h-[calc(100vh-57px)]">
      <!-- VacanciesView держим живой: при возврате не перезапрашиваем список
           (иначе каждое возвращение тратит дневной лимит просмотров бесплатного доступа). -->
      <RouterView v-slot="{ Component }">
        <KeepAlive include="VacanciesView">
          <component :is="Component" />
        </KeepAlive>
      </RouterView>
    </main>

    <footer class="bg-[#123b73] text-white dark:bg-[#0d1620]">
      <div class="mx-auto max-w-6xl px-4 py-10">
        <div class="border-b border-[#64c7e8]/25 pb-8 dark:border-[#2a3a4a]">
          <RouterLink to="/" class="text-xl font-bold">{{ brand.name }}</RouterLink>
        </div>

        <div class="grid gap-x-8 gap-y-7 py-8 sm:grid-cols-2 lg:grid-cols-4 xl:grid-cols-7">
          <div v-for="group in footerGroups" :key="group.title">
            <h2 class="text-xs font-semibold uppercase text-[#64c7e8] dark:text-[#7dd7f2]">{{ group.title }}</h2>
            <div class="mt-3 space-y-2">
              <RouterLink
                v-for="link in group.links"
                :key="link.to"
                :to="link.to"
                class="block text-sm leading-snug text-[#dbeafe] hover:text-white dark:text-[#aeb8c4] dark:hover:text-[#eef4f8]"
              >
                {{ link.label }}
              </RouterLink>
            </div>
          </div>
        </div>

        <div class="flex flex-col gap-2 border-t border-[#64c7e8]/25 pt-5 text-xs text-[#dbeafe] sm:flex-row sm:items-center sm:justify-between dark:border-[#2a3a4a] dark:text-[#aeb8c4]">
          <span>© 2026 {{ brand.name }}</span>
          <span>Вакансии, рейтинг, ИИ-анализ и аналитика зарплат для IT-рынка.</span>
        </div>
      </div>
    </footer>
  </div>
</template>
