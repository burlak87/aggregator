import { createRouter, createWebHistory } from 'vue-router'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/',
      name: 'vacancies',
      component: () => import('@/views/VacanciesView.vue'),
    },
    {
      path: '/vacancies/:id',
      name: 'vacancy-detail',
      component: () => import('@/views/VacancyDetailView.vue'),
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
  ],
})

export default router
