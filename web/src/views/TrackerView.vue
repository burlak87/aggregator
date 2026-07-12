<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import {
  fetchApplications,
  updateApplicationStatus,
  deleteApplication,
  downloadApplicationsCSV,
  downloadInterviewsICS,
  fetchCalendarFeed,
  resetCalendarFeed,
  setInterviewDate,
  type Application,
  type ApplicationStatus,
} from '@/api/client'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()

const columns: { status: ApplicationStatus; title: string }[] = [
  { status: 'sent', title: 'Отправлено' },
  { status: 'viewed', title: 'Просмотрено' },
  { status: 'interview', title: 'Собеседование' },
  { status: 'offer', title: 'Оффер' },
  { status: 'rejected', title: 'Отклонено' },
]

const apps = ref<Application[]>([])
const slotsLeft = ref(0)
const freeLimit = ref(5)
const loading = ref(false)
const error = ref('')
const dragId = ref<string | null>(null)
const calendarFeedUrl = ref('')
const calendarMessage = ref('')

onMounted(load)

async function load() {
  if (!auth.isAuthenticated) {
    error.value = 'Войдите, чтобы увидеть трекер откликов'
    return
  }
  loading.value = true
  error.value = ''
  try {
    const res = await fetchApplications()
    apps.value = res.data
    slotsLeft.value = res.slots_left
    freeLimit.value = res.free_limit
  } catch {
    error.value = 'Не удалось загрузить трекер'
  } finally {
    loading.value = false
  }
}

function byStatus(status: ApplicationStatus) {
  return apps.value.filter((a) => a.status === status)
}

const usedSlots = computed(() => freeLimit.value - slotsLeft.value)

function onDragStart(id: string) {
  dragId.value = id
}

async function onDrop(status: ApplicationStatus) {
  const id = dragId.value
  dragId.value = null
  if (!id) return
  const app = apps.value.find((a) => a.id === id)
  if (!app || app.status === status) return

  const prev = app.status
  app.status = status // оптимистично
  try {
    await updateApplicationStatus(id, status)
    await load() // обновляем счётчики (rejected меняет активные слоты)
  } catch {
    app.status = prev // откат
    error.value = 'Не удалось обновить статус'
  }
}

async function onDelete(app: Application) {
  if (!window.confirm(`Удалить отклик «${app.vacancy_title}»?`)) return
  try {
    await deleteApplication(app.id)
    await load()
  } catch {
    error.value = 'Не удалось удалить отклик'
  }
}

function formatDate(s: string) {
  const d = new Date(s)
  return Number.isNaN(d.getTime()) ? '' : d.toLocaleDateString('ru-RU')
}

async function exportCSV() {
  try {
    await downloadApplicationsCSV()
  } catch {
    error.value = 'Не удалось скачать CSV'
  }
}

async function exportICS() {
  try {
    await downloadInterviewsICS()
  } catch {
    error.value = 'Не удалось скачать календарь'
  }
}

async function loadCalendarFeed() {
  calendarMessage.value = ''
  try {
    const feed = await fetchCalendarFeed()
    calendarFeedUrl.value = feed.url
    await navigator.clipboard?.writeText(feed.url)
    calendarMessage.value = 'Ссылка скопирована. В Google Calendar добавьте её через «Добавить календарь по URL».'
  } catch {
    error.value = 'Не удалось получить ссылку календаря'
  }
}

async function resetFeed() {
  if (!window.confirm('Сбросить ссылку календаря? Старый URL перестанет обновляться.')) return
  calendarMessage.value = ''
  try {
    const feed = await resetCalendarFeed()
    calendarFeedUrl.value = feed.url
    await navigator.clipboard?.writeText(feed.url)
    calendarMessage.value = 'Новая ссылка скопирована.'
  } catch {
    error.value = 'Не удалось сбросить ссылку календаря'
  }
}

// toLocalInput: ISO → значение для <input type="datetime-local"> (локальное время).
function toLocalInput(iso?: string): string {
  if (!iso) return ''
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return ''
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`
}

async function onInterviewChange(app: Application, val: string) {
  const iso = val ? new Date(val).toISOString() : ''
  try {
    await setInterviewDate(app.id, iso)
    app.interview_at = iso || undefined
  } catch {
    error.value = 'Не удалось сохранить дату собеседования'
  }
}
</script>

<template>
  <section>
    <div class="flex items-center justify-between mb-4 gap-3 flex-wrap">
      <h1 class="text-2xl font-bold">Трекер откликов</h1>
      <div v-if="auth.isAuthenticated" class="flex items-center gap-2 flex-wrap">
        <span class="text-sm text-gray-500">
          Слотов: {{ usedSlots }} из {{ freeLimit }} (свободно {{ slotsLeft }})
        </span>
        <button
          class="rounded-md border border-gray-300 dark:border-gray-700 px-3 py-1 text-sm"
          @click="exportCSV"
        >
          Экспорт CSV
        </button>
        <button
          class="rounded-md border border-gray-300 dark:border-gray-700 px-3 py-1 text-sm"
          @click="exportICS"
        >
          Календарь .ics
        </button>
        <button
          class="rounded-md border border-gray-300 dark:border-gray-700 px-3 py-1 text-sm"
          @click="loadCalendarFeed"
        >
          Google Calendar
        </button>
      </div>
    </div>

    <p v-if="loading" class="text-gray-500">Загрузка…</p>
    <p v-else-if="error" class="text-amber-600 dark:text-amber-400">{{ error }}</p>
    <div
      v-if="calendarFeedUrl"
      class="mb-4 rounded-md border border-gray-200 dark:border-gray-800 p-3 text-sm"
    >
      <div class="flex items-center gap-2">
        <input
          :value="calendarFeedUrl"
          readonly
          class="min-w-0 flex-1 rounded border border-gray-300 dark:border-gray-700 bg-transparent px-2 py-1 text-xs"
        />
        <button
          class="rounded-md border border-gray-300 dark:border-gray-700 px-3 py-1 text-xs"
          @click="resetFeed"
        >
          Сбросить
        </button>
      </div>
      <p v-if="calendarMessage" class="mt-2 text-xs text-gray-500">{{ calendarMessage }}</p>
    </div>

    <div v-if="!loading && !error" class="grid gap-3 md:grid-cols-5">
      <div
        v-for="col in columns"
        :key="col.status"
        class="rounded-lg border border-gray-200 dark:border-gray-800 p-2 min-h-[120px]"
        @dragover.prevent
        @drop="onDrop(col.status)"
      >
        <div class="text-xs font-semibold uppercase text-gray-500 mb-2 px-1">
          {{ col.title }} ({{ byStatus(col.status).length }})
        </div>

        <article
          v-for="app in byStatus(col.status)"
          :key="app.id"
          class="rounded-md border border-gray-200 dark:border-gray-800 bg-white dark:bg-gray-900 p-2 mb-2 cursor-move"
          draggable="true"
          @dragstart="onDragStart(app.id)"
        >
          <div class="text-sm font-medium leading-tight">{{ app.vacancy_title }}</div>
          <div class="text-xs text-gray-500">{{ app.vacancy_company || '—' }}</div>
          <div v-if="col.status === 'interview'" class="mt-1">
            <label class="block text-[10px] uppercase text-gray-400">Собеседование</label>
            <input
              type="datetime-local"
              :value="toLocalInput(app.interview_at)"
              class="w-full text-[11px] rounded border border-gray-300 dark:border-gray-700 bg-transparent px-1 py-0.5"
              @change="onInterviewChange(app, ($event.target as HTMLInputElement).value)"
            />
          </div>
          <div class="flex items-center justify-between mt-1">
            <span class="text-[11px] text-gray-400">{{ formatDate(app.applied_at) }}</span>
            <button
              class="text-[11px] text-red-500 hover:underline"
              @click="onDelete(app)"
            >
              удалить
            </button>
          </div>
        </article>
      </div>
    </div>

    <p v-if="auth.isAuthenticated && !loading && !error && apps.length === 0" class="text-gray-500 mt-4">
      Пока нет откликов. Добавьте вакансию из её страницы.
    </p>
  </section>
</template>
