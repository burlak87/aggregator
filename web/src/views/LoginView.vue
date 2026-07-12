<script setup lang="ts">
import { ref } from 'vue'
import { useRouter, useRoute, RouterLink } from 'vue-router'
import { login } from '@/api/client'
import { useAuthStore } from '@/stores/auth'

const router = useRouter()
const route = useRoute()
const auth = useAuthStore()

const email = ref('')
const password = ref('')
const error = ref('')
const loading = ref(false)

function validEmail(v: string) {
  return /^[^@\s]+@[^@\s]+\.[^@\s]+$/.test(v)
}

async function onSubmit() {
  error.value = ''
  const normalizedEmail = email.value.trim()
  if (!validEmail(normalizedEmail)) {
    error.value = 'Неверный email'
    return
  }
  loading.value = true
  try {
    const tokens = await login(normalizedEmail, password.value)
    auth.setTokens(tokens.access_token, tokens.refresh_token)
    const redirect = (route.query.redirect as string) || '/'
    router.push(redirect)
  } catch (e: unknown) {
    const status = (e as { response?: { status?: number } })?.response?.status
    error.value = status === 401 ? 'Неверный email или пароль' : 'Ошибка входа'
  } finally {
    loading.value = false
  }
}

// OAuth-кнопки ведут на backend redirect (Vite проксирует /api на бэкенд).
function oauth(provider: 'google' | 'github') {
  window.location.href = `/api/auth/${provider}/redirect`
}
</script>

<template>
  <section class="mx-auto max-w-sm">
    <h1 class="text-2xl font-bold mb-4">Вход</h1>

    <form class="space-y-3" @submit.prevent="onSubmit">
      <div>
        <input
          v-model="email"
          type="email"
          placeholder="Email"
          class="w-full rounded-md border border-gray-300 dark:border-gray-700 bg-transparent px-3 py-2"
        />
      </div>
      <div>
        <input
          v-model="password"
          type="password"
          placeholder="Пароль"
          class="w-full rounded-md border border-gray-300 dark:border-gray-700 bg-transparent px-3 py-2"
        />
      </div>
      <p v-if="error" class="text-sm text-red-500">{{ error }}</p>
      <button
        type="submit"
        :disabled="loading"
        class="w-full rounded-md bg-blue-600 px-4 py-2 text-white text-sm disabled:opacity-50"
      >
        {{ loading ? 'Вход…' : 'Войти' }}
      </button>
    </form>

    <div class="my-4 text-center text-xs text-gray-400">или</div>

    <div class="space-y-2">
      <button class="w-full rounded-md border border-gray-300 dark:border-gray-700 px-4 py-2 text-sm" @click="oauth('google')">
        Войти через Google
      </button>
      <button class="w-full rounded-md border border-gray-300 dark:border-gray-700 px-4 py-2 text-sm" @click="oauth('github')">
        Войти через GitHub
      </button>
      <a
        href="https://t.me/vacancies_aggregator_bot"
        target="_blank"
        rel="noopener"
        class="block text-center rounded-md border border-gray-300 dark:border-gray-700 px-4 py-2 text-sm"
      >
        Войти через Telegram
      </a>
    </div>

    <p class="mt-4 text-sm text-gray-500">
      Нет аккаунта?
      <RouterLink to="/register" class="text-blue-600 hover:underline">Зарегистрироваться</RouterLink>
    </p>
  </section>
</template>
