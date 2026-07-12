<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import { seoCategories } from '@/data/seoCategories'

const route = useRoute()

const category = computed(() => seoCategories.find((c) => c.slug === route.params.slug))
</script>

<template>
  <section v-if="category" class="max-w-3xl space-y-6">
    <div>
      <p class="text-sm uppercase text-emerald-600">Категорийная страница</p>
      <h1 class="mt-2 text-4xl font-bold">{{ category.title }}</h1>
      <p class="mt-4 text-lg text-gray-600 dark:text-gray-400">{{ category.description }}</p>
    </div>

    <div class="flex flex-wrap gap-2">
      <span
        v-for="filter in category.filters"
        :key="filter"
        class="rounded-full border border-gray-300 dark:border-gray-700 px-3 py-1 text-sm"
      >
        {{ filter }}
      </span>
    </div>

    <div class="grid gap-4 md:grid-cols-3">
      <div class="border border-gray-200 dark:border-gray-800 p-4">
        <div class="text-2xl font-bold">Рейтинг</div>
        <p class="mt-2 text-sm text-gray-600 dark:text-gray-400">Сортировка по качеству, свежести, зарплате и полноте описания.</p>
      </div>
      <div class="border border-gray-200 dark:border-gray-800 p-4">
        <div class="text-2xl font-bold">AI</div>
        <p class="mt-2 text-sm text-gray-600 dark:text-gray-400">fit_score, красные флаги и недостающие навыки перед откликом.</p>
      </div>
      <div class="border border-gray-200 dark:border-gray-800 p-4">
        <div class="text-2xl font-bold">Данные</div>
        <p class="mt-2 text-sm text-gray-600 dark:text-gray-400">Зарплатная аналитика по стекам и экспорт для сравнения офферов.</p>
      </div>
    </div>

    <div class="flex flex-wrap gap-3">
      <RouterLink :to="category.target_url || '/vacancies'" class="rounded-md bg-blue-600 px-4 py-2 text-sm text-white">
        {{ category.cta }}
      </RouterLink>
      <RouterLink to="/register" class="rounded-md border border-blue-200 px-4 py-2 text-sm text-blue-700 dark:border-blue-800 dark:text-blue-300">
        Сохранить поиск
      </RouterLink>
      <RouterLink to="/" class="rounded-md border border-gray-300 dark:border-gray-700 px-4 py-2 text-sm">
        На главную
      </RouterLink>
    </div>
  </section>

  <section v-else class="max-w-2xl">
    <h1 class="text-3xl font-bold">Подборка не найдена</h1>
    <RouterLink to="/" class="mt-4 inline-block text-blue-600 hover:underline">Вернуться на главную</RouterLink>
  </section>
</template>
