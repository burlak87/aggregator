<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const router = useRouter()
const auth = useAuthStore()
const error = ref('')

onMounted(() => {
  // backend редиректит на /auth/callback#access_token=...&refresh_token=...
  const frag = new URLSearchParams(window.location.hash.replace(/^#/, ''))
  const access = frag.get('access_token')
  const refresh = frag.get('refresh_token')
  if (access) {
    auth.setTokens(access, refresh ?? undefined)
    router.replace('/')
  } else {
    error.value = 'Не удалось войти через OAuth'
  }
})
</script>

<template>
  <section class="text-center py-10">
    <p v-if="error" class="text-red-500">{{ error }}</p>
    <p v-else class="text-gray-500">Завершаем вход…</p>
  </section>
</template>
