<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import {
  fetchProfile,
  fetchAchievements,
  fetchReferralStats,
  fetchNotifications,
  deleteSavedSearch,
  fetchSavedSearches,
  saveSearch,
  updateNotifications,
  fetchResume,
  uploadResume,
  updateResumeSkills,
  type SavedSearch,
  type Achievement,
  type ReferralStats,
  type UserProfile,
  type NotificationSettings,
  type ResumeInfo,
} from '@/api/client'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()

const profile = ref<UserProfile | null>(null)
const referralStats = ref<ReferralStats | null>(null)
const achievements = ref<Achievement[]>([])
const notifications = ref<NotificationSettings | null>(null)
const resume = ref<ResumeInfo | null>(null)
const skills = ref<string[]>([])
const newSkill = ref('')
const savedSearches = ref<Array<SavedSearch | { label: string; url: string; created_at: string }>>([])

const loading = ref(false)
const error = ref('')
const uploading = ref(false)
const uploadError = ref('')
const savingSkills = ref(false)
const dragOver = ref(false)

const referralLink = computed(() => {
  const code = referralStats.value?.code || profile.value?.id?.slice(0, 8) || 'user'
  return `${window.location.origin}/register?ref=${code}`
})

const fallbackAchievements = computed(() => [
  { title: 'Резюме загружено', done: !!resume.value, note: 'CV готово к матчингу и ATS-рерайту' },
  { title: 'Навыки распознаны', done: skills.value.length >= 5, note: `${skills.value.length} навыков в профиле` },
  { title: 'Первый алерт', done: savedSearches.value.length > 0, note: 'Сохраните фильтр вакансий' },
  { title: 'Premium-кандидат', done: profile.value?.plan === 'premium', note: 'AI и аналитика без ограничений' },
])

const displayAchievements = computed(() => {
  if (achievements.value.length) {
    return achievements.value.map((item) => ({
      title: item.title,
      done: !!item.unlocked_at,
      note: `${item.description} · ${item.progress}/${item.target} · ${item.points} XP`,
    }))
  }
  return fallbackAchievements.value
})

async function copyReferral() {
  await navigator.clipboard.writeText(referralLink.value)
}

onMounted(load)

async function load() {
  if (!auth.isAuthenticated) {
    error.value = 'Войдите, чтобы увидеть профиль'
    return
  }
  loading.value = true
  error.value = ''
  try {
    const [p, n, r, searches, refs, ach] = await Promise.all([
      fetchProfile(),
      fetchNotifications(),
      fetchResume(),
      fetchSavedSearches().catch(() => JSON.parse(localStorage.getItem('saved_searches') || '[]')),
      fetchReferralStats().catch(() => null),
      fetchAchievements().catch(() => []),
    ])
    profile.value = p
    referralStats.value = refs
    achievements.value = ach
    notifications.value = n
    resume.value = r
    skills.value = r?.parsed_skills ?? []
    savedSearches.value = searches
  } catch {
    error.value = 'Не удалось загрузить профиль'
  } finally {
    loading.value = false
  }
}

async function removeSavedSearch(search: SavedSearch | { label: string; url: string; created_at: string }) {
  if ('id' in search) {
    await deleteSavedSearch(search.id)
  }
  savedSearches.value = savedSearches.value.filter((item) => item.url !== search.url)
  localStorage.setItem('saved_searches', JSON.stringify(savedSearches.value))
}

async function toggleSavedSearchTelegram(search: SavedSearch | { label: string; url: string; created_at: string }) {
  if (!('id' in search)) return
  const next = !search.telegram
  const updated = await saveSearch({
    label: search.label,
    url: search.url,
    query: search.query,
    email: search.email,
    telegram: next,
  })
  savedSearches.value = savedSearches.value.map((item) => (item.url === updated.url ? updated : item))
}

async function toggleNotification(key: keyof NotificationSettings) {
  if (!notifications.value) return
  const next = !notifications.value[key]
  notifications.value[key] = next
  try {
    notifications.value = await updateNotifications({ [key]: next })
  } catch {
    notifications.value[key] = !next // откат при ошибке
  }
}

async function onFile(file: File | null | undefined) {
  if (!file) return
  uploading.value = true
  uploadError.value = ''
  try {
    const r = await uploadResume(file)
    resume.value = r
    skills.value = r.parsed_skills ?? []
  } catch (e: any) {
    uploadError.value =
      e?.response?.status === 422
        ? 'Неподдерживаемый формат — загрузите PDF или DOCX'
        : 'Не удалось загрузить резюме'
  } finally {
    uploading.value = false
  }
}

function onDrop(e: DragEvent) {
  dragOver.value = false
  onFile(e.dataTransfer?.files?.[0])
}

function onSelect(e: Event) {
  onFile((e.target as HTMLInputElement).files?.[0])
}

function addSkill() {
  const s = newSkill.value.trim()
  if (s && !skills.value.includes(s)) {
    skills.value.push(s)
  }
  newSkill.value = ''
}

function removeSkill(s: string) {
  skills.value = skills.value.filter((x) => x !== s)
}

async function saveSkills() {
  savingSkills.value = true
  try {
    const r = await updateResumeSkills(skills.value)
    resume.value = r
  } finally {
    savingSkills.value = false
  }
}

// Оплата Premium через ЮMoney. Для пользователя показываем тарифные карточки:
// так сценарий выглядит как обычная pricing-сетка.
const tiers = [
  { bill: '1IN883RJUF6.260629', title: 'Premium 3 месяца', price: '3 990 ₽', note: 'Для активного поиска', badge: '' },
  { bill: '1IN87NPE0I5.260629', title: 'Premium 6 месяцев', price: '6 990 ₽', note: 'Для спокойного перехода', badge: '−22%' },
  { bill: '1IN8GGKFEHJ.260629', title: 'Premium на год', price: '9 890 ₽', note: 'Максимальная выгода', badge: '−45%' },
]

// 1 месяц — через Quickpay-форму ЮMoney: она собирает email (need-email) и
// пробрасывает label в webhook, поэтому привязка к аккаунту автоматическая
// (label="<user_id>:<месяцы>"). Многомесячные тарифы открываем внешней ссылкой.
const YOOMONEY_RECEIVER = '4100119559087429' // ← ЗАМЕНИТЕ на номер своего кошелька ЮMoney
const MONTH1_PRICE = 1499
const returnURL = window.location.origin + '/profile'

function paymentUrl(bill: string): string {
  return `https://yoomoney.ru/quickpay/fundraise/button?billNumber=${bill}`
}
</script>

<template>
  <section class="max-w-4xl">
    <h1 class="text-2xl font-bold mb-6">Профиль</h1>

    <p v-if="error" class="text-red-500">{{ error }}</p>
    <p v-else-if="loading" class="text-gray-500">Загрузка…</p>

    <template v-else-if="profile">
      <!-- Данные пользователя -->
      <div class="rounded-lg border border-gray-200 dark:border-gray-700 p-4 mb-6">
        <div class="flex items-center gap-4">
          <img
            v-if="profile.avatar"
            :src="profile.avatar"
            alt="avatar"
            class="w-14 h-14 rounded-full"
          />
          <div>
            <p class="font-semibold text-lg">{{ profile.name || 'Без имени' }}</p>
            <p class="text-gray-500">{{ profile.email }}</p>
          </div>
          <span
            class="ml-auto px-3 py-1 rounded-full text-sm"
            :class="
              profile.plan === 'premium'
                ? 'bg-amber-100 text-amber-800'
                : 'bg-gray-100 text-gray-600 dark:bg-gray-700 dark:text-gray-300'
            "
          >
            {{ profile.plan === 'premium' ? 'Premium' : 'Free' }}
          </span>
        </div>
        <div v-if="profile.plan !== 'premium'" class="mt-5">
          <div class="flex items-end justify-between gap-3">
            <div>
              <h2 class="font-semibold">Выберите Premium</h2>
              <p class="mt-1 text-sm text-gray-500">Trial за 1 ₽ снижает риск первого шага, годовой план даёт −45%.</p>
            </div>
            <span class="rounded-full bg-emerald-100 px-3 py-1 text-xs font-semibold text-emerald-800">21/50 trial мест</span>
          </div>

          <div class="mt-4 grid gap-3 md:grid-cols-2">
            <div class="rounded-md border-2 border-emerald-500 p-4">
              <div class="text-xs font-semibold uppercase text-emerald-600">Trial</div>
              <h3 class="mt-2 font-semibold">7 дней Premium</h3>
              <p class="mt-2 text-3xl font-bold">1 ₽</p>
              <p class="mt-2 text-sm text-gray-500">AI-разбор, аналитика, трекер и автоотклики на тестовый период.</p>
              <RouterLink to="/ai" class="mt-4 inline-block rounded-md bg-emerald-500 px-4 py-2 text-sm font-semibold text-slate-950">
                Посмотреть AI-возможности
              </RouterLink>
            </div>

            <form method="POST" action="https://yoomoney.ru/quickpay/confirm" class="rounded-md border border-gray-200 p-4 dark:border-gray-800">
              <input type="hidden" name="receiver" :value="YOOMONEY_RECEIVER" />
              <input type="hidden" name="quickpay-form" value="shop" />
              <input type="hidden" name="paymentType" value="AC" />
              <input type="hidden" name="targets" value="Premium 1 месяц" />
              <input type="hidden" name="sum" :value="MONTH1_PRICE" />
              <input type="hidden" name="label" :value="`${profile.id}:1`" />
              <input type="hidden" name="need-email" value="true" />
              <input type="hidden" name="successURL" :value="returnURL" />
              <div class="text-xs font-semibold uppercase text-blue-600">Месяц</div>
              <h3 class="mt-2 font-semibold">Premium 1 месяц</h3>
              <p class="mt-2 text-3xl font-bold">{{ MONTH1_PRICE }} ₽</p>
              <p class="mt-2 text-sm text-gray-500">Безлимитные просмотры, AI-фичи и расширенный трекер.</p>
              <button type="submit" class="mt-4 rounded-md bg-blue-600 px-4 py-2 text-sm font-semibold text-white">
                Оплатить
              </button>
            </form>

            <a
              v-for="t in tiers"
              :key="t.bill"
              :href="paymentUrl(t.bill)"
              target="_blank"
              rel="noopener"
              class="rounded-md border border-gray-200 p-4 hover:border-emerald-500 dark:border-gray-800"
              :class="t.badge === '−45%' ? 'md:col-span-2 border-emerald-500' : ''"
            >
              <div class="flex items-center justify-between gap-3">
                <span class="text-xs font-semibold uppercase text-gray-500">{{ t.title }}</span>
                <span v-if="t.badge" class="rounded-full bg-emerald-100 px-2 py-0.5 text-xs font-semibold text-emerald-800">{{ t.badge }}</span>
              </div>
              <p class="mt-2 text-3xl font-bold">{{ t.price }}</p>
              <p class="mt-2 text-sm text-gray-500">{{ t.note }}</p>
              <span class="mt-4 inline-block rounded-md border border-gray-300 px-4 py-2 text-sm font-semibold dark:border-gray-700">
                Перейти к оплате
              </span>
            </a>
          </div>

          <p class="mt-3 text-xs text-gray-500">
            Для многомесячных тарифов ЮMoney сопоставляет оплату по email. Используйте адрес аккаунта:
            <span class="font-medium">{{ profile.email }}</span>.
          </p>
        </div>
      </div>

      <!-- Резюме -->
      <div class="rounded-lg border border-gray-200 dark:border-gray-700 p-4 mb-6">
        <h2 class="font-semibold mb-3">Резюме</h2>
        <label
          class="block border-2 border-dashed rounded-lg p-6 text-center cursor-pointer transition-colors"
          :class="
            dragOver
              ? 'border-blue-500 bg-blue-50 dark:bg-blue-950'
              : 'border-gray-300 dark:border-gray-600'
          "
          @dragover.prevent="dragOver = true"
          @dragleave.prevent="dragOver = false"
          @drop.prevent="onDrop"
        >
          <input type="file" accept=".pdf,.docx" class="hidden" @change="onSelect" />
          <span class="text-gray-500">
            {{ uploading ? 'Загрузка…' : 'Перетащите файл (PDF/DOCX) или нажмите для выбора' }}
          </span>
        </label>
        <p v-if="uploadError" class="text-red-500 mt-2 text-sm">{{ uploadError }}</p>

        <div v-if="resume" class="mt-4">
          <p class="text-sm text-gray-500 mb-2">Извлечённые навыки (можно отредактировать):</p>
          <div class="flex flex-wrap gap-2 mb-3">
            <span
              v-for="s in skills"
              :key="s"
              class="inline-flex items-center gap-1 px-2 py-1 rounded bg-gray-100 dark:bg-gray-700 text-sm"
            >
              {{ s }}
              <button class="text-gray-400 hover:text-red-500" @click="removeSkill(s)">×</button>
            </span>
            <span v-if="!skills.length" class="text-gray-400 text-sm">Навыки не найдены</span>
          </div>
          <div class="flex gap-2">
            <input
              v-model="newSkill"
              placeholder="Добавить навык"
              class="flex-1 px-3 py-1 rounded border border-gray-300 dark:border-gray-600 bg-transparent"
              @keyup.enter="addSkill"
            />
            <button class="px-3 py-1 rounded bg-gray-200 dark:bg-gray-700" @click="addSkill">
              +
            </button>
            <button
              class="px-3 py-1 rounded bg-blue-600 text-white disabled:opacity-50"
              :disabled="savingSkills"
              @click="saveSkills"
            >
              {{ savingSkills ? 'Сохранение…' : 'Сохранить' }}
            </button>
          </div>
        </div>
      </div>

      <!-- Уведомления -->
      <div v-if="notifications" class="rounded-lg border border-gray-200 dark:border-gray-700 p-4">
        <h2 class="font-semibold mb-3">Уведомления</h2>
        <label class="flex items-center justify-between py-2">
          <span>Еженедельная подборка вакансий</span>
          <input
            type="checkbox"
            :checked="notifications.weekly_vacancies"
            @change="toggleNotification('weekly_vacancies')"
          />
        </label>
        <label class="flex items-center justify-between py-2">
          <span>Изменение статуса отклика</span>
          <input
            type="checkbox"
            :checked="notifications.status_change"
            @change="toggleNotification('status_change')"
          />
        </label>
        <label class="flex items-center justify-between py-2">
          <span>Напоминания follow-up</span>
          <input
            type="checkbox"
            :checked="notifications.follow_up"
            @change="toggleNotification('follow_up')"
          />
        </label>
      </div>

      <div class="mt-6 rounded-lg border border-gray-200 dark:border-gray-700 p-4">
        <div class="flex items-center justify-between gap-3">
          <h2 class="font-semibold">Сохранённые поиски</h2>
          <RouterLink to="/vacancies" class="text-sm text-emerald-600 hover:underline">Создать</RouterLink>
        </div>
        <p class="mt-2 text-sm text-gray-500">
          Кнопка «Подписаться на фильтр» в вакансиях сохраняет текущий поиск и включает email-алерты.
        </p>
        <div v-if="savedSearches.length" class="mt-4 space-y-2">
          <div
            v-for="search in savedSearches"
            :key="search.url"
            class="flex items-center gap-3 rounded-md border border-gray-200 px-3 py-2 text-sm dark:border-gray-800"
          >
            <RouterLink :to="search.url" class="min-w-0 flex-1 truncate hover:text-emerald-600">
              {{ search.label }}
            </RouterLink>
            <button
              v-if="'id' in search"
              class="text-xs hover:underline"
              :class="search.telegram ? 'text-emerald-600' : 'text-gray-500'"
              @click="toggleSavedSearchTelegram(search)"
            >
              {{ search.telegram ? 'TG вкл' : 'TG выкл' }}
            </button>
            <button class="text-xs text-red-500 hover:underline" @click="removeSavedSearch(search)">
              удалить
            </button>
          </div>
        </div>
        <p v-else class="mt-4 text-sm text-gray-400">Пока нет сохранённых фильтров.</p>
      </div>

      <div class="mt-6 grid gap-4 md:grid-cols-2">
        <div class="rounded-lg border border-gray-200 dark:border-gray-700 p-4">
          <h2 class="font-semibold">Реферальная программа</h2>
          <p class="mt-2 text-sm text-gray-500">
            Делитесь ссылкой с кандидатами. Регистрации по вашему коду считаются автоматически.
          </p>
          <div class="mt-3 grid grid-cols-2 gap-2 text-sm">
            <div class="rounded-md border border-gray-200 p-2 dark:border-gray-800">
              <div class="text-xs text-gray-500">Регистраций</div>
              <div class="text-xl font-bold">{{ referralStats?.registered_count ?? 0 }}</div>
            </div>
            <div class="rounded-md border border-gray-200 p-2 dark:border-gray-800">
              <div class="text-xs text-gray-500">Premium</div>
              <div class="text-xl font-bold">{{ referralStats?.premium_count ?? 0 }}</div>
            </div>
          </div>
          <div class="mt-3 flex gap-2">
            <input
              :value="referralLink"
              readonly
              class="min-w-0 flex-1 rounded-md border border-gray-300 bg-transparent px-3 py-2 text-sm dark:border-gray-700"
            />
            <button class="rounded-md border border-gray-300 px-3 py-2 text-sm dark:border-gray-700" @click="copyReferral">
              Копировать
            </button>
          </div>
        </div>

        <div class="rounded-lg border border-gray-200 dark:border-gray-700 p-4">
          <h2 class="font-semibold">Достижения</h2>
          <div class="mt-3 space-y-2">
            <div
              v-for="item in displayAchievements"
              :key="item.title"
              class="flex items-start gap-3 rounded-md border border-gray-100 px-3 py-2 text-sm dark:border-gray-800"
            >
              <span
                class="mt-0.5 inline-flex h-5 w-5 items-center justify-center rounded-full text-xs"
                :class="item.done ? 'bg-green-100 text-green-700 dark:bg-green-950 dark:text-green-300' : 'bg-gray-100 text-gray-500 dark:bg-gray-800'"
              >
                {{ item.done ? '✓' : '·' }}
              </span>
              <span>
                <span class="block font-medium">{{ item.title }}</span>
                <span class="block text-xs text-gray-500">{{ item.note }}</span>
              </span>
            </div>
          </div>
        </div>
      </div>
    </template>
  </section>
</template>
