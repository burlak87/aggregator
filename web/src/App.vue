<script setup lang="ts">
import { RouterLink, RouterView } from 'vue-router'
import { useThemeStore } from './stores/theme'

const theme = useThemeStore()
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
          <RouterLink to="/profile" class="hover:underline">Профиль</RouterLink>
        </div>
        <button
          class="ml-auto rounded-md border border-gray-300 dark:border-gray-700 px-3 py-1 text-sm"
          aria-label="Переключить тему"
          @click="theme.toggle()"
        >
          {{ theme.theme === 'dark' ? '☀️ Светлая' : '🌙 Тёмная' }}
        </button>
      </nav>
    </header>

    <main class="mx-auto w-full max-w-5xl flex-1 px-4 py-6">
      <RouterView />
    </main>
  </div>
</template>
