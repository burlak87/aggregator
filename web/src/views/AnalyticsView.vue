<script setup lang="ts">
import { onMounted, ref, useTemplateRef, nextTick } from 'vue'
import { RouterLink } from 'vue-router'
import Chart from 'chart.js/auto'
import { jsPDF } from 'jspdf'
import { fetchSalaries, fetchTrends, type SkillTrend } from '@/api/client'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()

const STACKS = ['golang', 'python', 'java', 'javascript', 'typescript']
const period = ref('30d')
const market = ref('cis')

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
    const stats = await Promise.all(STACKS.map((s) => fetchSalaries(s, market.value)))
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
  const rows = [['skill', 'count', 'trend'], ...trends.value.map((t) => [t.skill, String(t.count), t.trend])]
  const csv = rows.map((r) => r.join(',')).join('\n')
  const blob = new Blob([csv], { type: 'text/csv;charset=utf-8' })
  triggerDownload(URL.createObjectURL(blob), 'analytics-trends.csv')
}

function exportPDF() {
  const doc = new jsPDF()
  doc.setFontSize(16)
  doc.text('Аналитика рынка труда', 14, 18)
  doc.setFontSize(11)
  let y = 30
  doc.text('Средняя зарплата по стекам:', 14, y)
  salaryByStack.value.forEach((s) => {
    y += 7
    doc.text(`${s.stack}: ${s.avg.toLocaleString('ru-RU')}`, 18, y)
  })
  y += 10
  doc.text(`Тренды спроса (период ${period.value}):`, 14, y)
  trends.value.slice(0, 10).forEach((t) => {
    y += 7
    doc.text(`${t.skill}: ${t.count} (${t.trend})`, 18, y)
  })
  doc.save('analytics.pdf')
}

function triggerDownload(url: string, filename: string) {
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  a.click()
  URL.revokeObjectURL(url)
}
</script>

<template>
  <section>
    <h1 class="text-2xl font-bold mb-4">Аналитика рынка труда</h1>

    <!-- Paywall для Free / неавторизованных -->
    <div
      v-if="paywall"
      class="rounded-lg border border-gray-200 dark:border-gray-800 p-6 text-center"
    >
      <p class="text-lg font-semibold mb-2">Аналитика доступна на Premium</p>
      <p class="text-gray-500 mb-4">Зарплаты по стекам и тренды спроса — для подписчиков Premium.</p>
      <RouterLink to="/profile" class="inline-block rounded-md bg-blue-600 px-4 py-2 text-white text-sm">
        Перейти на Premium
      </RouterLink>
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
