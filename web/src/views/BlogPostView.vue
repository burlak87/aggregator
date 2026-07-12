<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import { blogPosts } from '@/data/blogPosts'

const route = useRoute()
const post = computed(() => blogPosts.find((p) => p.slug === route.params.slug))
</script>

<template>
  <article v-if="post" class="mx-auto max-w-3xl">
    <RouterLink to="/blog" class="text-sm text-emerald-600 hover:underline">Блог</RouterLink>
    <div class="mt-5 border-b border-gray-200 pb-6 dark:border-gray-800">
      <div class="text-sm text-gray-500">{{ post.category }} · {{ post.minutes }} мин</div>
      <h1 class="mt-3 text-3xl font-bold leading-tight">{{ post.title }}</h1>
      <p class="mt-3 text-lg text-gray-600 dark:text-gray-400">{{ post.description }}</p>
    </div>

    <div class="mt-7 space-y-5 text-base leading-7 text-gray-700 dark:text-gray-300">
      <p v-for="paragraph in post.content" :key="paragraph">{{ paragraph }}</p>
    </div>

    <div class="mt-8 border border-gray-200 p-5 dark:border-gray-800">
      <h2 class="font-semibold">Следующий шаг</h2>
      <p class="mt-2 text-sm text-gray-600 dark:text-gray-400">
        Примените это к реальным вакансиям: сохраните фильтр, проверьте рейтинг и запустите AI-разбор перед откликом.
      </p>
      <RouterLink to="/vacancies" class="mt-4 inline-block rounded-md bg-blue-600 px-4 py-2 text-sm font-semibold text-white">
        Перейти к вакансиям
      </RouterLink>
    </div>
  </article>

  <section v-else class="max-w-xl">
    <h1 class="text-2xl font-bold">Статья не найдена</h1>
    <RouterLink to="/blog" class="mt-4 inline-block text-emerald-600 hover:underline">Вернуться в блог</RouterLink>
  </section>
</template>
