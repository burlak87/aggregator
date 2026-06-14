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
  ],
})

export default router
