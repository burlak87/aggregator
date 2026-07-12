import { mkdir, writeFile } from 'node:fs/promises'
import { readFile } from 'node:fs/promises'

const dist = new URL('../dist/', import.meta.url)
const indexHtml = new URL('../dist/index.html', import.meta.url)
const categoriesUrl = new URL('../src/data/seoCategories.json', import.meta.url)
const vacancyFilterGroupsUrl = new URL('../src/data/vacancyFilterGroups.json', import.meta.url)
const blogPostsUrl = new URL('../src/data/blogPosts.json', import.meta.url)
const seoCategories = JSON.parse(await readFile(categoriesUrl, 'utf8'))
const vacancyFilterGroups = JSON.parse(await readFile(vacancyFilterGroupsUrl, 'utf8'))
const blogPosts = JSON.parse(await readFile(blogPostsUrl, 'utf8'))
const vacancyFilterRoutes = vacancyFilterGroups.flatMap((group) => group.links.map((link) => link.to))

const routes = [
  '/',
  '/vacancies',
  '/sources',
  '/analytics',
  '/ai',
  '/blog',
  '/cv-roast',
  '/telegram',
  ...seoCategories.map((category) => `/jobs/${category.slug}`),
  ...blogPosts.map((post) => `/blog/${post.slug}`),
  ...vacancyFilterRoutes,
]

const baseUrl = process.env.SITE_URL || 'https://job-aggregator.local'
const prerenderPaths = [...new Set(routes.map((route) => new URL(route, baseUrl).pathname))]

function escapeXml(s) {
  return s.replaceAll('&', '&amp;').replaceAll('<', '&lt;').replaceAll('>', '&gt;')
}

function escapeHtml(s) {
  return escapeXml(String(s)).replaceAll('"', '&quot;')
}

function escapeJsonLd(value) {
  return JSON.stringify(value).replaceAll('</script', '<\\/script')
}

function routeName(route) {
  if (route === '/') return 'OfferPilot'
  if (route === '/vacancies') return 'Вакансии'
  if (route === '/sources') return 'Источники вакансий'
  if (route === '/analytics') return 'Аналитика зарплат'
  if (route === '/ai') return 'ИИ-разбор вакансий'
  if (route === '/blog') return 'Блог'
  if (route === '/cv-roast') return 'CV-roast и ATS'
  if (route === '/telegram') return 'Telegram Mini App'
  const category = seoCategories.find((item) => route === `/jobs/${item.slug}`)
  if (category) return category.title
  const post = blogPosts.find((item) => route === `/blog/${item.slug}`)
  if (post) return post.title
  return 'OfferPilot'
}

function schemaForRoute(route, meta, canonical) {
  const graph = [
    {
      '@type': 'Organization',
      '@id': `${baseUrl}/#organization`,
      name: 'OfferPilot',
      url: baseUrl,
      description: 'Агрегатор IT-вакансий с рейтингом, AI-анализом, ATS-адаптацией резюме и зарплатной аналитикой.',
    },
    {
      '@type': 'WebSite',
      '@id': `${baseUrl}/#website`,
      name: 'OfferPilot',
      url: baseUrl,
      publisher: { '@id': `${baseUrl}/#organization` },
      potentialAction: {
        '@type': 'SearchAction',
        target: `${baseUrl}/vacancies?q={search_term_string}`,
        'query-input': 'required name=search_term_string',
      },
    },
    {
      '@type': 'BreadcrumbList',
      itemListElement: [
        { '@type': 'ListItem', position: 1, name: 'OfferPilot', item: baseUrl },
        { '@type': 'ListItem', position: 2, name: routeName(route), item: canonical },
      ],
    },
  ]

  const category = seoCategories.find((item) => route === `/jobs/${item.slug}`)
  if (category) {
    graph.push({
      '@type': 'CollectionPage',
      '@id': `${canonical}#collection`,
      name: category.title,
      description: category.description,
      url: canonical,
      isPartOf: { '@id': `${baseUrl}/#website` },
      about: category.filters.map((filter) => ({ '@type': 'Thing', name: filter })),
      potentialAction: {
        '@type': 'SearchAction',
        target: new URL(category.target_url || '/vacancies', baseUrl).toString(),
      },
    })
  } else if (route === '/blog') {
    graph.push({
      '@type': 'Blog',
      '@id': `${canonical}#blog`,
      name: meta.title,
      description: meta.description,
      url: canonical,
      blogPost: blogPosts.map((post) => ({ '@type': 'BlogPosting', headline: post.title, url: new URL(`/blog/${post.slug}`, baseUrl).toString() })),
    })
  } else {
    const post = blogPosts.find((item) => route === `/blog/${item.slug}`)
    if (post) {
      graph.push({
        '@type': 'BlogPosting',
        '@id': `${canonical}#article`,
        headline: post.title,
        description: post.description,
        url: canonical,
        author: { '@id': `${baseUrl}/#organization` },
        publisher: { '@id': `${baseUrl}/#organization` },
        articleSection: post.category,
      })
    } else {
      graph.push({
        '@type': 'WebPage',
        '@id': `${canonical}#webpage`,
        name: meta.title,
        description: meta.description,
        url: canonical,
        isPartOf: { '@id': `${baseUrl}/#website` },
      })
    }
  }

  return { '@context': 'https://schema.org', '@graph': graph }
}

function pageMeta(route) {
  if (route === '/') {
    return {
      title: 'OfferPilot — ИИ-поиск вакансий, рейтинг и зарплатная аналитика',
      description: 'Лендинг OfferPilot: пробный доступ за 1 ₽, ИИ-разбор вакансий, оценка совпадения, красные флаги, трекер откликов и зарплатная аналитика по стекам.',
    }
  }
  if (route === '/ai') {
    return {
      title: 'ИИ-разбор вакансии — оценка совпадения, красные флаги и навыки',
      description: 'Отдельная посадочная про ИИ-анализ вакансии относительно резюме: подходит ли роль, что проверить и как адаптировать отклик.',
    }
  }
  if (route === '/sources') {
    return {
      title: 'Источники вакансий OfferPilot — покрытие парсеров и статус',
      description: 'Статус источников агрегатора вакансий: активные площадки, рабочие парсеры, количество вакансий и свежесть обновлений.',
    }
  }
  if (route === '/blog') {
    return {
      title: 'Блог OfferPilot — поиск работы, ATS и зарплаты',
      description: 'Гайды про поиск работы, ATS-резюме, красные флаги вакансий, сохранённые поиски и зарплатную аналитику.',
    }
  }
  if (route === '/telegram') {
    return {
      title: 'Telegram Mini App OfferPilot — вакансии, CV и автоотклики',
      description: 'Компактный Telegram-кабинет OfferPilot: быстрый доступ к вакансиям, CV-рерайту, автооткликам и профилю.',
    }
  }
  const category = seoCategories.find((item) => route === `/jobs/${item.slug}`)
  if (category) {
    return {
      title: `${category.title} — подборка вакансий OfferPilot`,
      description: category.description,
    }
  }
  const post = blogPosts.find((item) => route === `/blog/${item.slug}`)
  if (post) {
    return {
      title: `${post.title} — блог OfferPilot`,
      description: post.description,
    }
  }
  return {
    title: 'OfferPilot — агрегатор IT-вакансий',
    description: 'IT-вакансии с рейтингом, фильтрами, ИИ-анализом и зарплатной аналитикой.',
  }
}

function renderLinks(title, links) {
  return `<section><h2>${escapeHtml(title)}</h2><ul>${links
    .map((link) => `<li><a href="${escapeHtml(link.to)}">${escapeHtml(link.label)}</a></li>`)
    .join('')}</ul></section>`
}

function renderHome() {
  return `
    <main class="seo-prerender">
      <section>
        <p>OfferPilot · ИИ-поиск IT-вакансий</p>
        <h1>Поиск работы, который показывает сильные вакансии раньше шума</h1>
        <p>Пробный доступ за 1 ₽ на 7 дней с автосписанием. Карьерный консультант стоит 15 000 ₽, а OfferPilot показывает рейтинг, оценку совпадения, красные флаги, зарплатную аналитику и трекер откликов в одном интерфейсе.</p>
        <p>В базе 1 180+ вакансий, 740+ пользователей и 12 источников. Сегодня доступно 21/50 пробных мест.</p>
      </section>
      <section>
        <h2>Как работает</h2>
        <ol>
          <li>Собираем вакансии из hh.ru, Habr Career, Getmatch, Remote OK и других источников.</li>
          <li>Оцениваем рейтинг вакансии, зарплату, компанию, источник, формат, индустрию и релокацию.</li>
          <li>ИИ показывает оценку совпадения, красные флаги, недостающие навыки и следующий шаг.</li>
        </ol>
      </section>
      <section>
        <h2>Было → Стало</h2>
        <p>Было: 12 вкладок, ручная проверка зарплаты и забытые отклики. Стало: одна лента с рейтингом, ИИ-разбором, зарплатными графиками и трекером.</p>
      </section>
      <section>
        <h2>OfferPilot против ChatGPT</h2>
        <p>ChatGPT требует ручной перенос вакансии и резюме. OfferPilot анализирует вакансию в контексте рынка: компания, источник, рейтинг, зарплатный ориентир, оценка совпадения и следующий шаг уже связаны вместе.</p>
      </section>
      <section>
        <h2>Тарифы</h2>
        <ul>
          <li>Бесплатно: 0 ₽, 15 просмотров в день и 5 активных слотов трекера.</li>
          <li>Пробный доступ: 1 ₽ за 7 дней расширенного тарифа.</li>
          <li>Расширенный год: выгода −45%, безлимитные просмотры, автоотклики до 200/день, экспорт аналитики.</li>
        </ul>
      </section>
      <section>
        <h2>Уникальное преимущество</h2>
        <p>Зарплатная аналитика по стекам с графиками и экспортом помогает сравнивать офферы по уровню, формату, рынку и источнику.</p>
      </section>
      ${renderLinks('Категорийные страницы', seoCategories.slice(0, 10).map((item) => ({ label: item.title, to: `/jobs/${item.slug}` })))}
      ${renderLinks('Блог', blogPosts.map((item) => ({ label: item.title, to: `/blog/${item.slug}` })))}
    </main>
  `
}

function renderAi() {
  return `
    <main class="seo-prerender">
      <section>
        <h1>ИИ-разбор вакансии до отклика</h1>
        <p>Получите оценку совпадения, красные флаги, недостающие навыки и короткое объяснение по конкретной вакансии относительно вашего резюме.</p>
      </section>
      <section>
        <h2>Пример отчёта</h2>
        <p>Go-разработчик серверной части: оценка совпадения 82%. Подходит по Go, PostgreSQL и удалённому формату. Проверить перегруз роли и процесс пересмотра результатов.</p>
      </section>
      <section>
        <h2>Методология</h2>
        <ol>
          <li>Сравнение стека, уровня, формата и опыта с резюме.</li>
          <li>Риск-профиль: мутные ожидания, отсутствие зарплаты, перегруженная роль.</li>
          <li>Решение: откликнуться, адаптировать резюме или пропустить вакансию.</li>
        </ol>
      </section>
    </main>
  `
}

function renderCategory(category) {
  const target = category.target_url || '/vacancies'
  const siblingLinks = seoCategories
    .filter((item) => item.group === category.group && item.slug !== category.slug)
    .slice(0, 6)
    .map((item) => ({ label: item.title, to: `/jobs/${item.slug}` }))
  return `
    <main class="seo-prerender">
      <section>
        <p>Категорийная страница</p>
        <h1>${escapeHtml(category.title)}</h1>
        <p>${escapeHtml(category.description)}</p>
        <p>${category.filters.map((filter) => `<span>${escapeHtml(filter)}</span>`).join(' ')}</p>
      </section>
      <section>
        <h2>Что есть в подборке</h2>
        <ul>
          <li>Рейтинг вакансий по качеству, свежести, зарплате и полноте описания.</li>
          <li>ИИ-разбор: оценка совпадения, красные флаги и недостающие навыки перед откликом.</li>
          <li>Зарплатная аналитика по стекам и экспорт для сравнения офферов.</li>
        </ul>
        <a href="${escapeHtml(target)}">${escapeHtml(category.cta)}</a>
      </section>
      ${siblingLinks.length ? renderLinks('Похожие подборки', siblingLinks) : ''}
      ${renderLinks('Полезные фильтры', vacancyFilterRoutes.slice(0, 10).map((to) => ({ label: to.replace('/vacancies?', 'Фильтр: '), to })))}
    </main>
  `
}

function renderBlogIndex() {
  return `
    <main class="seo-prerender">
      <section>
        <h1>Поиск работы, ATS и зарплатная аналитика</h1>
        <p>Контентные страницы для органического трафика: разбор вакансий, резюме, алерты и переговоры о зарплате.</p>
      </section>
      ${renderLinks('Статьи', blogPosts.map((post) => ({ label: post.title, to: `/blog/${post.slug}` })))}
    </main>
  `
}

function renderBlogPost(post) {
  return `
    <main class="seo-prerender">
      <article>
        <p>${escapeHtml(post.category)} · ${escapeHtml(post.minutes)} мин</p>
        <h1>${escapeHtml(post.title)}</h1>
        <p>${escapeHtml(post.description)}</p>
        ${post.content.map((paragraph) => `<p>${escapeHtml(paragraph)}</p>`).join('')}
      </article>
    </main>
  `
}

function renderGeneric(route) {
  const label = route === '/vacancies' ? 'Вакансии' : route === '/sources' ? 'Источники вакансий' : route === '/analytics' ? 'Аналитика зарплат' : route === '/cv-roast' ? 'CV-прожарка' : route === '/telegram' ? 'Telegram Mini App' : 'OfferPilot'
  return `
    <main class="seo-prerender">
      <section>
        <h1>${escapeHtml(label)}</h1>
        <p>OfferPilot помогает искать IT-вакансии с рейтингом, фильтрами, ИИ-анализом и зарплатной аналитикой.</p>
      </section>
    </main>
  `
}

function prerenderContent(route) {
  if (route === '/') return renderHome()
  if (route === '/ai') return renderAi()
  if (route === '/blog') return renderBlogIndex()
  const category = seoCategories.find((item) => route === `/jobs/${item.slug}`)
  if (category) return renderCategory(category)
  const post = blogPosts.find((item) => route === `/blog/${item.slug}`)
  if (post) return renderBlogPost(post)
  return renderGeneric(route)
}

function renderHtml(route) {
  const meta = pageMeta(route)
  const canonical = new URL(route, baseUrl).toString()
  const schema = schemaForRoute(route, meta, canonical)
  return baseHtml
    .replace(/<title>.*?<\/title>/, `<title>${escapeHtml(meta.title)}</title>`)
    .replace('</head>', `    <meta name="description" content="${escapeHtml(meta.description)}" />\n    <link rel="canonical" href="${escapeHtml(canonical)}" />\n    <script type="application/ld+json">${escapeJsonLd(schema)}</script>\n  </head>`)
    .replace('<div id="app"></div>', `<div id="app">${prerenderContent(route)}</div>`)
}

const baseHtml = await readFile(indexHtml, 'utf8')
await writeFile(indexHtml, renderHtml('/'))

for (const route of prerenderPaths.filter((r) => r !== '/')) {
  const dir = new URL(`.${route}/`, dist)
  await mkdir(dir, { recursive: true })
  await writeFile(new URL('index.html', dir), renderHtml(route))
}

const sitemap = `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
${routes
  .map((route) => {
    const loc = escapeXml(new URL(route, baseUrl).toString())
    return `  <url><loc>${loc}</loc><changefreq>daily</changefreq><priority>${route === '/' ? '1.0' : '0.8'}</priority></url>`
  })
  .join('\n')}
</urlset>
`

await writeFile(new URL('sitemap.xml', dist), sitemap)
await writeFile(
  new URL('robots.txt', dist),
  `User-agent: *
Allow: /
Sitemap: ${new URL('/sitemap.xml', baseUrl).toString()}
`,
)

console.log(`Prerendered ${routes.length} routes and sitemap.xml`)
