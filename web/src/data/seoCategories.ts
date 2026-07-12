import rawSeoCategories from './seoCategories.json'
import rawVacancyFilterGroups from './vacancyFilterGroups.json'
import { blogPosts } from './blogPosts'

export interface SeoCategory {
  slug: string
  group: string
  title: string
  description: string
  filters: string[]
  cta: string
  target_url?: string
}

export interface FooterLink {
  label: string
  to: string
}

export interface FooterGroup {
  title: string
  links: FooterLink[]
}

export const seoCategories = rawSeoCategories as SeoCategory[]
export const vacancyFilterGroups = rawVacancyFilterGroups as FooterGroup[]

const productLinks = [
  {
    title: 'Продукт',
    links: [
      { label: 'Все вакансии', to: '/vacancies' },
      { label: 'AI-разбор вакансии', to: '/ai' },
      { label: 'CV-прожарка', to: '/cv-roast' },
      { label: 'Аналитика зарплат', to: '/analytics' },
      { label: 'Трекер откликов', to: '/tracker' },
      { label: 'Автоотклики', to: '/auto-apply' },
      { label: 'Блог', to: '/blog' },
    ],
  },
]

const blogLinks = [
  {
    title: 'Гайды',
    links: blogPosts.map((post) => ({ label: post.title, to: `/blog/${post.slug}` })),
  },
]

const seoFooterGroups = Array.from(new Set(seoCategories.map((c) => c.group))).map((group) => ({
  title: group,
  links: seoCategories
    .filter((c) => c.group === group)
    .map((c) => ({ label: c.title, to: `/jobs/${c.slug}` })),
}))

export const footerGroups = [...seoFooterGroups, ...vacancyFilterGroups, ...blogLinks, ...productLinks]
export const vacancyFilterRoutes = vacancyFilterGroups.flatMap((group) => group.links.map((link) => link.to))
export const blogRoutes = blogPosts.map((post) => `/blog/${post.slug}`)

export const sitemapRoutes = [
  '/',
  '/vacancies',
  '/sources',
  '/analytics',
  '/ai',
  '/blog',
  '/cv-roast',
  '/telegram',
  ...seoCategories.map((c) => `/jobs/${c.slug}`),
  ...blogRoutes,
  ...vacancyFilterRoutes,
]
