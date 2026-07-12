<script setup lang="ts">
import { useAuthStore } from '@/stores/auth'
import LandingView from './LandingView.vue'
import VacanciesView from './VacanciesView.vue'

defineOptions({ name: 'HomeView' })

const auth = useAuthStore()
</script>

<template>
  <VacanciesView v-if="auth.isAuthenticated" />
  <LandingView v-else />
</template>
