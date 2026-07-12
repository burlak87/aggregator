<script setup lang="ts">
import { ref } from 'vue'
import { useRoute, useRouter, RouterLink } from 'vue-router'
import { register } from '@/api/client'
import { useAuthStore } from '@/stores/auth'

const router = useRouter()
const route = useRoute()
const auth = useAuthStore()

const name = ref('')
const email = ref('')
const password = ref('')
const error = ref('')
const loading = ref(false)

function validEmail(v: string) {
  return /^[^@\s]+@[^@\s]+\.[^@\s]+$/.test(v)
}

async function onSubmit() {
  error.value = ''
  if (!name.value.trim()) {
    error.value = 'Укажите имя'
    return
  }
  if (!validEmail(email.value)) {
    error.value = 'Неверный email'
    return
  }
  if (password.value.length < 8) {
    error.value = 'Пароль должен быть не короче 8 символов'
    return
  }
  loading.value = true
  try {
    const ref = typeof route.query.ref === 'string' ? route.query.ref : ''
    const tokens = await register(email.value, password.value, name.value, ref)
    auth.setTokens(tokens.access_token, tokens.refresh_token)
    router.push('/')
  } catch (e: unknown) {
    const status = (e as { response?: { status?: number } })?.response?.status
    error.value = status === 409 ? 'Email уже зарегистрирован' : 'Ошибка регистрации'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <section class="mx-auto max-w-sm">
    <h1 class="text-2xl font-bold mb-4">Регистрация</h1>

    <form class="space-y-3" @submit.prevent="onSubmit">
      <input
        v-model="name"
        placeholder="Имя"
        class="w-full rounded-md border border-gray-300 dark:border-gray-700 bg-transparent px-3 py-2"
      />
      <input
        v-model="email"
        type="email"
        placeholder="Email"
        class="w-full rounded-md border border-gray-300 dark:border-gray-700 bg-transparent px-3 py-2"
      />
      <input
        v-model="password"
        type="password"
        placeholder="Пароль (минимум 8 символов)"
        class="w-full rounded-md border border-gray-300 dark:border-gray-700 bg-transparent px-3 py-2"
      />
      <p v-if="error" class="text-sm text-red-500">{{ error }}</p>
      <button
        type="submit"
        :disabled="loading"
        class="w-full rounded-md bg-blue-600 px-4 py-2 text-white text-sm disabled:opacity-50"
      >
        {{ loading ? 'Создаём…' : 'Зарегистрироваться' }}
      </button>
    </form>

    <p class="mt-4 text-sm text-gray-500">
      Уже есть аккаунт?
      <RouterLink to="/login" class="text-blue-600 hover:underline">Войти</RouterLink>
    </p>
  </section>
</template>
