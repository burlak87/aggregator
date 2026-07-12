import { defineStore } from 'pinia'
import { ref, computed } from 'vue'

// Минимальное хранилище токена авторизации (localStorage).
// Полноценный UI входа/регистрации — TASK-033.
export const useAuthStore = defineStore('auth', () => {
  const accessToken = ref<string | null>(safeGet('access_token'))
  const refreshToken = ref<string | null>(safeGet('refresh_token'))

  const isAuthenticated = computed(() => !!accessToken.value)

  function setTokens(access: string, refresh?: string) {
    accessToken.value = access
    safeSet('access_token', access)
    if (refresh) {
      refreshToken.value = refresh
      safeSet('refresh_token', refresh)
    }
  }

  function logout() {
    accessToken.value = null
    refreshToken.value = null
    safeRemove('access_token')
    safeRemove('refresh_token')
  }

  return { accessToken, refreshToken, isAuthenticated, setTokens, logout }
})

function safeGet(key: string): string | null {
  try {
    return localStorage.getItem(key)
  } catch {
    return null
  }
}

function safeSet(key: string, value: string) {
  try {
    localStorage.setItem(key, value)
  } catch {
    // В некоторых браузерных режимах localStorage может быть запрещён.
    // Авторизация в текущей вкладке всё равно работает через reactive state.
  }
}

function safeRemove(key: string) {
  try {
    localStorage.removeItem(key)
  } catch {
    // ignore
  }
}
