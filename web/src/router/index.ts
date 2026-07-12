import { createMemoryHistory, createRouter, createWebHistory, type RouterHistory } from 'vue-router'

export const routes = [
  {
    path: '/',
    name: 'home',
    component: () => import('@/views/HomeView.vue'),
  },
  {
    path: '/vacancies',
    name: 'vacancies',
    component: () => import('@/views/VacanciesView.vue'),
  },
  {
    path: '/sources',
    name: 'sources',
    component: () => import('@/views/SourcesStatusView.vue'),
  },
  {
    path: '/vacancies/:id',
    name: 'vacancy-detail',
    component: () => import('@/views/VacancyDetailView.vue'),
  },
  {
    path: '/jobs/:slug',
    name: 'category',
    component: () => import('@/views/CategoryView.vue'),
  },
  {
    path: '/tracker',
    name: 'tracker',
    component: () => import('@/views/TrackerView.vue'),
  },
  {
    path: '/analytics',
    name: 'analytics',
    component: () => import('@/views/AnalyticsView.vue'),
  },
  {
    path: '/ai',
    name: 'ai',
    component: () => import('@/views/AIFeaturesLandingView.vue'),
  },
  {
    path: '/blog',
    name: 'blog',
    component: () => import('@/views/BlogIndexView.vue'),
  },
  {
    path: '/blog/:slug',
    name: 'blog-post',
    component: () => import('@/views/BlogPostView.vue'),
  },
  {
    path: '/profile',
    name: 'profile',
    component: () => import('@/views/ProfileView.vue'),
  },
  {
    path: '/cv-roast',
    name: 'cv-roast',
    component: () => import('@/views/CvRoastView.vue'),
  },
  {
    path: '/auto-apply',
    name: 'auto-apply',
    component: () => import('@/views/AutoApplyView.vue'),
  },
  {
    path: '/telegram',
    name: 'telegram-cabinet',
    component: () => import('@/views/TelegramCabinetView.vue'),
  },
  {
    path: '/login',
    name: 'login',
    component: () => import('@/views/LoginView.vue'),
  },
  {
    path: '/register',
    name: 'register',
    component: () => import('@/views/RegisterView.vue'),
  },
  {
    path: '/auth/callback',
    name: 'oauth-callback',
    component: () => import('@/views/OAuthCallbackView.vue'),
  },
]

export function createAppRouter(history: RouterHistory = createWebHistory()) {
  return createRouter({
    history,
    routes,
  })
}

export function createServerRouter() {
  return createAppRouter(createMemoryHistory())
}

const router = createAppRouter()

export default router
