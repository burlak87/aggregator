<script setup lang="ts">
import { RouterLink } from 'vue-router'
import { blogPosts } from '@/data/blogPosts'
</script>

<template>
  <section class="space-y-8">
    <div class="max-w-2xl">
      <p class="text-sm uppercase text-emerald-600">Блог</p>
      <h1 class="mt-2 text-3xl font-bold">Поиск работы, ATS и зарплатная аналитика</h1>
      <p class="mt-3 text-gray-600 dark:text-gray-400">
        Контентные страницы для органического трафика: разбор вакансий, резюме, алерты и переговоры о зарплате.
      </p>
    </div>

    <div class="grid gap-4 md:grid-cols-2">
      <RouterLink
        v-for="post in blogPosts"
        :key="post.slug"
        :to="`/blog/${post.slug}`"
        class="border border-gray-200 p-5 hover:border-emerald-500 dark:border-gray-800"
      >
        <div class="flex items-center justify-between gap-3 text-xs text-gray-500">
          <span>{{ post.category }}</span>
          <span>{{ post.minutes }} мин</span>
        </div>
        <h2 class="mt-3 text-xl font-semibold">{{ post.title }}</h2>
        <p class="mt-2 text-sm text-gray-600 dark:text-gray-400">{{ post.description }}</p>
      </RouterLink>
    </div>
  </section>
</template>
