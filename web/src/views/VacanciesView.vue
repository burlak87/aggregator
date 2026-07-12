<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { fetchVacancies, saveSearch, updateNotifications, type Vacancy, type VacancyQuery } from '@/api/client'
import VacancyCard from '@/components/VacancyCard.vue'
import { useAuthStore } from '@/stores/auth'

// Имя нужно для <KeepAlive include="VacanciesView"> в App.vue.
defineOptions({ name: 'VacanciesView' })

const PER_PAGE = 10
const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const POPULAR_STACKS = ['golang', 'python', 'java', 'javascript', 'typescript', 'go', 'rust', 'php']
const SOURCES = [
  'hh.ru',
  'career.habr.com',
  'getmatch.ru',
  'geekjob.ru',
  'remoteok.com',
  'weworkremotely.com',
  'jobspresso.co',
  'remote.co',
  'arc.dev',
  'golangprojects.com',
  'superjob.ru',
  'rabota.ru',
  'zarplata.ru',
  'rabota.by',
  'belmeta.com',
  'enbek.kz',
  'gorodrabot.kz',
  'work.ua',
  'praca.by',
  'jobs.devby.io',
]

// Значения совпадают с классификатором бэкенда (service/classify.go).
const SPECIALIZATIONS: Record<string, string> = {
  development: 'Разработка',
  qa: 'Тестирование (QA)',
  devops: 'DevOps / SRE',
  analytics: 'Аналитика',
  data: 'Data / ML',
  design: 'Дизайн',
  modeling: 'Моделирование / 3D',
  management: 'Менеджмент',
  marketing: 'Маркетинг',
  hr: 'HR / Рекрутинг',
  support: 'Поддержка',
}

const INDUSTRIES: Record<string, string> = {
  fintech: 'Финтех / банки',
  crypto: 'Крипто / Web3',
  gamedev: 'Геймдев',
  ecommerce: 'E-commerce / ритейл',
  edtech: 'EdTech / образование',
  healthtech: 'HealthTech / медицина',
  telecom: 'Телеком',
  logistics: 'Логистика',
  realestate: 'Недвижимость',
  it_services: 'IT-услуги / аутсорс',
  media: 'Медиа / реклама',
}

const vacancies = ref<Vacancy[]>([])
const total = ref(0)
const loading = ref(false)
const error = ref('')
const alertMessage = ref('')
const savingAlert = ref(false)

const filters = reactive({
  q: '',
  company: '',
  source: '',
  stacks: [] as string[],
  market: 'cis',
  work_format: '',
  level: '',
  specialization: '',
  industry: '',
  relocation: false,
  salary_min: null as number | null,
  rank_min: null as number | null,
  sort_by: 'published_at',
  page: 1,
})

let applyingRouteQuery = false

onMounted(() => {
  applyRouteQuery()
  load()
})

// при изменении любого фильтра (кроме страницы) сбрасываем на первую страницу
watch(
  () => [
    filters.stacks.length,
    filters.market,
    filters.work_format,
    filters.level,
    filters.specialization,
    filters.industry,
    filters.relocation,
    filters.source,
    filters.sort_by,
  ],
  () => {
    if (applyingRouteQuery) return
    filters.page = 1
    load()
  },
)

// текстовый поиск и зарплата — с дебаунсом, чтобы не дёргать API на каждый символ
let debounceTimer: ReturnType<typeof setTimeout> | undefined
watch(
  () => [filters.q, filters.company, filters.salary_min, filters.rank_min],
  () => {
    if (applyingRouteQuery) return
    clearTimeout(debounceTimer)
    debounceTimer = setTimeout(() => {
      filters.page = 1
      load()
    }, 400)
  },
)

watch(() => filters.page, () => {
  if (applyingRouteQuery) return
  load()
})

watch(
  () => route.fullPath,
  () => {
    if (route.path !== '/vacancies') return
    applyRouteQuery()
    load()
  },
)

function queryString(key: string) {
  const value = route.query[key]
  if (Array.isArray(value)) return value[0] ?? ''
  return value ?? ''
}

function queryArray(...keys: string[]) {
  return keys.flatMap((key) => {
    const value = route.query[key]
    if (Array.isArray(value)) return value.filter(Boolean) as string[]
    if (!value) return []
    return String(value)
      .split(',')
      .map((item) => item.trim())
      .filter(Boolean)
  })
}

function queryNumber(key: string) {
  const n = Number(queryString(key))
  return Number.isFinite(n) && n > 0 ? n : null
}

function queryBool(key: string) {
  return ['1', 'true', 'yes'].includes(String(queryString(key)).toLowerCase())
}

function applyRouteQuery() {
  applyingRouteQuery = true
  filters.q = queryString('q')
  filters.company = queryString('company')
  filters.source = queryString('source')
  filters.stacks = queryArray('stack', 'stack[]')
  filters.market = queryString('market') || 'cis'
  filters.work_format = queryString('work_format')
  filters.level = queryString('level')
  filters.specialization = queryString('specialization')
  filters.industry = queryString('industry')
  filters.relocation = queryBool('relocation')
  filters.salary_min = queryNumber('salary_min')
  filters.rank_min = queryNumber('rank_min')
  filters.sort_by = queryString('sort_by') || 'published_at'
  filters.page = queryNumber('page') ?? 1
  applyingRouteQuery = false
}

const activeFilterLabel = computed(() => {
  const parts = []
  if (filters.q.trim()) parts.push(`поиск: ${filters.q.trim()}`)
  if (filters.company.trim()) parts.push(`компания: ${filters.company.trim()}`)
  if (filters.source) parts.push(`источник: ${filters.source}`)
  if (filters.stacks.length) parts.push(`стек: ${filters.stacks.join(', ')}`)
  if (filters.level) parts.push(`уровень: ${filters.level}`)
  if (filters.specialization) parts.push(`специализация: ${SPECIALIZATIONS[filters.specialization] ?? filters.specialization}`)
  if (filters.industry) parts.push(`индустрия: ${INDUSTRIES[filters.industry] ?? filters.industry}`)
  if (filters.work_format) parts.push(`формат: ${filters.work_format}`)
  if (filters.salary_min) parts.push(`зарплата от ${filters.salary_min}`)
  if (filters.rank_min) parts.push(`рейтинг от ${filters.rank_min}`)
  if (filters.relocation) parts.push('релокация')
  return parts.length ? parts.join(' · ') : 'все вакансии'
})

function currentSearchURL() {
  const params = new URLSearchParams()
  if (filters.q.trim()) params.set('q', filters.q.trim())
  if (filters.company.trim()) params.set('company', filters.company.trim())
  if (filters.source) params.set('source', filters.source)
  filters.stacks.forEach((s) => params.append('stack', s))
  if (filters.market) params.set('market', filters.market)
  if (filters.work_format) params.set('work_format', filters.work_format)
  if (filters.level) params.set('level', filters.level)
  if (filters.specialization) params.set('specialization', filters.specialization)
  if (filters.industry) params.set('industry', filters.industry)
  if (filters.relocation) params.set('relocation', 'true')
  if (filters.salary_min) params.set('salary_min', String(filters.salary_min))
  if (filters.rank_min) params.set('rank_min', String(filters.rank_min))
  if (filters.sort_by) params.set('sort_by', filters.sort_by)
  const qs = params.toString()
  return qs ? `/vacancies?${qs}` : '/vacancies'
}

function currentSearchQuery(): Record<string, unknown> {
  return {
    q: filters.q.trim() || undefined,
    company: filters.company.trim() || undefined,
    source: filters.source || undefined,
    stack: filters.stacks,
    market: filters.market,
    work_format: filters.work_format || undefined,
    level: filters.level || undefined,
    specialization: filters.specialization || undefined,
    industry: filters.industry || undefined,
    relocation: filters.relocation || undefined,
    salary_min: filters.salary_min || undefined,
    rank_min: filters.rank_min || undefined,
    sort_by: filters.sort_by || undefined,
  }
}

async function subscribeToCurrentFilter() {
  alertMessage.value = ''
  if (!auth.isAuthenticated) {
    router.push('/login')
    return
  }

  savingAlert.value = true
  try {
    await updateNotifications({ weekly_vacancies: true })
    const url = currentSearchURL()
    await saveSearch({
      label: activeFilterLabel.value,
      url,
      query: currentSearchQuery(),
      email: true,
      telegram: false,
    })
    const saved = JSON.parse(localStorage.getItem('saved_searches') || '[]') as { label: string; url: string; created_at: string }[]
    const next = [
      { label: activeFilterLabel.value, url, created_at: new Date().toISOString() },
      ...saved.filter((item) => item.url !== url),
    ].slice(0, 10)
    localStorage.setItem('saved_searches', JSON.stringify(next))
    alertMessage.value = 'Фильтр сохранён. Email-алерты включены; Telegram можно подключить через вход Telegram.'
  } catch {
    alertMessage.value = 'Не удалось включить алерты. Проверьте авторизацию.'
  } finally {
    savingAlert.value = false
  }
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    const q: VacancyQuery = {
      q: filters.q.trim() || undefined,
      company: filters.company.trim() || undefined,
      source: filters.source || undefined,
      stack: filters.stacks,
      market: filters.market,
      work_format: filters.work_format || undefined,
      level: filters.level || undefined,
      specialization: filters.specialization || undefined,
      industry: filters.industry || undefined,
      relocation: filters.relocation || undefined,
      salary_min: filters.salary_min || undefined,
      rank_min: filters.rank_min || undefined,
      sort_by: filters.sort_by,
      page: filters.page,
      per_page: PER_PAGE,
    }
    const res = await fetchVacancies(q)
    vacancies.value = res.data
    total.value = res.total
  } catch (e: any) {
    if (e?.response?.status === 429) {
      error.value = 'Дневной лимит просмотров исчерпан (15/день на Free). Оформите Premium для безлимитного доступа.'
    } else {
      error.value = 'Не удалось загрузить вакансии (бэкенд недоступен?)'
    }
    vacancies.value = []
    total.value = 0
  } finally {
    loading.value = false
  }
}

function toggleStack(s: string) {
  const i = filters.stacks.indexOf(s)
  if (i === -1) filters.stacks.push(s)
  else filters.stacks.splice(i, 1)
}

function totalPages() {
  return Math.max(1, Math.ceil(total.value / PER_PAGE))
}

function pageRangeLabel() {
  if (total.value === 0) return ''
  const from = (filters.page - 1) * PER_PAGE + 1
  const to = Math.min(filters.page * PER_PAGE, total.value)
  return `${from.toLocaleString('ru-RU')}–${to.toLocaleString('ru-RU')} из ${total.value.toLocaleString('ru-RU')}`
}

// «1 вакансия, 2 вакансии, 5 вакансий»
function vacanciesLabel(n: number) {
  const mod10 = n % 10
  const mod100 = n % 100
  if (mod10 === 1 && mod100 !== 11) return 'вакансия'
  if (mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14)) return 'вакансии'
  return 'вакансий'
}
</script>

<template>
  <div class="grid gap-6 md:grid-cols-[220px_1fr]">
    <!-- Панель фильтров -->
    <aside class="space-y-5">
      <div>
        <label class="text-xs font-semibold uppercase text-gray-500 mb-2 block">Поиск</label>
        <input
          v-model="filters.q"
          type="search"
          placeholder="Название или компания…"
          class="w-full rounded-md border border-gray-300 dark:border-gray-700 bg-transparent px-2 py-1 text-sm"
        />
      </div>

      <div>
        <label class="text-xs font-semibold uppercase text-gray-500 mb-2 block">Компания</label>
        <input
          v-model="filters.company"
          type="search"
          placeholder="Например, Яндекс"
          class="w-full rounded-md border border-gray-300 dark:border-gray-700 bg-transparent px-2 py-1 text-sm"
        />
      </div>

      <div>
        <label class="text-xs font-semibold uppercase text-gray-500 mb-2 block">Источник</label>
        <select
          v-model="filters.source"
          class="w-full rounded-md border border-gray-300 dark:border-gray-700 bg-transparent px-2 py-1 text-sm"
        >
          <option value="">Любой</option>
          <option v-for="source in SOURCES" :key="source" :value="source">{{ source }}</option>
        </select>
      </div>

      <div>
        <div class="text-xs font-semibold uppercase text-gray-500 mb-2">Рынок</div>
        <div class="inline-flex rounded-md border border-gray-300 dark:border-gray-700 overflow-hidden">
          <button
            class="px-3 py-1 text-sm"
            :class="filters.market === 'cis' ? 'bg-blue-600 text-white' : ''"
            @click="filters.market = 'cis'"
          >
            СНГ
          </button>
          <button
            class="px-3 py-1 text-sm"
            :class="filters.market === 'global' ? 'bg-blue-600 text-white' : ''"
            @click="filters.market = 'global'"
          >
            Глобальный
          </button>
        </div>
      </div>

      <div>
        <div class="text-xs font-semibold uppercase text-gray-500 mb-2">Стек</div>
        <div class="flex flex-wrap gap-1.5">
          <button
            v-for="s in POPULAR_STACKS"
            :key="s"
            class="rounded-full px-2.5 py-1 text-xs border"
            :class="
              filters.stacks.includes(s)
                ? 'bg-blue-600 text-white border-blue-600'
                : 'border-gray-300 dark:border-gray-700'
            "
            @click="toggleStack(s)"
          >
            {{ s }}
          </button>
        </div>
      </div>

      <div>
        <label class="text-xs font-semibold uppercase text-gray-500 mb-2 block">Формат</label>
        <select
          v-model="filters.work_format"
          class="w-full rounded-md border border-gray-300 dark:border-gray-700 bg-transparent px-2 py-1 text-sm"
        >
          <option value="">Любой</option>
          <option value="remote">Удалённо</option>
          <option value="office">Офис</option>
          <option value="hybrid">Гибрид</option>
        </select>
      </div>

      <div>
        <label class="text-xs font-semibold uppercase text-gray-500 mb-2 block">Уровень</label>
        <select
          v-model="filters.level"
          class="w-full rounded-md border border-gray-300 dark:border-gray-700 bg-transparent px-2 py-1 text-sm"
        >
          <option value="">Любой</option>
          <option value="junior">Junior</option>
          <option value="middle">Middle</option>
          <option value="senior">Senior</option>
          <option value="lead">Lead</option>
        </select>
      </div>

      <div>
        <label class="text-xs font-semibold uppercase text-gray-500 mb-2 block">Специализация</label>
        <select
          v-model="filters.specialization"
          class="w-full rounded-md border border-gray-300 dark:border-gray-700 bg-transparent px-2 py-1 text-sm"
        >
          <option value="">Любая</option>
          <option v-for="(label, key) in SPECIALIZATIONS" :key="key" :value="key">{{ label }}</option>
        </select>
      </div>

      <div>
        <label class="text-xs font-semibold uppercase text-gray-500 mb-2 block">Индустрия</label>
        <select
          v-model="filters.industry"
          class="w-full rounded-md border border-gray-300 dark:border-gray-700 bg-transparent px-2 py-1 text-sm"
        >
          <option value="">Любая</option>
          <option v-for="(label, key) in INDUSTRIES" :key="key" :value="key">{{ label }}</option>
        </select>
      </div>

      <div>
        <label class="text-xs font-semibold uppercase text-gray-500 mb-2 block">Зарплата от</label>
        <input
          v-model.number="filters.salary_min"
          type="number"
          min="0"
          step="10000"
          placeholder="например, 150000"
          class="w-full rounded-md border border-gray-300 dark:border-gray-700 bg-transparent px-2 py-1 text-sm"
        />
      </div>

      <div>
        <label class="text-xs font-semibold uppercase text-gray-500 mb-2 block">Рейтинг от</label>
        <input
          v-model.number="filters.rank_min"
          type="number"
          min="0"
          max="100"
          step="5"
          placeholder="например, 70"
          class="w-full rounded-md border border-gray-300 dark:border-gray-700 bg-transparent px-2 py-1 text-sm"
        />
      </div>

      <label class="flex items-center gap-2 text-sm cursor-pointer">
        <input v-model="filters.relocation" type="checkbox" class="rounded" />
        Помощь с релокацией
      </label>
    </aside>

    <!-- Список -->
    <section>
      <div class="flex items-center justify-between mb-4 gap-3">
        <div>
          <h1 class="text-2xl font-bold">Вакансии</h1>
          <!-- Счётчик результатов под текущий фильтр -->
          <p v-if="!loading && !error" class="text-sm text-gray-500 mt-0.5">
            Найдено {{ total.toLocaleString('ru-RU') }} {{ vacanciesLabel(total) }}
          </p>
          <p v-if="alertMessage" class="mt-1 text-sm text-emerald-600 dark:text-emerald-400">{{ alertMessage }}</p>
        </div>
        <div class="flex flex-wrap justify-end gap-2">
          <button
            class="rounded-md border border-emerald-500 px-3 py-1 text-sm font-medium text-emerald-700 disabled:opacity-40 dark:text-emerald-300"
            :disabled="savingAlert"
            @click="subscribeToCurrentFilter"
          >
            {{ savingAlert ? 'Сохраняем…' : 'Подписаться на фильтр' }}
          </button>
          <select
            v-model="filters.sort_by"
            class="rounded-md border border-gray-300 dark:border-gray-700 bg-transparent px-2 py-1 text-sm"
          >
            <option value="published_at">По дате</option>
            <option value="salary">По зарплате</option>
            <option value="rank">По рангу</option>
          </select>
        </div>
      </div>

      <p v-if="loading" class="text-gray-500">Загрузка…</p>
      <p v-else-if="error" class="text-amber-600 dark:text-amber-400">{{ error }}</p>
      <p v-else-if="vacancies.length === 0" class="text-gray-500">Ничего не найдено.</p>

      <div v-else class="grid gap-3 sm:grid-cols-2">
        <VacancyCard
          v-for="v in vacancies"
          :key="v.id"
          :vacancy="v"
          featured
        />
      </div>

      <!-- Пагинация -->
      <div v-if="!loading && total > 0" class="flex items-center justify-center gap-4 mt-6">
        <button
          class="rounded-md border border-gray-300 dark:border-gray-700 px-3 py-1 text-sm disabled:opacity-40"
          :disabled="filters.page <= 1"
          @click="filters.page--"
        >
          ← Назад
        </button>
        <span class="text-sm text-gray-500">
          Страница {{ filters.page }} · {{ pageRangeLabel() }}
        </span>
        <button
          class="rounded-md border border-gray-300 dark:border-gray-700 px-3 py-1 text-sm disabled:opacity-40"
          :disabled="filters.page >= totalPages()"
          @click="filters.page++"
        >
          Вперёд →
        </button>
      </div>
    </section>
  </div>
</template>
