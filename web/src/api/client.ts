import axios from 'axios'

// Базовый URL пустой — запросы идут на /api/* и проксируются Vite на бэкенд (localhost:8080).
export const api = axios.create({
  baseURL: '/',
  headers: { 'Content-Type': 'application/json' },
})

// Подставляем Bearer-токен из localStorage, если он есть.
api.interceptors.request.use((config) => {
  const token = localStorage.getItem('access_token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

export interface Vacancy {
  id: string
  source: string
  title: string
  company: string
  location: string
  url: string
  description: string
  requirements: string
  skills: string[]
  salary: number
  salary_max: number
  currency: string
  market: string
  work_format: string
  level: string
  published: string
}

export interface VacancyListResponse {
  data: Vacancy[]
  total: number
  page: number
  per_page: number
}

export interface VacancyQuery {
  stack?: string[]
  market?: string
  work_format?: string
  level?: string
  salary_min?: number
  salary_max?: number
  sort_by?: string
  page?: number
  per_page?: number
}

export async function fetchVacancies(q: VacancyQuery = {}): Promise<VacancyListResponse> {
  const params = new URLSearchParams()
  q.stack?.forEach((s) => params.append('stack[]', s))
  if (q.market) params.set('market', q.market)
  if (q.work_format) params.set('work_format', q.work_format)
  if (q.level) params.set('level', q.level)
  if (q.salary_min) params.set('salary_min', String(q.salary_min))
  if (q.salary_max) params.set('salary_max', String(q.salary_max))
  if (q.sort_by) params.set('sort_by', q.sort_by)
  if (q.page) params.set('page', String(q.page))
  if (q.per_page) params.set('per_page', String(q.per_page))

  const { data } = await api.get<VacancyListResponse>('/api/vacancies', { params })
  return data
}

export async function fetchVacancy(id: string): Promise<Vacancy> {
  const { data } = await api.get<Vacancy>(`/api/vacancies/${id}`)
  return data
}

export interface SkillMatch {
  score: number
  matched_skills: string[]
  missing_skills: string[]
}

export async function fetchMatch(vacancyId: string): Promise<SkillMatch> {
  const { data } = await api.get<SkillMatch>(`/api/vacancies/${vacancyId}/match`)
  return data
}

export async function addToTracker(vacancyId: string): Promise<void> {
  await api.post('/api/applications', { vacancy_id: vacancyId })
}
