import axios from 'axios'

// Базовый URL пустой — запросы идут на /api/* и проксируются Vite на бэкенд (localhost:8080).
export const api = axios.create({
  baseURL: '/',
  headers: { 'Content-Type': 'application/json' },
})

export interface TokenPair {
  access_token: string
  refresh_token: string
}

// Подставляем Bearer-токен из localStorage, если он есть.
api.interceptors.request.use((config) => {
  const token = localStorage.getItem('access_token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

// Авто-обновление access-токена по refresh-токену: access живёт 15 мин, поэтому
// на 401 пробуем один раз обновить токен и повторить исходный запрос. Иначе
// после истечения токена (например, во время оплаты) все страницы падали бы с
// «Не удалось загрузить …».
async function refreshAccessToken(): Promise<string | null> {
  const refresh = localStorage.getItem('refresh_token')
  if (!refresh) return null
  try {
    const { data } = await axios.post<{ access_token: string }>('/api/auth/refresh', {
      refresh_token: refresh,
    })
    localStorage.setItem('access_token', data.access_token)
    return data.access_token
  } catch {
    localStorage.removeItem('access_token')
    localStorage.removeItem('refresh_token')
    return null
  }
}

let refreshPromise: Promise<string | null> | null = null

api.interceptors.response.use(
  (res) => res,
  async (error) => {
    const original = error.config as (typeof error.config & { _retry?: boolean }) | undefined
    const status = error.response?.status
    // Не пытаемся рефрешить сам auth-эндпоинт и повторяем лишь однажды.
    if (status === 401 && original && !original._retry && !String(original.url).includes('/api/auth/')) {
      original._retry = true
      if (!refreshPromise) {
        refreshPromise = refreshAccessToken().finally(() => {
          refreshPromise = null
        })
      }
      const token = await refreshPromise
      if (token) {
        original.headers = original.headers ?? {}
        original.headers.Authorization = `Bearer ${token}`
        return api(original)
      }
    }
    return Promise.reject(error)
  },
)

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
  specialization: string
  industry: string
  relocation: boolean
  published: string
  rank: number
  match_score: number
}

export interface VacancyListResponse {
  data: Vacancy[]
  total: number
  page: number
  per_page: number
}

export interface VacancyQuery {
  q?: string
  company?: string
  source?: string
  stack?: string[]
  market?: string
  work_format?: string
  level?: string
  specialization?: string
  industry?: string
  relocation?: boolean
  salary_min?: number
  salary_max?: number
  rank_min?: number
  sort_by?: string
  page?: number
  per_page?: number
}

export async function fetchVacancies(q: VacancyQuery = {}): Promise<VacancyListResponse> {
  const params = new URLSearchParams()
  if (q.q) params.set('q', q.q)
  if (q.company) params.set('company', q.company)
  if (q.source) params.set('source', q.source)
  q.stack?.forEach((s) => params.append('stack[]', s))
  if (q.market) params.set('market', q.market)
  if (q.work_format) params.set('work_format', q.work_format)
  if (q.level) params.set('level', q.level)
  if (q.specialization) params.set('specialization', q.specialization)
  if (q.industry) params.set('industry', q.industry)
  if (q.relocation) params.set('relocation', 'true')
  if (q.salary_min) params.set('salary_min', String(q.salary_min))
  if (q.salary_max) params.set('salary_max', String(q.salary_max))
  if (q.rank_min) params.set('rank_min', String(q.rank_min))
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

export async function fetchTopRankedVacancies(limit = 7): Promise<Vacancy[]> {
  const res = await fetchVacancies({ sort_by: 'rank', per_page: limit, page: 1 })
  return res.data
}

export async function loginTelegramMiniApp(initData: string): Promise<TokenPair> {
  const { data } = await api.post<TokenPair>('/api/auth/telegram-miniapp', { init_data: initData })
  return data
}

export interface SourceStatus {
  id: string
  name: string
  url: string
  type: string
  market: string
  is_active: boolean
  last_parsed_at?: string
  total_vacancies: number
  visible_vacancies: number
  latest_vacancy_at?: string
  parser_status: 'parsed' | 'disabled' | 'needs_setup' | 'no_data' | 'stale' | 'blocked'
  status_reason: string
}

export async function fetchSourceStatus(): Promise<SourceStatus[]> {
  const { data } = await api.get<SourceStatus[]>('/api/sources/status')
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

export type ApplicationStatus = 'sent' | 'viewed' | 'interview' | 'offer' | 'rejected'

export interface Application {
  id: string
  vacancy_id: string
  status: ApplicationStatus
  applied_at: string
  interview_at?: string
  vacancy_title: string
  vacancy_company: string
  vacancy_url: string
}

export interface ApplicationsResponse {
  data: Application[]
  active: number
  free_limit: number
  slots_left: number
}

export async function fetchApplications(): Promise<ApplicationsResponse> {
  const { data } = await api.get<ApplicationsResponse>('/api/applications')
  return data
}

export async function updateApplicationStatus(id: string, status: ApplicationStatus): Promise<void> {
  await api.patch(`/api/applications/${id}`, { status })
}

export async function deleteApplication(id: string): Promise<void> {
  await api.delete(`/api/applications/${id}`)
}

export async function setInterviewDate(id: string, interviewAt: string): Promise<void> {
  await api.patch(`/api/applications/${id}/interview`, { interview_at: interviewAt })
}

// downloadBlob скачивает защищённый ресурс (Bearer-токен добавляет interceptor)
// и инициирует сохранение файла в браузере.
async function downloadBlob(
  url: string,
  params: Record<string, string>,
  filename: string,
): Promise<void> {
  const resp = await api.get(url, { params, responseType: 'blob' })
  const blobUrl = URL.createObjectURL(resp.data as Blob)
  const a = document.createElement('a')
  a.href = blobUrl
  a.download = filename
  document.body.appendChild(a)
  a.click()
  a.remove()
  URL.revokeObjectURL(blobUrl)
}

export interface AnalyticsExportQuery {
  stack?: string
  market: string
  country?: string
  level?: string
  position?: string
  period: string
}

export function downloadAnalyticsExport(
  format: 'csv' | 'pdf',
  query: AnalyticsExportQuery,
): Promise<void> {
  const params: Record<string, string> = { format, market: query.market, period: query.period }
  if (query.stack) params.stack = query.stack
  if (query.country) params.country = query.country
  if (query.level) params.level = query.level
  if (query.position) params.position = query.position
  return downloadBlob('/api/analytics/export', params, `analytics.${format}`)
}

export function downloadApplicationsCSV(): Promise<void> {
  return downloadBlob('/api/applications/export', {}, 'applications.csv')
}

export function downloadInterviewsICS(): Promise<void> {
  return downloadBlob('/api/applications/calendar.ics', {}, 'interviews.ics')
}

export interface CalendarFeed {
  url: string
}

export async function fetchCalendarFeed(): Promise<CalendarFeed> {
  const { data } = await api.get<CalendarFeed>('/api/applications/calendar/feed')
  return data
}

export async function resetCalendarFeed(): Promise<CalendarFeed> {
  const { data } = await api.post<CalendarFeed>('/api/applications/calendar/feed/reset')
  return data
}

export interface VacancyAnalysis {
  summary: string
  pros: string[]
  red_flags: string[]
  required_level: string
  fit_score: number
  fit_explanation: string
  missing_skills: string[]
  raw?: string
}

export async function analyzeVacancy(id: string): Promise<VacancyAnalysis> {
  const { data } = await api.post<VacancyAnalysis>(`/api/ai/vacancy/${id}/analyze`)
  return data
}

export type CoverLetterStyle = 'formal' | 'friendly' | 'brief'

export interface CoverLetterResponse {
  cover_letter_text: string
}

export async function generateCoverLetter(
  vacancyId: string,
  style: CoverLetterStyle,
): Promise<CoverLetterResponse> {
  const { data } = await api.post<CoverLetterResponse>('/api/ai/cover-letter', {
    vacancy_id: vacancyId,
    style,
  })
  return data
}

// AI-«прожарка» резюме (страница /cv-roast).
export interface ResumeRoast {
  score: number
  verdict: string
  strengths: string[]
  problems: string[]
  ats_issues: string[]
  recommendations: string[]
  raw?: string
}

export async function roastResume(): Promise<ResumeRoast> {
  const { data } = await api.post<ResumeRoast>('/api/ai/resume/roast')
  return data
}

export type ResumeAdaptTarget = 'ats' | 'hh' | 'vacancy'

export interface ResumeAdaptation {
  id: string
  resume_id: string
  vacancy_id?: string
  vacancy_title?: string
  vacancy_company?: string
  profile_label: string
  target: ResumeAdaptTarget
  content: string
  download_url: string
  is_active: boolean
  created_at: string
}

export interface AdaptResumeResponse {
  adapted_text: string
  download_url: string
  pdf_error?: string
  version?: ResumeAdaptation
}

export async function adaptResumeToVacancy(payload: {
  vacancy_id: string
  profile_label: string
  target: ResumeAdaptTarget
  activate?: boolean
}): Promise<AdaptResumeResponse> {
  const { data } = await api.post<AdaptResumeResponse>('/api/ai/resume/adapt', payload)
  return data
}

export async function fetchResumeAdaptations(): Promise<ResumeAdaptation[]> {
  const { data } = await api.get<ResumeAdaptation[]>('/api/ai/resume/adaptations')
  return data
}

export async function activateResumeAdaptation(id: string): Promise<void> {
  await api.patch(`/api/ai/resume/adaptations/${id}/activate`)
}

export async function deleteResumeAdaptation(id: string): Promise<void> {
  await api.delete(`/api/ai/resume/adaptations/${id}`)
}

export interface AutoApplySettings {
  enabled: boolean
  daily_limit: number
  stacks: string[]
  market: string
  specialization: string
  salary_min: number
  questionnaire: Record<string, string>
  updated_at?: string
}

export interface AutoApplyStatus {
  enabled: boolean
  daily_limit: number
  used_today: number
  running: boolean
}

export interface AutofillForm {
  fields: Record<string, string>
  cover_letter: string
}

export async function fetchAutoApplySettings(): Promise<AutoApplySettings> {
  const { data } = await api.get<AutoApplySettings>('/api/auto-apply/settings')
  return data
}

export async function saveAutoApplySettings(settings: AutoApplySettings): Promise<AutoApplySettings> {
  const { data } = await api.put<AutoApplySettings>('/api/auto-apply/settings', settings)
  return data
}

export async function fetchAutoApplyStatus(): Promise<AutoApplyStatus> {
  const { data } = await api.get<AutoApplyStatus>('/api/auto-apply/status')
  return data
}

export async function runAutoApply(): Promise<void> {
  await api.post('/api/auto-apply/run')
}

export async function fetchAutofillForm(vacancyId: string): Promise<AutofillForm> {
  const { data } = await api.get<AutofillForm>(`/api/auto-apply/form/${vacancyId}`)
  return data
}

export interface AuthTokens {
  access_token: string
  refresh_token: string
}

export async function login(email: string, password: string): Promise<AuthTokens> {
  const { data } = await api.post<AuthTokens>('/api/auth/login', { email, password })
  return data
}

export async function register(email: string, password: string, name: string, referralCode = ''): Promise<AuthTokens> {
  const { data } = await api.post<AuthTokens>('/api/auth/register', { email, password, name, referral_code: referralCode })
  return data
}

export interface SalaryStats {
  avg_salary: number
  min_salary: number
  max_salary: number
  sample_count: number
}

export interface SkillTrend {
  skill: string
  count: number
  trend: 'up' | 'down' | 'flat'
}

export interface SalaryQuery {
  stack?: string
  market: string
  country?: string
  level?: string
  position?: string
}

export async function fetchSalaries(query: SalaryQuery): Promise<SalaryStats> {
  const { data } = await api.get<SalaryStats>('/api/analytics/salaries', { params: query })
  return data
}

export async function fetchTrends(period: string): Promise<SkillTrend[]> {
  const { data } = await api.get<SkillTrend[]>('/api/analytics/trends', { params: { period } })
  return data
}

export interface UserProfile {
  id: string
  email: string
  name: string
  avatar: string
  auth_provider: string
  plan: 'free' | 'premium'
}

export async function fetchProfile(): Promise<UserProfile> {
  const { data } = await api.get<UserProfile>('/api/users/me')
  return data
}

export interface ReferralStats {
  code: string
  registered_count: number
  premium_count: number
}

export async function fetchReferralStats(): Promise<ReferralStats> {
  const { data } = await api.get<ReferralStats>('/api/users/me/referrals')
  return data
}

export interface Achievement {
  code: string
  title: string
  description: string
  points: number
  unlocked_at?: string
  progress: number
  target: number
}

export async function fetchAchievements(): Promise<Achievement[]> {
  const { data } = await api.get<Achievement[]>('/api/users/me/achievements')
  return data
}

export interface NotificationSettings {
  weekly_vacancies: boolean
  status_change: boolean
  follow_up: boolean
}

export async function fetchNotifications(): Promise<NotificationSettings> {
  const { data } = await api.get<NotificationSettings>('/api/users/me/notifications')
  return data
}

export async function updateNotifications(
  patch: Partial<NotificationSettings>,
): Promise<NotificationSettings> {
  const { data } = await api.patch<NotificationSettings>('/api/users/me/notifications', patch)
  return data
}

export interface SavedSearch {
  id: string
  label: string
  url: string
  query: Record<string, unknown>
  email: boolean
  telegram: boolean
  created_at: string
  updated_at: string
}

export async function fetchSavedSearches(): Promise<SavedSearch[]> {
  const { data } = await api.get<SavedSearch[]>('/api/users/me/saved-searches')
  return data
}

export async function saveSearch(payload: {
  label: string
  url: string
  query: Record<string, unknown>
  email: boolean
  telegram: boolean
}): Promise<SavedSearch> {
  const { data } = await api.post<SavedSearch>('/api/users/me/saved-searches', payload)
  return data
}

export async function deleteSavedSearch(id: string): Promise<void> {
  await api.delete(`/api/users/me/saved-searches/${id}`)
}

export interface ResumeInfo {
  resume_id: string
  parsed_skills: string[]
  created_at?: string
}

export async function fetchResume(): Promise<ResumeInfo | null> {
  try {
    const { data } = await api.get<ResumeInfo>('/api/resume')
    return data
  } catch (e: any) {
    if (e?.response?.status === 404) return null
    throw e
  }
}

export async function uploadResume(file: File): Promise<ResumeInfo> {
  const form = new FormData()
  form.append('file', file)
  const { data } = await api.post<ResumeInfo>('/api/resume/upload', form, {
    headers: { 'Content-Type': 'multipart/form-data' },
  })
  return data
}

export async function updateResumeSkills(skills: string[]): Promise<ResumeInfo> {
  const { data } = await api.patch<ResumeInfo>('/api/resume/skills', { skills })
  return data
}

// Оплата Premium — через тарифные карточки ЮMoney на странице профиля.
// Привязка к аккаунту — по email плательщика (см. ProfileView), отдельного
// API создания сессии нет.
