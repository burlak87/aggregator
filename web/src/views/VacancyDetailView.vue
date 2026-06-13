<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { fetchVacancy, type Vacancy } from '@/api/client'

const route = useRoute()
const vacancy = ref<Vacancy | null>(null)
const loading = ref(false)
const error = ref('')

onMounted(async () => {
  loading.value = true
  try {
    vacancy.value = await fetchVacancy(String(route.params.id))
  } catch (e) {
    error.value = 'Вакансия не найдена'
  } finally {
    loading.value = false
  }
})
</script>

<template>
  <section>
    <p v-if="loading" class="text-gray-500">Загрузка…</p>
    <p v-else-if="error" class="text-amber-600 dark:text-amber-400">{{ error }}</p>

    <article v-else-if="vacancy">
      <h1 class="text-2xl font-bold">{{ vacancy.title }}</h1>
      <div class="text-gray-600 dark:text-gray-400 mt-1">
        {{ vacancy.company }} · {{ vacancy.location }}
      </div>

      <div v-if="vacancy.skills?.length" class="flex flex-wrap gap-2 mt-3">
        <span
          v-for="s in vacancy.skills"
          :key="s"
          class="rounded-full bg-gray-100 dark:bg-gray-800 px-3 py-1 text-xs"
        >
          {{ s }}
        </span>
      </div>

      <p class="mt-4 whitespace-pre-line">{{ vacancy.description }}</p>

      <a
        v-if="vacancy.url"
        :href="vacancy.url"
        target="_blank"
        rel="noopener"
        class="inline-block mt-4 rounded-md bg-blue-600 px-4 py-2 text-white text-sm"
      >
        Открыть оригинал
      </a>
    </article>

    <p v-else class="text-gray-500">Откройте вакансию из списка.</p>
  </section>
</template>
