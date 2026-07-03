<script setup lang="ts">
import { onMounted, ref } from 'vue'
import {
  fetchProfile,
  fetchNotifications,
  updateNotifications,
  fetchResume,
  uploadResume,
  updateResumeSkills,
  type UserProfile,
  type NotificationSettings,
  type ResumeInfo,
} from '@/api/client'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()

const profile = ref<UserProfile | null>(null)
const notifications = ref<NotificationSettings | null>(null)
const resume = ref<ResumeInfo | null>(null)
const skills = ref<string[]>([])
const newSkill = ref('')

const loading = ref(false)
const error = ref('')
const uploading = ref(false)
const uploadError = ref('')
const savingSkills = ref(false)
const dragOver = ref(false)

onMounted(load)

async function load() {
  if (!auth.isAuthenticated) {
    error.value = 'Войдите, чтобы увидеть профиль'
    return
  }
  loading.value = true
  error.value = ''
  try {
    const [p, n, r] = await Promise.all([fetchProfile(), fetchNotifications(), fetchResume()])
    profile.value = p
    notifications.value = n
    resume.value = r
    skills.value = r?.parsed_skills ?? []
  } catch {
    error.value = 'Не удалось загрузить профиль'
  } finally {
    loading.value = false
  }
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

// Оплата Premium через кнопки/виджет ЮMoney (Сборы). billNumber берётся из
// кабинета ЮMoney. Сборы НЕ пробрасывают label (проверено), поэтому платёж
// привязывается к аккаунту по email плательщика — при оплате важно указать
// email своего аккаунта.
const tiers = [
  { bill: '1IN883RJUF6.260629', note: '3 месяца' },
  { bill: '1IN87NPE0I5.260629', note: '6 месяцев' },
]
const widgetBill = '1IN8GGKFEHJ.260629' // 12 месяцев

// 1 месяц — через Quickpay-форму ЮMoney: она собирает email (need-email) и
// пробрасывает label в webhook, поэтому привязка к аккаунту автоматическая
// (label="<user_id>:<месяцы>"). Сборы (3/6/12 мес) остаются iframe.
const YOOMONEY_RECEIVER = '4100119559087429' // ← ЗАМЕНИТЕ на номер своего кошелька ЮMoney
const MONTH1_PRICE = 5 // ← цена за 1 месяц, ₽
const returnURL = window.location.origin + '/profile'

function embedUrl(kind: 'button' | 'widget', bill: string): string {
  return `https://yoomoney.ru/quickpay/fundraise/${kind}?billNumber=${bill}`
}
</script>

<template>
  <section class="max-w-2xl">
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
        <div v-if="profile.plan !== 'premium'" class="mt-4">
          <p class="text-sm text-gray-500 mb-1">Оформить Premium — выберите срок:</p>
          <p class="text-xs text-amber-600 dark:text-amber-400 mb-3">
            ⚠️ При оплате укажите email
            <span class="font-medium">{{ profile.email }}</span> — по нему Premium
            активируется автоматически.
          </p>
          <div class="flex flex-wrap items-start gap-4">
            <!-- 1 месяц — Quickpay-форма: спрашивает email, label=user_id:1 -->
            <form
              method="POST"
              action="https://yoomoney.ru/quickpay/confirm"
              class="text-center"
            >
              <input type="hidden" name="receiver" :value="YOOMONEY_RECEIVER" />
              <input type="hidden" name="quickpay-form" value="shop" />
              <input type="hidden" name="paymentType" value="AC" />
              <input type="hidden" name="targets" value="Premium 1 месяц" />
              <input type="hidden" name="sum" :value="MONTH1_PRICE" />
              <input type="hidden" name="label" :value="`${profile.id}:1`" />
              <input type="hidden" name="need-email" value="true" />
              <input type="hidden" name="successURL" :value="returnURL" />
              <button
                type="submit"
                class="h-[50px] w-[330px] rounded-md bg-[#8b3ffd] text-sm text-white"
              >
                Оплатить 1 месяц — {{ MONTH1_PRICE }} ₽
              </button>
            </form>
            <!-- 3 и 6 месяцев — iframe-сборы -->
            <div v-for="t in tiers" :key="t.bill" class="text-center">
              <iframe
                :src="embedUrl('button', t.bill)"
                width="330"
                height="50"
                frameborder="0"
                allowtransparency="true"
                scrolling="no"
              ></iframe>
              <p class="text-xs text-gray-500 mt-1">{{ t.note }}</p>
            </div>
          </div>
        </div>
      </div>

      <!-- Premium на год — виджет отдельным блоком -->
      <div
        v-if="profile.plan !== 'premium'"
        class="rounded-lg border border-gray-200 dark:border-gray-700 p-4 mb-6"
      >
        <h2 class="font-semibold mb-1">Premium на год</h2>
        <p class="text-sm text-gray-500 mb-3">Максимальная выгода — подписка на 12 месяцев.</p>
        <iframe
          :src="embedUrl('widget', widgetBill)"
          width="500"
          height="480"
          frameborder="0"
          allowtransparency="true"
          scrolling="no"
          class="max-w-full"
        ></iframe>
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
    </template>
  </section>
</template>
