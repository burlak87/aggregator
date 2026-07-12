<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { seoCategories } from '@/data/seoCategories'
import { blogPosts } from '@/data/blogPosts'
import { brand } from '@/config/brand'
import { useThemeStore } from '@/stores/theme'
import { fetchTopRankedVacancies, type Vacancy } from '@/api/client'

const theme = useThemeStore()

const stats = [
  { value: '1 180+', label: 'вакансий в базе' },
  { value: '740+', label: 'пользователей смотрят рынок' },
  { value: '12', label: 'источников' },
  { value: '21/50', label: 'пробных мест сегодня' },
]

const workflow = [
  ['01', 'Собираем рынок', 'Вакансии из hh.ru, Habr Career, Getmatch, Remote OK и других источников попадают в одну ленту.'],
  ['02', 'Оцениваем качество', 'Рейтинг, зарплата, компания, источник, формат, индустрия и релокация видны до открытия карточки.'],
  ['03', 'Помогаем решить', 'ИИ показывает оценку совпадения, красные флаги и недостающие навыки перед откликом.'],
]

const fallbackVacancies: Vacancy[] = [
  {
    id: 'demo',
    source: 'OfferPilot',
    title: 'Старший Go-разработчик',
    company: 'Fintech Lab',
    location: 'Удалённо',
    url: '',
    description: '',
    requirements: '',
    skills: ['Go', 'PostgreSQL', 'Kafka'],
    salary: 350000,
    salary_max: 0,
    currency: '₽',
    market: 'cis',
    work_format: 'remote',
    level: 'senior',
    specialization: 'development',
    industry: 'fintech',
    relocation: false,
    published: '',
    rank: 86,
    match_score: 82,
  },
]

const tariffs = [
  ['Бесплатно', '0 ₽', '15 просмотров в день, 5 активных слотов трекера, базовый поиск.', 'Старт'],
  ['Пробный доступ', '1 ₽', '7 дней расширенного тарифа с автосписанием: ИИ-разбор, аналитика, расширенный трекер.', 'Лучший старт'],
  ['Расширенный год', '−45%', 'Безлимитные просмотры, автоотклики до 200/день, экспорт аналитики.', 'Выгода'],
]

const proofCards = [
  ['Было', '12 вкладок, ручная проверка зарплаты, непонятный риск роли и забытые отклики.'],
  ['Стало', 'Одна лента с рейтингом, оценкой совпадения, красными флагами, зарплатными графиками и трекером.'],
]

const comparison = [
  ['ChatGPT', 'Нужен ручной копипаст вакансии и резюме. Нет источников, фильтров, истории откликов и рыночной зарплатной базы.'],
  ['OfferPilot', 'Вакансия уже в контексте рынка: компания, источник, рейтинг, зарплатный ориентир, оценка совпадения и следующий шаг.'],
]

const premiumRows = [
  ['Просмотры вакансий', '15 в день', 'Безлимит'],
  ['Трекер откликов', '5 активных слотов', 'Расширенный трекер'],
  ['ИИ-разбор вакансии', 'Примеры и пробный просмотр', 'оценка совпадения, красные флаги, навыки'],
  ['Аналитика зарплат', 'Обзор', 'Графики по стекам и экспорт'],
  ['Автоотклики', 'Нет', 'До 200 в день'],
]

const testimonials = [
  ['Алексей, Go-разработчик', 'За вечер отсеял слабые вакансии и оставил 9 нормальных вместо бесконечной прокрутки.'],
  ['Мария, продуктовый аналитик', 'Красные флаги помогли не идти в процесс, где роль была на троих людей.'],
  ['Илья, фронтенд-разработчик', 'Экспорт зарплатной аналитики пригодился на переговорах по вилке.'],
]

const faq = [
  ['Чем это лучше обычного поиска?', 'OfferPilot соединяет вакансии, ИИ-разбор, зарплатную аналитику и трекер, а не просто показывает список ссылок.'],
  ['Что входит в бесплатный доступ?', '15 просмотров вакансий в день и 5 активных слотов трекера. Этого достаточно, чтобы попробовать основной сценарий.'],
  ['Зачем расширенный тариф?', 'Расширенный тариф открывает ИИ-функции, безлимитные просмотры, экспорт аналитики, автоотклики и расширенный трекер.'],
  ['Как работает пробный доступ?', 'Пробный доступ стоит 1 ₽ за 7 дней и затем переходит в расширенный тариф с автосписанием. Перед оплатой показываем почту и условия тарифа.'],
]

const secondsLeft = ref(6 * 60 * 60 + 18 * 60 + 42)
const topVacancies = ref<Vacancy[]>(fallbackVacancies)
const activeVacancyIndex = ref(0)
let timer: number | undefined
let panelTimer: number | undefined

const urgencyTimer = computed(() => {
  const hours = Math.floor(secondsLeft.value / 3600)
  const minutes = Math.floor((secondsLeft.value % 3600) / 60)
  const seconds = secondsLeft.value % 60
  return [hours, minutes, seconds].map((v) => String(v).padStart(2, '0')).join(':')
})

const activeVacancy = computed(() => topVacancies.value[activeVacancyIndex.value] ?? fallbackVacancies[0])
const panelSignals = computed(() => {
  const vacancy = activeVacancy.value
  return [
    ['совпадение', vacancy.match_score ? `${vacancy.match_score}%` : 'демо', 'с резюме'],
    ['рейтинг', String(vacancy.rank || 0), 'качество вакансии'],
    ['зарплата', compactSalary(vacancy), vacancy.salary || vacancy.salary_max ? 'вилка' : 'не указана'],
  ]
})

const activeVacancyMeta = computed(() => {
  const vacancy = activeVacancy.value
  return [formatWorkFormat(vacancy.work_format), vacancy.industry, compactSalary(vacancy)]
    .filter(Boolean)
    .join(' · ')
})

onMounted(() => {
  timer = window.setInterval(() => {
    secondsLeft.value = secondsLeft.value > 0 ? secondsLeft.value - 1 : 0
  }, 1000)
  void loadTopVacancies()
  panelTimer = window.setInterval(() => {
    nextVacancy()
  }, 5500)
})

onBeforeUnmount(() => {
  if (timer) window.clearInterval(timer)
  if (panelTimer) window.clearInterval(panelTimer)
})

async function loadTopVacancies() {
  try {
    const vacancies = await fetchTopRankedVacancies(7)
    topVacancies.value = vacancies.length ? vacancies : fallbackVacancies
    activeVacancyIndex.value = 0
  } catch {
    topVacancies.value = fallbackVacancies
  }
}

function nextVacancy() {
  activeVacancyIndex.value = (activeVacancyIndex.value + 1) % topVacancies.value.length
}

function prevVacancy() {
  activeVacancyIndex.value =
    (activeVacancyIndex.value - 1 + topVacancies.value.length) % topVacancies.value.length
}

function selectVacancy(index: number) {
  activeVacancyIndex.value = index
}

function compactSalary(vacancy: Vacancy) {
  const currency = vacancy.currency || ''
  if (!vacancy.salary && !vacancy.salary_max) return ''
  if (vacancy.salary && vacancy.salary_max) return `${formatCompact(vacancy.salary)}-${formatCompact(vacancy.salary_max)} ${currency}`
  if (vacancy.salary) return `от ${formatCompact(vacancy.salary)} ${currency}`
  return `до ${formatCompact(vacancy.salary_max)} ${currency}`
}

function formatCompact(value: number) {
  if (value >= 1000) return `${Math.round(value / 1000)}k`
  return String(value)
}

function formatWorkFormat(value: string) {
  const labels: Record<string, string> = {
    remote: 'Удалённо',
    office: 'Офис',
    hybrid: 'Гибрид',
  }
  return labels[value] ?? value
}

</script>

<template>
  <div class="landing-shell" :class="{ 'landing-shell--dark': theme.theme === 'dark' }">
    <section class="hero">
      <div class="hero__content">
        <p class="eyebrow">{{ brand.name }} · {{ brand.tagline }}</p>
        <h1>Поиск работы, который показывает сильные вакансии раньше шума</h1>
        <p class="hero__lead">
          ИИ-разбор, рейтинг вакансий, сохранённые фильтры, зарплатная аналитика и трекер откликов в одном спокойном рабочем интерфейсе.
        </p>
        <div class="price-anchor">
          <span>Консультант по карьере — 15 000 ₽</span>
          <strong>Пробный доступ — 1 ₽ за 7 дней</strong>
        </div>
        <div class="hero__actions">
          <RouterLink to="/register" class="btn btn--primary">Пробный доступ за 1 ₽</RouterLink>
          <RouterLink to="/ai" class="btn btn--secondary">Посмотреть ИИ-разбор</RouterLink>
          <RouterLink to="/vacancies" class="btn btn--ghost">Открыть вакансии</RouterLink>
        </div>
        <div class="urgency">
          <span>21/50 пробных мест сегодня</span>
          <strong>{{ urgencyTimer }}</strong>
        </div>
      </div>

      <div class="product-panel" aria-label="Пример интерфейса">
        <div class="product-panel__top">
          <span>Панель OfferPilot</span>
          <span class="status">топ-7</span>
        </div>
        <div class="vacancy-preview">
          <div>
            <p class="label">Вакансия</p>
            <h2>{{ activeVacancy.title }}</h2>
            <p>{{ activeVacancy.company || 'Без компании' }}</p>
            <p>{{ activeVacancyMeta }}</p>
          </div>
          <div class="score">
            <span>рейтинг</span>
            <strong>{{ activeVacancy.rank }}</strong>
          </div>
        </div>
        <div class="signals">
          <div v-for="item in panelSignals" :key="item[0]">
            <span>{{ item[0] }}</span>
            <strong>{{ item[1] }}</strong>
            <small>{{ item[2] }}</small>
          </div>
        </div>
        <div class="report-strip">
          <p>{{ activeVacancy.skills?.slice(0, 2).join(' и ') || 'Навыки не указаны' }}</p>
          <p class="risk">Проверить требования и процесс ревью</p>
          <p>Источник: {{ activeVacancy.source }}</p>
        </div>
        <div class="panel-slider" aria-label="Слайдер лучших вакансий">
          <button type="button" aria-label="Предыдущая вакансия" @click="prevVacancy">‹</button>
          <div class="panel-slider__dots">
            <button
              v-for="(_, index) in topVacancies"
              :key="index"
              type="button"
              :class="{ 'panel-slider__dot--active': index === activeVacancyIndex }"
              :aria-label="`Вакансия ${index + 1}`"
              @click="selectVacancy(index)"
            />
          </div>
          <button type="button" aria-label="Следующая вакансия" @click="nextVacancy">›</button>
        </div>
      </div>
    </section>

    <section class="stats-band">
      <div v-for="stat in stats" :key="stat.label">
        <strong>{{ stat.value }}</strong>
        <span>{{ stat.label }}</span>
      </div>
    </section>

    <section class="section">
      <div class="section__head">
        <p class="eyebrow">[ 01 ] Как работает</p>
        <h2>Один сценарий вместо десяти вкладок</h2>
      </div>
      <div class="workflow">
        <article v-for="step in workflow" :key="step[0]">
          <span>{{ step[0] }}</span>
          <h3>{{ step[1] }}</h3>
          <p>{{ step[2] }}</p>
        </article>
      </div>
    </section>

    <section class="section section--trust">
      <div class="section__head">
        <p class="eyebrow">[ 02 ] Доверие</p>
        <h2>Показываем, что меняется после анализа</h2>
      </div>
      <div class="proof-grid">
        <article v-for="card in proofCards" :key="card[0]">
          <span>{{ card[0] }}</span>
          <p>{{ card[1] }}</p>
        </article>
      </div>
    </section>

    <section class="section section--split">
      <div>
        <p class="eyebrow">[ 03 ] ИИ-разбор</p>
        <h2>Понять вакансию до отклика</h2>
        <p>
          Отдельная посадочная показывает, как ИИ оценивает вакансию относительно вашего резюме: оценка совпадения, красные флаги, недостающие навыки и короткое объяснение.
        </p>
        <RouterLink to="/ai" class="btn btn--secondary">Открыть страницу ИИ-разбора</RouterLink>
      </div>
      <div class="analysis-card">
        <div class="analysis-card__score">
          <span>совпадение</span>
          <strong>82%</strong>
        </div>
        <p>Сильное совпадение по Go/PostgreSQL и удалённому формату.</p>
        <p class="risk">Красный флаг: в требованиях смешаны серверная разработка и инфраструктурные задачи.</p>
        <p>Следующий шаг: адаптировать резюме под Kafka/Kubernetes.</p>
      </div>
    </section>

    <section class="section section--white">
      <div class="section__head">
        <p class="eyebrow">[ 04 ] Сравнение</p>
        <h2>Не промпт в ChatGPT, а продуктовый разбор рынка</h2>
      </div>
      <div class="compare-grid">
        <article v-for="item in comparison" :key="item[0]" :class="{ 'compare-grid__featured': item[0] === 'OfferPilot' }">
          <h3>{{ item[0] }}</h3>
          <p>{{ item[1] }}</p>
        </article>
      </div>
    </section>

    <section class="section section--white">
      <div class="section__head">
        <p class="eyebrow">[ 05 ] Тарифы</p>
        <h2>Пробный доступ, понятные лимиты и выгода за год</h2>
      </div>
      <div class="pricing">
        <article v-for="tariff in tariffs" :key="tariff[0]" :class="{ 'pricing__featured': tariff[0] === 'Пробный доступ' }">
          <span v-if="tariff[3]" class="badge">{{ tariff[3] }}</span>
          <h3>{{ tariff[0] }}</h3>
          <strong>{{ tariff[1] }}</strong>
          <p>{{ tariff[2] }}</p>
        </article>
      </div>
      <div class="premium-table" aria-label="Сравнение бесплатного и расширенного доступа">
        <div class="premium-table__row premium-table__head">
          <span>Возможность</span>
          <span>Бесплатно</span>
          <span>Расширенный</span>
        </div>
        <div v-for="row in premiumRows" :key="row[0]" class="premium-table__row">
          <span>{{ row[0] }}</span>
          <span>{{ row[1] }}</span>
          <strong>{{ row[2] }}</strong>
        </div>
      </div>
    </section>

    <section class="section">
      <div class="section__head">
        <p class="eyebrow">[ 06 ] Уникальное преимущество</p>
        <h2>Зарплатная аналитика по стекам с графиками и экспортом</h2>
      </div>
      <div class="salary-story">
        <div>
          <span>Go удалённо</span>
          <strong>350k ₽</strong>
        </div>
        <div>
          <span>Python СНГ</span>
          <strong>270k ₽</strong>
        </div>
        <div>
          <span>Фронтенд глобально</span>
          <strong>$5.2k</strong>
        </div>
      </div>
      <p class="section-note">
        Пользователь видит не одну среднюю цифру, а сравнение по стеку, уровню, формату и источнику. Экспорт помогает готовиться к переговорам по офферу.
      </p>
    </section>

    <section class="section section--white">
      <div class="section__head">
        <p class="eyebrow">[ 07 ] Отзывы</p>
        <h2>Как это выглядит для кандидата</h2>
      </div>
      <div class="testimonial-grid">
        <article v-for="item in testimonials" :key="item[0]">
          <p>{{ item[1] }}</p>
          <strong>{{ item[0] }}</strong>
        </article>
      </div>
    </section>

    <section class="section">
      <div class="section__head">
        <p class="eyebrow">[ 08 ] Контент</p>
        <h2>Гайды, которые ведут в продукт</h2>
      </div>
      <div class="blog-grid">
        <RouterLink v-for="post in blogPosts.slice(0, 3)" :key="post.slug" :to="`/blog/${post.slug}`">
          <span>{{ post.category }}</span>
          <h3>{{ post.title }}</h3>
          <p>{{ post.description }}</p>
        </RouterLink>
      </div>
    </section>

    <section class="section section--catalog">
      <div class="section__head">
        <p class="eyebrow">[ 09 ] SEO-подборки</p>
        <h2>Категорийные страницы для органического трафика</h2>
      </div>
      <div class="category-grid">
        <RouterLink v-for="cat in seoCategories.slice(0, 6)" :key="cat.slug" :to="`/jobs/${cat.slug}`">
          <h3>{{ cat.title }}</h3>
          <p>{{ cat.description }}</p>
        </RouterLink>
      </div>
    </section>

    <section class="section">
      <div class="section__head">
        <p class="eyebrow">[ 10 ] FAQ</p>
        <h2>Коротко по делу</h2>
      </div>
      <div class="faq-grid">
        <article v-for="item in faq" :key="item[0]">
          <h3>{{ item[0] }}</h3>
          <p>{{ item[1] }}</p>
        </article>
      </div>
    </section>
  </div>
</template>

<style scoped>
.landing-shell {
  --milk: #fbf7ed;
  --white: #ffffff;
  --raised: #fffdf8;
  --navy: #123b73;
  --navy-dark: #0d2d57;
  --sky: #64c7e8;
  --green: #2f8f62;
  --brown: #6b4a2f;
  --burgundy: #7a1f2b;
  --gray: #6b7280;
  --line: #d8d0c1;
  --text: #1f2933;
  background: var(--milk);
  color: var(--text);
  margin: -1.5rem calc(50% - 50vw);
  width: 100vw;
}

.landing-shell--dark {
  --milk: #0b1014;
  --white: #121b24;
  --raised: #182634;
  --navy: #b9dcff;
  --navy-dark: #0a1017;
  --sky: #72d4f2;
  --green: #7be0a4;
  --brown: #e4c297;
  --burgundy: #ff9dad;
  --gray: #c3cfda;
  --line: #2c3d4e;
  --text: #f3f8fb;
  background: var(--milk);
  color: var(--text);
}

.landing-shell--dark .hero,
.landing-shell--dark .stats-band,
.landing-shell--dark .section--white,
.landing-shell--dark .section--catalog {
  background:
    radial-gradient(circle at 12% 0%, rgba(114, 212, 242, .13), transparent 34rem),
    var(--white);
}

.landing-shell--dark .vacancy-preview,
.landing-shell--dark .signals > div,
.landing-shell--dark .analysis-card,
.landing-shell--dark .workflow article,
.landing-shell--dark .pricing article,
.landing-shell--dark .blog-grid a,
.landing-shell--dark .faq-grid article,
.landing-shell--dark .category-grid a,
.landing-shell--dark .proof-grid article,
.landing-shell--dark .compare-grid article,
.landing-shell--dark .premium-table,
.landing-shell--dark .testimonial-grid article,
.landing-shell--dark .salary-story > div {
  background: var(--raised);
  border-color: rgba(185, 220, 255, .18);
}

.landing-shell--dark .product-panel {
  background: #0f1720;
  border-color: rgba(114, 212, 242, .24);
  box-shadow: 0 28px 80px rgba(0, 0, 0, .55);
}

.landing-shell--dark .report-strip {
  background: #071018;
  color: #e8f5ff;
}

.landing-shell--dark .btn--primary {
  color: #062113;
}

.landing-shell--dark .btn--secondary {
  color: #062536;
}

.landing-shell--dark .btn--ghost {
  background: rgba(255, 255, 255, .04);
}

.hero {
  align-items: center;
  background: var(--white);
  border-bottom: 2px solid var(--line);
  color: var(--text);
  display: grid;
  gap: 3rem;
  grid-template-columns: minmax(0, 1fr) 430px;
  margin: 0;
  max-width: none;
  padding: 5rem max(1rem, calc((100vw - 1180px) / 2));
}

.eyebrow {
  color: var(--green);
  font-size: .78rem;
  font-weight: 800;
  letter-spacing: .08em;
  margin: 0;
  text-transform: uppercase;
}

.hero .eyebrow {
  color: var(--green);
}

.hero h1,
.section h2 {
  letter-spacing: 0;
}

.hero h1 {
  font-size: clamp(2.6rem, 6vw, 5.6rem);
  line-height: .98;
  margin: 1rem 0 0;
  max-width: 760px;
}

.hero__lead {
  color: var(--gray);
  font-size: 1.12rem;
  line-height: 1.65;
  margin: 1.4rem 0 0;
  max-width: 620px;
}

.price-anchor {
  align-items: center;
  display: flex;
  flex-wrap: wrap;
  gap: .75rem;
  margin-top: 1.5rem;
}

.price-anchor span {
  color: var(--gray);
  text-decoration: line-through;
}

.price-anchor strong {
  background: color-mix(in srgb, var(--green) 14%, var(--white));
  border: 2px solid color-mix(in srgb, var(--green) 42%, var(--line));
  border-radius: 999px;
  color: var(--green);
  padding: .45rem .75rem;
}

.hero__actions {
  display: flex;
  flex-wrap: wrap;
  gap: .75rem;
  margin-top: 2rem;
}

.urgency {
  align-items: center;
  color: var(--gray);
  display: flex;
  flex-wrap: wrap;
  gap: .75rem;
  margin-top: 1rem;
}

.urgency strong {
  color: var(--burgundy);
  font-variant-numeric: tabular-nums;
}

.btn {
  align-items: center;
  border-radius: 8px;
  display: inline-flex;
  font-size: .92rem;
  font-weight: 800;
  justify-content: center;
  min-height: 44px;
  padding: .7rem 1rem;
}

.btn--primary {
  background: var(--green);
  color: var(--white);
}

.btn--secondary {
  background: var(--sky);
  color: #123b73;
}

.btn--ghost {
  border: 2px solid var(--line);
  color: var(--navy);
}

.product-panel {
  background: var(--milk);
  border: 2px solid var(--line);
  border-radius: 8px;
  box-shadow: 0 24px 70px rgba(0, 0, 0, .25);
  color: var(--navy);
  padding: 1rem;
}

.product-panel__top,
.vacancy-preview,
.analysis-card__score {
  align-items: center;
  display: flex;
  justify-content: space-between;
}

.product-panel__top {
  border-bottom: 2px solid var(--line);
  font-weight: 800;
  padding-bottom: .8rem;
}

.status,
.badge {
  background: var(--green);
  border-radius: 999px;
  color: var(--white);
  font-size: .72rem;
  font-weight: 800;
  padding: .25rem .55rem;
}

.vacancy-preview,
.signals > div,
.analysis-card,
.workflow article,
.pricing article,
.blog-grid a,
.faq-grid article {
  background: var(--raised);
  border: 2px solid var(--line);
  border-radius: 8px;
}

.vacancy-preview {
  gap: 1rem;
  margin-top: 1rem;
  padding: 1rem;
}

.label,
.score span,
.signals span {
  color: var(--gray);
  font-size: .72rem;
  margin: 0;
  text-transform: uppercase;
}

.vacancy-preview h2 {
  font-size: 1.1rem;
  margin: .2rem 0;
}

.vacancy-preview p {
  color: var(--gray);
  font-size: .9rem;
  margin: 0;
}

.score {
  text-align: right;
}

.score strong {
  color: var(--green);
  display: block;
  font-size: 2rem;
}

.panel-slider {
  align-items: center;
  display: flex;
  gap: .75rem;
  justify-content: space-between;
  margin-top: .75rem;
}

.panel-slider > button {
  align-items: center;
  background: var(--raised);
  border: 2px solid var(--line);
  border-radius: 8px;
  color: var(--navy);
  cursor: pointer;
  display: inline-flex;
  font-size: 1.4rem;
  font-weight: 800;
  height: 34px;
  justify-content: center;
  line-height: 1;
  width: 34px;
}

.panel-slider__dots {
  align-items: center;
  display: flex;
  flex: 1;
  gap: .35rem;
  justify-content: center;
}

.panel-slider__dots button {
  background: color-mix(in srgb, var(--navy) 18%, transparent);
  border: 0;
  border-radius: 999px;
  cursor: pointer;
  height: 8px;
  padding: 0;
  width: 8px;
}

.panel-slider__dots .panel-slider__dot--active {
  background: var(--green);
  width: 24px;
}

.signals {
  display: grid;
  gap: .75rem;
  grid-template-columns: repeat(3, 1fr);
  margin-top: .75rem;
}

.signals > div {
  padding: .8rem;
}

.signals strong {
  display: block;
  font-size: 1.25rem;
  margin-top: .25rem;
}

.signals small {
  color: var(--gray);
  display: block;
  font-size: .72rem;
  margin-top: .2rem;
}

.report-strip {
  background: var(--navy-dark);
  border-radius: 8px;
  color: #dbeafe;
  font-size: .82rem;
  margin-top: .75rem;
  padding: .9rem;
}

.report-strip p,
.analysis-card p {
  margin: .45rem 0;
}

.risk {
  color: var(--burgundy);
}

.report-strip .risk {
  color: #ffd6d6;
}

.stats-band {
  background: var(--white);
  border-bottom: 2px solid var(--line);
  display: grid;
  gap: 1px;
  grid-template-columns: repeat(4, 1fr);
  margin: 0;
  max-width: none;
  padding-left: max(1rem, calc((100vw - 1180px) / 2));
  padding-right: max(1rem, calc((100vw - 1180px) / 2));
}

.stats-band > div {
  padding: 1.5rem 1rem;
}

.stats-band strong {
  color: var(--navy);
  display: block;
  font-size: 2rem;
}

.stats-band span {
  color: var(--gray);
  font-size: .92rem;
}

.section {
  margin: 0 auto;
  max-width: 1180px;
  padding: 4rem 1rem;
}

.section--white {
  background: var(--white);
  max-width: none;
  padding-left: max(1rem, calc((100vw - 1180px) / 2));
  padding-right: max(1rem, calc((100vw - 1180px) / 2));
}

.section--catalog {
  background: var(--white);
  border-bottom: 2px solid var(--line);
  border-top: 2px solid var(--line);
  max-width: none;
  padding-left: max(1rem, calc((100vw - 1180px) / 2));
  padding-right: max(1rem, calc((100vw - 1180px) / 2));
}

.section--split {
  align-items: center;
  display: grid;
  gap: 3rem;
  grid-template-columns: 1fr 380px;
}

.section h2 {
  color: var(--navy);
  font-size: clamp(2rem, 4vw, 3.5rem);
  line-height: 1.05;
  margin: .6rem 0 0;
  max-width: 720px;
}

.section p {
  color: var(--gray);
  line-height: 1.65;
}

.workflow,
.pricing,
.blog-grid,
.category-grid,
.faq-grid,
.proof-grid,
.compare-grid,
.testimonial-grid,
.salary-story {
  display: grid;
  gap: 1rem;
  margin-top: 2rem;
}

.workflow,
.pricing,
.blog-grid,
.testimonial-grid,
.salary-story {
  grid-template-columns: repeat(3, 1fr);
}

.category-grid,
.faq-grid,
.proof-grid,
.compare-grid {
  grid-template-columns: repeat(2, 1fr);
}

.workflow article,
.pricing article,
.blog-grid a,
.faq-grid article,
.proof-grid article,
.compare-grid article,
.testimonial-grid article,
.premium-table,
.salary-story > div {
  background: var(--raised);
  border: 2px solid var(--line);
  border-radius: 8px;
  padding: 1.25rem;
}

.proof-grid article:first-child {
  background: color-mix(in srgb, var(--burgundy) 8%, var(--raised));
}

.proof-grid article:last-child,
.compare-grid__featured {
  background: color-mix(in srgb, var(--green) 10%, var(--raised)) !important;
  border-color: color-mix(in srgb, var(--green) 34%, var(--line)) !important;
}

.proof-grid span {
  color: var(--burgundy);
  font-size: .8rem;
  font-weight: 900;
  text-transform: uppercase;
}

.proof-grid article:last-child span,
.compare-grid__featured h3 {
  color: var(--green);
}

.workflow span {
  color: var(--sky);
  font-size: 2.6rem;
  font-weight: 900;
}

.workflow h3,
.pricing h3,
.blog-grid h3,
.category-grid h3,
.faq-grid h3,
.compare-grid h3 {
  color: var(--navy);
  font-weight: 800;
  margin: .75rem 0 .4rem;
}

.analysis-card {
  padding: 1.25rem;
}

.analysis-card__score strong {
  color: var(--green);
  font-size: 2.4rem;
}

.pricing article {
  position: relative;
}

.pricing__featured {
  border: 2px solid var(--green) !important;
}

.pricing strong {
  color: var(--navy);
  display: block;
  font-size: 2.2rem;
  margin-top: .75rem;
}

.pricing article:last-child {
  background: color-mix(in srgb, var(--brown) 12%, var(--white));
  border-color: var(--brown);
}

.pricing article:last-child strong,
.pricing article:last-child h3 {
  color: var(--brown);
}

.premium-table {
  margin-top: 1rem;
  padding: 0;
}

.premium-table__row {
  display: grid;
  gap: 1rem;
  grid-template-columns: minmax(0, 1.2fr) repeat(2, minmax(0, 1fr));
  padding: .9rem 1rem;
}

.premium-table__row + .premium-table__row {
  border-top: 2px solid var(--line);
}

.premium-table__head {
  color: var(--navy);
  font-weight: 900;
}

.premium-table strong {
  color: var(--green);
}

.badge {
  position: absolute;
  right: 1rem;
  top: 1rem;
}

.blog-grid a span {
  color: var(--burgundy);
  font-size: .76rem;
  font-weight: 800;
  text-transform: uppercase;
}

.category-grid a {
  background: var(--milk);
  border: 2px solid var(--line);
  border-radius: 8px;
  padding: 1.25rem;
}

.category-grid h3 {
  color: var(--navy);
  margin-top: 0;
}

.salary-story > div {
  min-height: 140px;
}

.salary-story span {
  color: var(--gray);
  display: block;
  font-weight: 800;
  text-transform: uppercase;
}

.salary-story strong {
  color: var(--green);
  display: block;
  font-size: 2.4rem;
  margin-top: 2rem;
}

.section-note {
  max-width: 760px;
}

.testimonial-grid article p {
  color: var(--navy);
  font-size: 1.05rem;
}

.testimonial-grid article strong {
  color: var(--green);
  display: block;
  margin-top: 1rem;
}

@media (max-width: 900px) {
  .hero,
  .section--split,
  .workflow,
  .pricing,
  .blog-grid,
  .category-grid,
  .faq-grid,
  .proof-grid,
  .compare-grid,
  .testimonial-grid,
  .salary-story,
  .premium-table__row {
    grid-template-columns: 1fr;
  }

  .hero {
    padding-top: 3.5rem;
  }

  .stats-band {
    grid-template-columns: 1fr;
  }
}
</style>
