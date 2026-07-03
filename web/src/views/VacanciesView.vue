<script setup lang="ts">
import { onMounted, reactive, ref, watch } from 'vue'
import { fetchVacancies, type Vacancy, type VacancyQuery } from '@/api/client'
import VacancyCard from '@/components/VacancyCard.vue'

// Имя нужно для <KeepAlive include="VacanciesView"> в App.vue.
defineOptions({ name: 'VacanciesView' })

const PER_PAGE = 12
const POPULAR_STACKS = ['golang', 'python', 'java', 'javascript', 'typescript', 'go', 'rust', 'php']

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

const filters = reactive({
  q: '',
  stacks: [] as string[],
  market: 'cis',
  work_format: '',
  level: '',
  specialization: '',
  industry: '',
  relocation: false,
  salary_min: null as number | null,
  sort_by: 'published_at',
  page: 1,
})

onMounted(load)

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
    filters.sort_by,
  ],
  () => {
    filters.page = 1
    load()
  },
)

// текстовый поиск и зарплата — с дебаунсом, чтобы не дёргать API на каждый символ
let debounceTimer: ReturnType<typeof setTimeout> | undefined
watch(
  () => [filters.q, filters.salary_min],
  () => {
    clearTimeout(debounceTimer)
    debounceTimer = setTimeout(() => {
      filters.page = 1
      load()
    }, 400)
  },
)

watch(() => filters.page, load)

async function load() {
  loading.value = true
  error.value = ''
  try {
    const q: VacancyQuery = {
      q: filters.q.trim() || undefined,
      stack: filters.stacks,
      market: filters.market,
      work_format: filters.work_format || undefined,
      level: filters.level || undefined,
      specialization: filters.specialization || undefined,
      industry: filters.industry || undefined,
      relocation: filters.relocation || undefined,
      salary_min: filters.salary_min || undefined,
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
        </div>
        <select
          v-model="filters.sort_by"
          class="rounded-md border border-gray-300 dark:border-gray-700 bg-transparent px-2 py-1 text-sm"
        >
          <option value="published_at">По дате</option>
          <option value="salary">По зарплате</option>
          <option value="rank">По рангу</option>
        </select>
      </div>

      <p v-if="loading" class="text-gray-500">Загрузка…</p>
      <p v-else-if="error" class="text-amber-600 dark:text-amber-400">{{ error }}</p>
      <p v-else-if="vacancies.length === 0" class="text-gray-500">Ничего не найдено.</p>

      <div v-else class="grid gap-3 sm:grid-cols-2">
        <VacancyCard v-for="v in vacancies" :key="v.id" :vacancy="v" />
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
        <span class="text-sm text-gray-500">{{ filters.page }} / {{ totalPages() }}</span>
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
