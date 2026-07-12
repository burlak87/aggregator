<script setup lang="ts">
import { onMounted, ref, useTemplateRef, nextTick } from 'vue'
import { RouterLink } from 'vue-router'
import Chart from 'chart.js/auto'
import { downloadAnalyticsExport, fetchSalaries, fetchTrends, type SkillTrend } from '@/api/client'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()

const STACKS = ['golang', 'python', 'java', 'javascript', 'typescript']
const period = ref('30d')
const market = ref('cis')
const country = ref('')
const level = ref('')
const position = ref('')

const loading = ref(false)
const paywall = ref(false)
const error = ref('')

const salaryByStack = ref<{ stack: string; avg: number }[]>([])
const trends = ref<SkillTrend[]>([])

const salaryCanvas = useTemplateRef<HTMLCanvasElement>('salaryCanvas')
const trendCanvas = useTemplateRef<HTMLCanvasElement>('trendCanvas')
let salaryChart: Chart | null = null
let trendChart: Chart | null = null

onMounted(load)

async function load() {
  if (!auth.isAuthenticated) {
    paywall.value = true
    return
  }
  loading.value = true
  error.value = ''
  paywall.value = false
  try {
    const stats = await Promise.all(
      STACKS.map((s) =>
        fetchSalaries({
          stack: s,
          market: market.value,
          country: country.value,
          level: level.value,
          position: position.value,
        }),
      ),
    )
    salaryByStack.value = STACKS.map((s, i) => ({ stack: s, avg: stats[i].avg_salary }))
    trends.value = await fetchTrends(period.value)
    await nextTick()
    renderCharts()
  } catch (e: unknown) {
    const status = (e as { response?: { status?: number } })?.response?.status
    if (status === 403) {
      paywall.value = true
    } else {
      error.value = 'Не удалось загрузить аналитику'
    }
  } finally {
    loading.value = false
  }
}

function renderCharts() {
  salaryChart?.destroy()
  trendChart?.destroy()

  if (salaryCanvas.value) {
    salaryChart = new Chart(salaryCanvas.value, {
      type: 'bar',
      data: {
        labels: salaryByStack.value.map((s) => s.stack),
        datasets: [{ label: 'Средняя зарплата', data: salaryByStack.value.map((s) => s.avg), backgroundColor: '#2563eb' }],
      },
      options: { responsive: true, plugins: { legend: { display: false } } },
    })
  }
  if (trendCanvas.value) {
    const top = trends.value.slice(0, 10)
    trendChart = new Chart(trendCanvas.value, {
      type: 'bar',
      data: {
        labels: top.map((t) => t.skill),
        datasets: [{ label: 'Спрос (вакансий)', data: top.map((t) => t.count), backgroundColor: '#16a34a' }],
      },
      options: { responsive: true, plugins: { legend: { display: false } } },
    })
  }
}

function exportCSV() {
  return downloadAnalyticsExport('csv', exportQuery())
}

function exportPDF() {
  return downloadAnalyticsExport('pdf', exportQuery())
}

function exportQuery() {
  return {
    stack: '',
    market: market.value,
    country: country.value,
    level: level.value,
    position: position.value,
    period: period.value,
  }
}
</script>

<template>
  <section class="min-h-[calc(100vh-105px)]">
    <div class="mb-6 border border-[#d8d0c1] bg-[#fbf7ed] p-6 dark:border-[#2a3a4a] dark:bg-[#172331]">
      <p class="text-xs font-semibold uppercase tracking-wide text-[#2f8f62] dark:text-[#6ed39b]">Salary intelligence</p>
      <h1 class="mt-2 text-3xl font-bold text-[#123b73] dark:text-[#7fb7e8]">Аналитика рынка труда</h1>
      <p class="mt-3 max-w-2xl text-sm leading-6 text-gray-600 dark:text-gray-400">
        Средние зарплаты по стекам, тренды спроса на навыки и экспорт для переговоров о вилке. Первый экран занят рабочим дашбордом, а футер остаётся ниже.
      </p>
    </div>

    <!-- Paywall для Free / неавторизованных -->
    <div
      v-if="paywall"
      class="grid min-h-[420px] place-items-center border border-gray-200 bg-white p-6 text-center dark:border-gray-800 dark:bg-gray-900"
    >
      <div>
        <p class="text-lg font-semibold mb-2">Аналитика доступна на Premium</p>
        <p class="mx-auto mb-4 max-w-md text-gray-500">Зарплаты по стекам и тренды спроса — для подписчиков Premium.</p>
        <RouterLink to="/profile" class="inline-block rounded-md bg-[#123b73] px-4 py-2 text-white text-sm">
          Перейти на Premium
        </RouterLink>
      </div>
    </div>

    <template v-else>
      <div class="flex flex-wrap items-center gap-3 mb-4">
        <select v-model="period" class="rounded-md border border-gray-300 dark:border-gray-700 bg-transparent px-2 py-1 text-sm" @change="load">
          <option value="7d">7 дней</option>
          <option value="30d">30 дней</option>
          <option value="90d">90 дней</option>
        </select>
        <select v-model="market" class="rounded-md border border-gray-300 dark:border-gray-700 bg-transparent px-2 py-1 text-sm" @change="load">
          <option value="cis">СНГ</option>
          <option value="global">Глобальный</option>
        </select>
        <input
          v-model.trim="country"
          type="search"
          placeholder="Страна или город"
          class="rounded-md border border-gray-300 dark:border-gray-700 bg-transparent px-2 py-1 text-sm"
          @change="load"
        />
        <select v-model="level" class="rounded-md border border-gray-300 dark:border-gray-700 bg-transparent px-2 py-1 text-sm" @change="load">
          <option value="">Все уровни</option>
          <option value="junior">Junior</option>
          <option value="middle">Middle</option>
          <option value="senior">Senior</option>
          <option value="lead">Lead</option>
        </select>
        <input
          v-model.trim="position"
          type="search"
          placeholder="Позиция"
          class="rounded-md border border-gray-300 dark:border-gray-700 bg-transparent px-2 py-1 text-sm"
          @change="load"
        />
        <div class="ml-auto flex gap-2">
          <button class="rounded-md border border-gray-300 dark:border-gray-700 px-3 py-1 text-sm" @click="exportCSV">Экспорт CSV</button>
          <button class="rounded-md border border-gray-300 dark:border-gray-700 px-3 py-1 text-sm" @click="exportPDF">Экспорт PDF</button>
        </div>
      </div>

      <p v-if="loading" class="text-gray-500">Загрузка…</p>
      <p v-else-if="error" class="text-amber-600 dark:text-amber-400">{{ error }}</p>

      <div v-else class="grid gap-6 md:grid-cols-2">
        <div class="rounded-lg border border-gray-200 dark:border-gray-800 p-4">
          <div class="font-semibold mb-2 text-sm">Средняя зарплата по стекам</div>
          <canvas ref="salaryCanvas"></canvas>
        </div>
        <div class="rounded-lg border border-gray-200 dark:border-gray-800 p-4">
          <div class="font-semibold mb-2 text-sm">Тренды спроса (топ-10 навыков)</div>
          <canvas ref="trendCanvas"></canvas>
        </div>
      </div>
    </template>
  </section>
</template>
