Мне нужно реализовать:
1. автоотклики (до 200/день) и автозаполнение анкет — реализован безопасный контур: Premium-настройки, подбор вакансий, дневная квота, создание автооткликов в трекере, анкета и отдельная страница `/auto-apply`. Внешняя отправка на площадки требует аккаунтов/разрешений и остаётся отдельным этапом.
2. Добавить синхронизацию с Google Calendar — реализован приватный iCalendar feed для подписки в Google Calendar из трекера; прямой Google Calendar API требует OAuth consent/tokens.

Да, посмотрел конкурентов. Ниже именно что у нас отсутствует или слабее, если сравнивать с JobTurbo, Hack Offer и NATS.
Главные пробелы:
1. Реальная внешняя отправка откликов на HH/площадки. У нас есть безопасный внутренний контур автооткликов: подбор вакансий, квота, анкета, создание откликов в трекере. У JobTurbo/NATS обещана именно отправка на площадки от имени пользователя: HH, анкеты, тесты, автопереписки. JobTurbo прямо продает “100 откликов за 10 минут” и работу через реальный браузер на HH.ru ().
2. Автоответы работодателям в чатах. У нас нет робота, который ведет диалог с HR. Это сильная фича и у JobTurbo, и у NATS: AI отвечает работодателю в чате, ведет переписку до живого созвона () (nats.wtf).
3. Автопрохождение тестов, опросов и вопросов работодателя. У нас есть автозаполнение анкеты в профиле автоотклика, но нет реального прохождения внешних тестов/опросов HH/ATS. NATS отдельно продает автоответы на тесты, опросы и анкеты (nats.wtf).
4. Полноценная CRM/воронка поиска работы. У нас есть трекер. Но у NATS шире: статусы, календарь, история переписок, записи собеседований, salary trade, офферные переговоры в одной системе (nats.wtf).
5. Записи собеседований и разбор интервью У нас такого нет. NATS продает “записи собеседований” как часть тарифов и подготовки (nats.wtf).
6. Тренировка тестов работодателей / HH-тестов. У нас есть база/идея тренажера в README как невыполненная, но в продукте нет. JobTurbo прямо показывает “Тесты HH.ru” как продуктовую фичу.
Что у нас уже близко или есть:
1. Агрегатор вакансий с фильтрами, рейтингом, зарплатой, компаниями, источниками.
2. SEO-сетка и категорийные страницы, как у Hack Offer.
3. Рейтинг вакансий в карточках.
4. AI-разбор вакансии: fit_score, красные флаги, недостающие навыки.
5. CV-roast, но пока без автоматического рерайта.
6. Автоотклики до 200/день как внутренний безопасный контур.
7. Трекер откликов.
8. iCalendar feed для Google Calendar, но не прямой Google OAuth/API.
9. Зарплатная аналитика с графиками и экспортом — это наше сильное отличие.
Что я бы поставил в ближайший roadmap: 
1. Расширить трекер до CRM: интервью, офферы, salary trade, история коммуникации.  
2. Реальная внешняя отправка откликов через браузерную автоматизацию, но отдельным безопасным этапом.

email: vacanciesaggregator@gmail.com
пароль: dev123456



Сайты для парсинга вакансий:
hh.ru(https://hh.ru/vacancies/go-razrabotchik, https://hh.ru/vacancies/golang-razrabotchik) (.ru, .kz, .ua)
ХАБР Карьера(https://career.habr.com/vacancies/go_razrabotchik)
rabota.ru
Avito работа
зарплата.ру
LinkedIn(https://www.linkedin.com)
Getmatch(https://getmatch.ru)
Geekjob(https://geekjob.ru)
SuperJob
Rabota.ru
Golang Projects(https://www.golangprojects.com)
CloudDevs(https://clouddevs.com)
Golang Cafe(https://golang.cafe)
Gun.io(https://gun.io)
Krop(https://www.krop.com)
Braintrust: Golang Job Board(https://www.usebraintrust.com/job-boards/golang)
Geeklink(https://geeklink.io/job-category/golang-razrabotchik/)
Toptal 
Turing
Lemon.io
AiDOOS
Upwork / Fiverr Pro / Freelancer.com
X-Team
Wellfound(https://wellfound.com/role/golang-developer)
We Work Remotely(https://weworkremotely.com)
Remote OK(https://remoteok.com)
Jobspresso(https://jobspresso.co)
Remote.com(https://remote.co/remote-jobs/developer/)
Arc.dev(https://arc.dev/remote-jobs)
X-Team
GorodRabot.kz
Enbek.kz
work.ua
OLX.ua
Rabota.by
Belmeta.com
Praca.by
Jobs.dev.by

Telegram для парсинга вакансий:
Папка с каналами(https://t.me/addlist/MUtJEeJSxeY2YTFi)
Golang Jobs (https://t.me/GolangJobsit)
JVM Jobs
Devops Jobs - вакансии и 
Работа для программистов
QA - вакансии
топ IT вакансии {Разработ}
Geekjob
Getmatch
iOS Developers
Android Developers
Python

Референсы для других функций:
Shablonium
My Resume
Reactive Resume
Enhancv
Jobscan
Resume Worded
Rezi
CVGenius


Задачи:
Выполненые(Полностью или частично):
- Парсер вакансий с сайтов. 
- Парсер вакансий с тг-каналов. 
- Агрегация данных в фоне, обход блокировок, задержки.
- Парсер анкеты вакансии (страница конкретной вакансии с деталями, требованиями к данной вакансии).
- Сопоставление навыков из резюме с требованиями вакансии.
- Пуш-уведомления на почту об каких-либо изменениях в трекере и не только.
- Проверка и фильтрация агрегированных данных на теневую вакансию, с последующим удалением из списка агрегированных вакансий.
- Фильтрация и сортировка вакансий для улучшенного поиска по выгодности, по рангу, по времени публикации или дефолтное расположение. Учитывает пагинацию.
- Создание списка источников.

Невыполненые:
- Рекомендация похожих вакансий при отклике.
- Парсер комментариев к вакансии, если таковые существуют
- Парсер вакансий с доп. источников
- Ротации прокси.
- Шаблонизатор и генератор с AI-адаптацией под вакансию и ее ключевые слова для резюме и сопроводительных писем.
- Рассылка резюме на другие платформы с которых были собраны эти вакансии. Учесть массовую отправку на платформы (Selenium/Puppeteer).
- Отправка сопроводительных писем, вместе с резюме.
- Дашборд с трекером статуса и хранением состояния отклика (отправлено/просмотрено/отклонено/оффер/собеседование) и рангом вакансий опирающимся на статус компании и финансовую выгоду для искателя.
- ATS-оптимизация резюме, для улучшения опыта от парсеров платформ.
- Чат-бот для автоответов работодателям и просмотра их ответов. Уведомления о просмотрах резюме с других платформ.
- AI-агент для follow-up писем и автоответов работодателям. 
- Масштабная автоподача (300k+ career pages, как Job Copilot).
- Аналитика рынка труда с графиками средних ЗП по стеку или региону, тренды.
- Экспорт отчетов аналитики в PDF/CSV.
- Тренажер собеседований, а именно база вопросов и код-задачи с собеседований из разных компаний. Парсятся с разных источников. Топ вопросов и задач с собеседований, таймер и фидбек от ИИ.
- Интеграция с календарем для уведомлений и напоминаний.
- Voice Search для вакансий в ТГ-боте и подготовки к собеседованиям.
- Шаблонизатор и генератор социального профиля соискателя, чтобы рекрутеры могли находить пользователей.
- VR/AR тренажер собеседований для soft skills.
- Глобализация, а именно выход на рынки EU/US платформ.

Стек:
Фронт: Vie.js 3, Tailwind CSS, Pinia (State), Vite, VueUse, Vue Router, Chart.js, Axios

Бэк: Golang (Gin), PostgreSQL (GORM, SQLC), Redis (go-redis), Парсинг (Colly, Chromedp, go-proxy), go-telegram/bot или telego

Деплой: Docker, Nginx, Terraform, Ansible, Kubernates.

AI: Бесплатные Gemini Flash / Groq (Llama3/Mixtral) через прокси/VPN. Для обхода блокировок Gemini/Groq из РФ (dev/prod): 
Gemini/Groq client: go get github.com/google/generative-ai-go (Gemini); custom HTTPX для Groq API с proxy.
go-openai (универсальный): go get github.com/sashabaranov/go-openai — адаптировать под Groq endpoints.
GoLearn/Gorgonia (локальный матчинг): go get github.com/sjwhitworth/golearn — KNN для вакансий.

VPN/Proxy для dev: Mullvad/Windscribe (EU-сервера), или Comss.one/DNS-over-HTTPS (gemini.groq.com → EU IP).
Cloud Proxy в коде: Render/Fly.io (EU deploy API-эндпоинта) или Cloudflare Workers для редиректа запросов. Пример Go: httpx.Client с ProxyURL (residential proxies от BrightData free tier).
Альтернативы: ProTalk/VK LLM (бесплатные Groq-миксы без блоков), YandexGPT (локально).
Prod-решение: Kubernetes с EU-нодой для AI-сервисов (~$20/мес).
