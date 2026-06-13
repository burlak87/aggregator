<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { fetchVacancies, type Vacancy } from '@/api/client'

const vacancies = ref<Vacancy[]>([])
const loading = ref(false)
const error = ref('')

onMounted(load)

async function load() {
  loading.value = true
  error.value = ''
  try {
    const res = await fetchVacancies({ market: 'cis', per_page: 20 })
    vacancies.value = res.data
  } catch (e) {
    error.value = 'Не удалось загрузить вакансии (бэкенд недоступен?)'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <section>
    <h1 class="text-2xl font-bold mb-4">Вакансии</h1>

    <p v-if="loading" class="text-gray-500">Загрузка…</p>
    <p v-else-if="error" class="text-amber-600 dark:text-amber-400">{{ error }}</p>
    <p v-else-if="vacancies.length === 0" class="text-gray-500">Вакансий пока нет.</p>

    <ul v-else class="grid gap-3">
      <li
        v-for="v in vacancies"
        :key="v.id"
        class="rounded-lg border border-gray-200 dark:border-gray-800 p-4 hover:shadow-sm"
      >
        <RouterLink :to="`/vacancies/${v.id}`" class="font-semibold hover:underline">
          {{ v.title }}
        </RouterLink>
        <div class="text-sm text-gray-600 dark:text-gray-400">
          {{ v.company || 'Без компании' }} · {{ v.location || '—' }}
        </div>
        <div v-if="v.salary || v.salary_max" class="text-sm mt-1">
          {{ v.salary || '' }}<span v-if="v.salary && v.salary_max"> – </span>{{ v.salary_max || '' }}
          {{ v.currency }}
        </div>
      </li>
    </ul>
  </section>
</template>
