<script setup lang="ts">
import { RouterLink } from 'vue-router'
import { brand } from '@/config/brand'
import { useThemeStore } from '@/stores/theme'

const theme = useThemeStore()

const pros = [
  'Go и PostgreSQL совпадают с резюме',
  'Удалённый формат без релокационного риска',
  'Зарплатная вилка выше медианы по стеку',
]

const risks = [
  'Не указан процесс пересмотра результатов',
  'В требованиях смешаны серверная разработка и инфраструктурные задачи',
]

const method = [
  ['01', 'Сравнение с резюме', 'Смотрим на стек, уровень, формат, опыт и ключевые слова из вакансии.'],
  ['02', 'Риск-профиль', 'Отмечаем перегруженные роли, мутные ожидания, отсутствие зарплаты и слабые сигналы.'],
  ['03', 'Решение', 'Показываем, стоит ли откликаться, адаптировать резюме или пропустить вакансию.'],
]

const rows = [
  ['Уровень', 'средний / старший', 'совпадает'],
  ['Формат', 'удалённо', 'сильный плюс'],
  ['Зарплата', 'выше медианы', 'сильный сигнал'],
  ['Навыки', 'Kafka, Kubernetes', 'добавить в резюме'],
]
</script>

<template>
  <div class="ai-shell" :class="{ 'ai-shell--dark': theme.theme === 'dark' }">
    <section class="ai-hero">
      <div>
        <p class="eyebrow">{{ brand.name }} ИИ</p>
        <h1>ИИ-разбор вакансии до того, как вы тратите отклик</h1>
        <p>
          Получите оценку совпадения, красные флаги, недостающие навыки и короткое объяснение. Не общий совет, а разбор конкретной вакансии относительно вашего резюме.
        </p>
        <div class="actions">
          <RouterLink to="/vacancies" class="btn btn--primary">Выбрать вакансию</RouterLink>
          <RouterLink to="/cv-roast" class="btn btn--secondary">Проверить резюме</RouterLink>
        </div>
      </div>

      <article class="report">
        <div class="report__head">
          <div>
            <span>Пример отчёта</span>
            <h2>Go-разработчик серверной части</h2>
            <p>Финтех-команда продукта</p>
          </div>
          <div class="fit">
            <span>совпадение</span>
            <strong>82%</strong>
          </div>
        </div>
        <div class="meter"><span></span></div>
        <div class="report__grid">
          <section>
            <h3>Почему подходит</h3>
            <p v-for="item in pros" :key="item">{{ item }}</p>
          </section>
          <section class="risk-box">
            <h3>Что проверить</h3>
            <p v-for="item in risks" :key="item">{{ item }}</p>
          </section>
        </div>
      </article>
    </section>

    <section class="section">
      <p class="eyebrow">[ 01 ] Методология</p>
      <h2>Разбор по сигналам, а не по ощущениям</h2>
      <div class="method">
        <article v-for="item in method" :key="item[0]">
          <span>{{ item[0] }}</span>
          <h3>{{ item[1] }}</h3>
          <p>{{ item[2] }}</p>
        </article>
      </div>
    </section>

    <section class="section section--white">
      <div>
        <p class="eyebrow">[ 02 ] Вывод</p>
        <h2>Отчёт, который можно применить сразу</h2>
      </div>
      <div class="table-card">
        <table>
          <tbody>
            <tr v-for="row in rows" :key="row[0]">
              <td>{{ row[0] }}</td>
              <td>{{ row[1] }}</td>
              <td>{{ row[2] }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>

    <section class="section section--split">
      <div>
        <p class="eyebrow">[ 03 ] Связка</p>
        <h2>ИИ-функции работают вместе</h2>
        <p>
          Сначала загрузите резюме, затем откройте вакансию и запустите ИИ-разбор. После этого можно адаптировать резюме, сохранить фильтр или добавить отклик в трекер.
        </p>
      </div>
      <div class="links">
        <RouterLink to="/cv-roast">CV-прожарка</RouterLink>
        <RouterLink to="/analytics">Зарплатная аналитика</RouterLink>
        <RouterLink to="/vacancies">Вакансии с рейтингом</RouterLink>
      </div>
    </section>
  </div>
</template>

<style scoped>
.ai-shell {
  --milk: #fbf7ed;
  --white: #ffffff;
  --raised: #fffdf8;
  --navy: #123b73;
  --sky: #64c7e8;
  --green: #2f8f62;
  --burgundy: #7a1f2b;
  --gray: #6b7280;
  --line: #d8d0c1;
  --text: #1f2933;
  background: var(--milk);
  color: var(--text);
  margin: -1.5rem calc(50% - 50vw);
  width: 100vw;
}

.ai-shell--dark {
  --milk: #0b1014;
  --white: #121b24;
  --raised: #182634;
  --navy: #b9dcff;
  --sky: #72d4f2;
  --green: #7be0a4;
  --burgundy: #ff9dad;
  --gray: #c3cfda;
  --line: #2c3d4e;
  --text: #f3f8fb;
  background: var(--milk);
  color: var(--text);
}

.ai-shell--dark .ai-hero,
.ai-shell--dark .section--white {
  background:
    radial-gradient(circle at 88% 8%, rgba(123, 224, 164, .14), transparent 30rem),
    radial-gradient(circle at 0% 0%, rgba(114, 212, 242, .12), transparent 28rem),
    var(--white);
}

.ai-shell--dark .report,
.ai-shell--dark .report__grid section,
.ai-shell--dark .method article,
.ai-shell--dark .table-card,
.ai-shell--dark .links a {
  background: var(--raised);
  border-color: rgba(185, 220, 255, .18);
}

.ai-shell--dark .report {
  box-shadow: 0 28px 80px rgba(0, 0, 0, .55);
}

.ai-shell--dark .meter {
  background: #3b2630;
}

.ai-shell--dark .btn--primary {
  color: #062113;
}

.ai-shell--dark .btn--secondary {
  color: #062536;
}

.ai-hero {
  align-items: center;
  background: var(--white);
  border-bottom: 2px solid var(--line);
  color: var(--text);
  display: grid;
  gap: 3rem;
  grid-template-columns: minmax(0, 1fr) 460px;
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

.ai-hero .eyebrow {
  color: var(--green);
}

h1,
h2 {
  letter-spacing: 0;
}

h1 {
  font-size: clamp(2.6rem, 6vw, 5.4rem);
  line-height: .98;
  margin: 1rem 0 0;
}

.ai-hero p {
  color: var(--gray);
  font-size: 1.12rem;
  line-height: 1.65;
  margin-top: 1.4rem;
  max-width: 640px;
}

.actions {
  display: flex;
  flex-wrap: wrap;
  gap: .75rem;
  margin-top: 2rem;
}

.btn {
  border-radius: 8px;
  display: inline-flex;
  font-size: .92rem;
  font-weight: 800;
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

.report {
  background: var(--milk);
  border: 2px solid var(--line);
  border-radius: 8px;
  box-shadow: 0 24px 70px rgba(0, 0, 0, .25);
  color: var(--navy);
  padding: 1.25rem;
}

.report__head {
  align-items: flex-start;
  display: flex;
  justify-content: space-between;
  gap: 1rem;
}

.report__head span,
.fit span {
  color: var(--gray);
  font-size: .72rem;
  text-transform: uppercase;
}

.report h2 {
  color: var(--navy);
  font-size: 1.3rem;
  margin: .25rem 0;
}

.report p {
  color: var(--gray);
  font-size: .9rem;
  margin: 0;
}

.fit {
  text-align: right;
}

.fit strong {
  color: var(--green);
  display: block;
  font-size: 2.6rem;
}

.meter {
  background: #ead8d2;
  border-radius: 8px;
  height: 10px;
  margin: 1.2rem 0;
}

.meter span {
  background: var(--green);
  border-radius: 8px;
  display: block;
  height: 10px;
  width: 82%;
}

.report__grid {
  display: grid;
  gap: .85rem;
}

.report__grid section,
.method article,
.table-card,
.links a {
  background: var(--raised);
  border: 2px solid var(--line);
  border-radius: 8px;
  padding: 1rem;
}

.report__grid h3 {
  color: var(--green);
  font-size: .95rem;
  margin: 0 0 .65rem;
}

.report__grid p {
  color: inherit;
  margin: .4rem 0;
}

.risk-box h3,
.risk-box p {
  color: var(--burgundy);
}

.section {
  margin: 0 auto;
  max-width: 1180px;
  padding: 4rem 1rem;
}

.section--white {
  background: var(--white);
  display: grid;
  gap: 2rem;
  grid-template-columns: minmax(0, 1fr) 520px;
  max-width: none;
  padding-left: max(1rem, calc((100vw - 1180px) / 2));
  padding-right: max(1rem, calc((100vw - 1180px) / 2));
}

.section--split {
  align-items: start;
  display: grid;
  gap: 3rem;
  grid-template-columns: minmax(0, 1fr) 380px;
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

.method {
  display: grid;
  gap: 1rem;
  grid-template-columns: repeat(3, 1fr);
  margin-top: 2rem;
}

.method span {
  color: var(--sky);
  font-size: 2.6rem;
  font-weight: 900;
}

.method h3 {
  color: var(--navy);
  font-weight: 800;
  margin: .75rem 0 .4rem;
}

.table-card {
  padding: 0;
}

table {
  border-collapse: collapse;
  width: 100%;
}

td {
  border-bottom: 2px solid var(--line);
  padding: .9rem 1rem;
}

tr:last-child td {
  border-bottom: 0;
}

td:first-child {
  color: var(--navy);
  font-weight: 800;
}

td:last-child {
  color: var(--green);
  font-weight: 800;
}

.links {
  display: grid;
  gap: .75rem;
}

.links a {
  color: var(--navy);
  font-weight: 800;
}

@media (max-width: 900px) {
  .ai-hero,
  .section--white,
  .section--split,
  .method {
    grid-template-columns: 1fr;
  }
}
</style>
