import { createApp as createClientVueApp, createSSRApp, type App as VueApp } from 'vue'
import { createPinia } from 'pinia'
import App from './App.vue'
import { createAppRouter, createServerRouter } from './router'
import type { Router } from 'vue-router'

interface CreatedApp {
  app: VueApp
  router: Router
}

export function createClientApp(): CreatedApp {
  const app = createClientVueApp(App)
  const router = createAppRouter()
  app.use(createPinia())
  app.use(router)
  return { app, router }
}

export function createSsrApp(): CreatedApp {
  const app = createSSRApp(App)
  const router = createServerRouter()
  app.use(createPinia())
  app.use(router)
  return { app, router }
}
