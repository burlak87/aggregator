# Progress Log

Лог прогресса агентов по задачам из tasks.json.

## Формат записи

```
### YYYY-MM-DD — TASK-XXX: <название задачи>
**Статус:** done | blocked | in-progress
**Что сделано:** <краткое описание>
**Коммиты:** <хэши или описания коммитов>
**Что осталось / блокеры:** <если есть>
```

---

## Записи

<!-- Агенты добавляют записи ниже этой линии -->

### 2026-06-12 — TASK-001: Инициализация Go-модуля и базовой структуры проекта
**Статус:** done
**Что сделано:**
- Исправлена директива версии в go.mod: `go 1.26.2` → `go 1.26` (тулчейн go1.26.4).
- Добавлены прямые зависимости: gin v1.12.0, gorm v1.31.1, go-redis/v9 v9.20.1, chromedp v0.15.1, godotenv v1.5.1 (colly уже был). Создан `deps.go` с blank-импортами, чтобы `go mod tidy` не удалял ещё не используемые пакеты.
- Создана директория `configs/`; структура cmd/, internal/, pkg/, configs/ соответствует стандарту.
- Восстановлена компиляция (тест-шаг `go build ./...` без этого не проходил, пересекается с TASK-039):
  - `cmd/main.go` — валидная `main()` (минимальная заглушка: godotenv.Load + log);
  - `internal/repository/vacancy.go` — удалены дублирующие объявления Job/JobRepo/NewJobRepo и методов Delete/BatchInsert/ListBySource/ReadAll; оставлена расширенная версия из `vacancySort.go` (как предписано в TASK-039);
  - `internal/repository/vacancySort.go` — исправлен синтаксис `j.ID == (gocql.UUID{})`;
  - `internal/service/vacancy_cleaner.go` — строковый `v.ID` парсится в `gocql.UUID` перед `repo.Delete`.

**Тесты:** `go build ./...` — без ошибок; `go mod tidy` — go.sum актуален; все директории (cmd/, internal/models, internal/service, internal/repository, internal/parser, pkg/, configs/) на месте.
**Коммиты:** «fix: восстановить компиляцию проекта», «chore: исправить директиву go и добавить базовые зависимости (TASK-001)», «docs: TASK-001 done».
**Что осталось / блокеры:**
- TASK-039 этими правками выполнен на ~90% (осталось `go vet ./...` и, по критериям, main() с config load + db connect + server start — пересекается с TASK-045).
- `cmd/main.go` — пока заглушка; полноценный bootstrap — TASK-045.
- Миграция с Cassandra на PostgreSQL (TASK-041) не начата: репозиторий по-прежнему на gocql.

### 2026-06-12 — TASK-039: [BUGFIX] Исправить критические ошибки компиляции
**Статус:** done
**Что сделано:**
- Дубли Job/JobRepo и синтаксические ошибки в vacancySort.go устранены ещё в рамках TASK-001 (см. запись выше).
- `cmd/main.go` — полноценный bootstrap: godotenv → config.Load() → db.NewClientPostgres (pgx-пул) → gin-сервер с GET /health на cfg.HTTPPort → graceful shutdown по SIGINT/SIGTERM.

**Тесты:** `go build ./...` — без ошибок; `go vet ./...` — чисто. Smoke-тест: сервер стартует на :18099, `curl /health` → `{"status":"ok"}` (200).
**Коммиты:** «feat: полноценная точка входа — config, postgres pool, HTTP-сервер с /health (TASK-039)».
**Что осталось / блокеры:**
- pgxpool создаётся лениво (без живой БД старт проходит) — реальная проверка соединения появится с TASK-002 (docker compose) и TASK-041.
- internal/cmd/{aggregator,server,bot}.go по-прежнему пустые — это scope TASK-045.

### 2026-06-12 — TASK-002: Docker Compose для локальной разработки
**Статус:** done
**Что сделано:**
- `docker-compose.yml`: сервисы postgres (16-alpine), redis (7-alpine), app; healthcheck'и; app ждёт healthy-состояния БД; volume pgdata.
- `Dockerfile`: multi-stage сборка (golang:1.26-alpine → alpine:3.22, non-root).
- `.env.example` задокументирован; `.env` создан; `.env` добавлен в `.gitignore`.
- Хост-порты вынесены в переменные: POSTGRES_PORT, REDIS_PORT, APP_PORT (дефолты 5432/6379/8080).

**Тесты:** `docker compose up -d --build` — все три контейнера подняты (postgres/redis healthy); `psql \l` внутри контейнера показывает базу `aggregator`; `redis-cli ping` → PONG; `curl localhost:8081/health` → `{"status":"ok"}`.
**Коммиты:** «feat: docker compose для локальной разработки — postgres, redis, app (TASK-002)».
**Что осталось / блокеры:**
- На этой машине порты 5432 (локальный PostgreSQL), 5433 и 8080 (проект krampus) заняты, поэтому в `.env` выставлено POSTGRES_PORT=5434 и APP_PORT=8081. Дефолты в compose — стандартные (5432/8080).

### 2026-06-12 — TASK-004: Базовый HTTP-сервер Gin с health-check и middleware
**Статус:** done
**Что сделано:**
- `cmd/main.go`: явные gin.Logger() и gin.Recovery() вместо gin.Default(), добавлен CORS middleware (gin-contrib/cors).
- CORS-origin'ы читаются из ENV `CORS_ORIGINS` (default `http://localhost:5173`), разрешён заголовок Authorization и credentials.
- Порт сервера — из ENV `HTTP_PORT` (default :8080), GET /health → `{"status":"ok"}` (реализовано в TASK-039).

**Тесты:** сервер запущен на :18099; `curl /health` → 200 `{"status":"ok"}`; ответ с `Origin: http://localhost:5173` содержит `Access-Control-Allow-Origin`; в логах строки GIN с методом/путём/статусом. Docker-образ app пересобран.
**Коммиты:** «feat: CORS middleware и явные Logger/Recovery для HTTP-сервера (TASK-004)».
**Что осталось / блокеры:** нет. Маршруты API будут регистрироваться через internal/router в TASK-044.

### 2026-06-13 — TASK-003: Миграции БД (golang-migrate), схема users/sources/vacancies
**Статус:** done
**Что сделано:**
- Установлен migrate CLI (v4.19.1, тег postgres); добавлены make-цели migrate-install/up/down/version (старые cassandra-цели из makefile удалены — в русле TASK-041).
- `migrations/000001_init_schema.{up,down}.sql`: таблицы users, sources, vacancies со всеми полями из PRD (раздел 8) + password_hash в users (нужен для TASK-013, nullable для OAuth).
- Enum'ы реализованы CHECK-констрейнтами; uuid через gen_random_uuid(); FK vacancies.source_id → sources ON DELETE CASCADE.
- Индексы: vacancies(url) UNIQUE, vacancies(source_id), vacancies(market), vacancies(published_at DESC).

**Тесты:** migrate up — таблицы созданы (\dt: users, sources, vacancies); \d vacancies — все колонки PRD и индексы на месте; migrate down -all — таблицы удалены; повторный up — схема восстановлена и оставлена применённой.
**Коммиты:** «feat: миграции golang-migrate — схема users, sources, vacancies (TASK-003)».
**Что осталось / блокеры:** seed-данные sources — scope TASK-005.

### 2026-06-13 — TASK-041: Миграция хранилища с Cassandra на PostgreSQL
**Статус:** done
**Что сделано:**
- `internal/repository/vacancy.go` переписан на pgx/v5 (интерфейс db.ClientPostgres): Create, BatchInsert, GetByID, Update, UpdateRank, Delete, DeleteBySource, ListBySource, ReadAll, ValidateKey. ID — строковый uuid; источник резолвится по имени с автосозданием (ensureSource); вставка с ON CONFLICT (url) DO NOTHING.
- Миграция 000002 добавила в vacancies служебные поля match_score, rank, shadow_reason, metadata (перенос из Cassandra-схемы).
- Удалены: pkg/db/cassandra.go, pkg/db/clickhouse.go (пустой; ClickHouse решено не использовать — аналитика TASK-028 кэшируется в Redis), internal/repository/vacancySort.go, cassandra.cql; gocql убран из go.mod.
- postgres.sql — справочный указатель на migrations/.
- vacancy_cleaner.go упрощён (строковые ID без gocql).

**Тесты:** интеграционный тест Create/ListBySource против compose-postgres — PASS (включая пропуск дубликата url); `go build ./...`, `go vet ./...` — чисто; migrate up 000002 применён.
**Коммиты:** «feat!: миграция хранилища вакансий с Cassandra на PostgreSQL (TASK-041)».
**Что осталось / блокеры:** CassandraHosts/Keyspace в pkg/config — уберёт TASK-042.

### 2026-06-13 — TASK-005: Модель Source и CRUD-репозиторий источников
**Статус:** done
**Что сделано:**
- `models.Source` (id, name, url, type website|telegram, market cis|global, is_active, last_parsed_at) — добавлена рядом с SourceConfig (конфиг парсера).
- `internal/repository/source.go`: SourceRepo с GetAll, GetActive, GetByID, Create, UpdateLastParsedAt.
- Миграция 000003: seed hh.ru, career.habr.com, getmatch.ru, geekjob.ru (website/cis/active, идемпотентно через ON CONFLICT).

**Тесты:** migrate up — seed применён; SELECT по is_active=true возвращает 4 источника; интеграционный тест TestSourceRepoGetActive — PASS (GetActive не возвращает неактивные, GetByID и UpdateLastParsedAt работают).
**Коммиты:** «feat: модель Source, CRUD-репозиторий и seed СНГ-источников (TASK-005)».
**Что осталось / блокеры:** нет.

### 2026-06-13 — TASK-040: [BUGFIX] Логика ExtractWithGoquery
**Статус:** done
**Что сделано:**
- ExtractWithGoquery теперь собирает один VacancyMap со всеми полями и возвращает срез длиной 1 (для детальных страниц). Раньше: N записей, разделяющих одну мутируемую map.
- Новая ExtractListWithGoquery(html, listSelector, fields) — итерация по контейнеру карточек, поля извлекаются внутри каждой карточки; карточки без required-полей пропускаются.
- В SourceConfig добавлен ListSelector; WebScraping и TelegramScraping выбирают списочный режим при его наличии.

**Тесты:** `go test ./internal/helpers/` — 4 теста PASS, включая «HTML с двумя карточками → 2 VacancyMap»; build+vet чисто.
**Коммиты:** «fix: ExtractWithGoquery собирает один VacancyMap; списки — через ExtractListWithGoquery (TASK-040)».
**Что осталось / блокеры:** тест-шаг «запусти реальный парсер hh.ru» отложен — конфиги селекторов hh.ru и запуск парсера end-to-end появятся в TASK-006/TASK-046.

### 2026-06-13 — TASK-006: Парсер вакансий hh.ru (список по стеку)
**Статус:** done
**Что сделано:**
- `internal/parser/hh.go`: HHParser — пагинация (?page=N до пустой страницы, cap MaxPages=40), случайная задержка 1–3 с, ротация 10 User-Agent, Accept-Language ru.
- Селекторы по data-qa (vacancy-serp__vacancy, serp-item__title, vacancy-employer, vacancy-address); зарплата извлекается регуляркой из текста карточки («150 000 – 200 000 ₽», «от/до X», валюты ₽/$/€/₸/Br/сом), т.к. CSS-классы hh хэшированы. Рекламные карточки adsrv.hh.ru пропускаются.
- repository.Job расширен: location, salary_max, currency (+ insert/select/scan).
- `cmd/parser/main.go`: флаги --source/--stack/--pages, сохранение BatchInsert (ON CONFLICT url DO NOTHING), обновление sources.last_parsed_at; SourceRepo.GetByName.

**Тесты:** unit (зарплата/страница/ротация UA) — PASS; live-запуск `go run ./cmd/parser --source=hh --stack=golang --pages=2` — 40 вакансий со страниц 0–1 сохранены (67 всего с учётом ротации выдачи); повторный запуск дубликатов не создаёт (url UNIQUE); в выборке корректные title/company/salary/url; last_parsed_at заполнен.
**Коммиты:** «feat: парсер вакансий hh.ru с пагинацией, ротацией UA и сохранением в БД (TASK-006)».
**Что осталось / блокеры:** published_at с карточки выдачи hh не извлекается (нет даты в текущей вёрстке списка) — будет заполняться детальным парсером (TASK-007). Общая ротация UA/прокси для FetchWithColly — TASK-046.

### 2026-06-13 — TASK-007: Детальный парсер вакансии (description, requirements, skills)
**Статус:** done
**Что сделано:**
- `internal/parser/detail.go`: ParseVacancyDetails диспетчеризует по домену — hh.ru (`[data-qa="vacancy-description"]`, `[data-qa="skills-element"]`) и career.habr.com (`.vacancy-description__text`, навыки из embedded JSON `"skills":[{"title":...}]`).
- requirements выделяются best-effort из описания по заголовку «Требования/Ожидаем/Requirements…» (до 1500 символов).
- Недоступная страница → ошибка без panic, поля в БД не трогаются.
- JobRepo.UpdateDetails (description, requirements, skills text[]) и ListWithoutDetails.
- cmd/parser: `--url=<vacancy>` (одна страница) и `--details` (дозаполнение пачкой с задержками 1–3 с).

**Тесты:** unit — hh/habr/unsupported/unavailable PASS; live: реальная вакансия hh — skills={Golang}, description 4648 символов, requirements выделены; несуществующий URL — без паники; batch — 50/50 вакансий дозаполнены.
**Коммиты:** «feat: детальный парсер вакансии — description, requirements, skills (TASK-007)».
**Что осталось / блокеры:** live-проверка habr будет возможна после TASK-029 (парсер списка habr); разбор habr-детали покрыт unit-тестом по реальной структуре страницы.

### 2026-06-13 — TASK-013: Регистрация и вход через Email+Password (JWT)
**Статус:** done
**Что сделано:**
- `internal/handler/auth.go`: POST /api/auth/register|login|refresh; валидация через binding-теги; register -> 201 с парой токенов, повтор email -> 409, login неверный -> 401.
- `internal/service/auth_service.go`: bcrypt cost 12; JWT HS256, access TTL 15м, refresh TTL 30д; дискриминация типа токена (typ=access|refresh); VerifyAccess для middleware.
- `RequireAuth` middleware (Bearer) и `RateLimitPerIP` (скользящее окно, 5/мин на IP для /login).
- `UserRepo` (Create с обработкой 23505 -> ErrEmailTaken, GetByEmail, GetByID), модель `User`, `JWT_SECRET` из ENV (+ предупреждение для dev-дефолта).
- Подключено в `cmd/main.go`.

**Тесты:** live (сервер :18099 + compose-postgres) — все 6 шагов задачи: register 201, дубль 409, login 200, неверный 401, password_hash = `$2a$12$...` (bcrypt), 6-я попытка login -> 429; refresh: валидный -> 200, мусор/access-как-refresh -> 401. Unit: `go test ./internal/service ./internal/handler` — round-trip токенов, чужой секрет, истёкший токен, rate-limit (в т.ч. изоляция по IP) — PASS.
**Коммиты:** «feat: регистрация и вход через Email+Password с JWT (TASK-013)».
**Что осталось / блокеры:** rate-limit пока in-memory (per-process); для горизонтального масштабирования нужен Redis-бэкенд (отметить при TASK-012/инфраструктуре). OAuth (Google/GitHub/Telegram) — TASK-014/015.

### 2026-06-13 — TASK-009: Shadow checker (фильтрация теневых вакансий)
**Статус:** done
**Что сделано:**
- `internal/service/shadow_checker.go` переписан: эвристики — короткий заголовок (<4), короткое описание (<40), нет компании (+25), нет зарплаты (+10), нет зарплаты при требовании 5+ лет (+30, regex), подозрительные формулировки (+40); порог 50. Методы Check(models.Vacancy) и CheckJob(repository.Job) через общий evaluateShadow.
- `ShadowWorker` (shadow_worker.go) сканирует ReadAll, помечает is_shadow=true и shadow_reason (НЕ удаляет), пропускает записи без изменения состояния. Точка входа `cmd/worker/shadow_checker`.
- `JobRepo.MarkShadow` и `ListVisible` (выдача без теневых — для API по умолчанию в TASK-010).
- `models.Vacancy.Company` добавлено (нужно для эвристики «нет компании»).

**Тесты:** unit (фейк→shadow, реальная→не shadow, подозрительная→shadow) — PASS; live: фейк-вакансия (нет компании/зарплаты, «опыт от 5 лет») вставлена → воркер пометил is_shadow=t с причиной, 68 реальных вакансий не задеты → фейк исключён из ListVisible (count=0). Тестовые данные удалены.
**Коммиты:** «feat: shadow checker — пометка теневых вакансий фоновым воркером (TASK-009)».
**Что осталось / блокеры:** шаг «GET /api/vacancies» проверен на уровне репозитория (ListVisible); HTTP-эндпоинт — TASK-010 (зависит от TASK-009). False-positive по слову «telegram» и русские паттерны — отдельный bugfix TASK-043.

### 2026-06-13 — TASK-010: REST API GET /api/vacancies (фильтры, сортировка, пагинация)
**Статус:** done
**Что сделано:**
- `JobRepo.List(ListParams)`: динамический SQL по stack[] (overlap по skills[] без учёта регистра ИЛИ ILIKE по title), market, work_format, level, salary_min, salary_max; всегда исключает is_shadow; ORDER BY published_at|salary|rank; LIMIT/OFFSET; отдельный COUNT(total).
- `GET /api/vacancies` → `{data,total,page,per_page}`; дефолты market=cis, sort_by=published_at, page=1, per_page=20 (cap 100); поддержка `stack[]` и `stack`.
- `Job` расширен skills/requirements/market/work_format/level; **insertJobSQL теперь сохраняет skills и requirements** (раньше терялись — выявлено тестом).

**Тесты:** live (сервер + compose): структура ответа, stack[]=golang&market=cis (58), sort_by=salary&page=2&per_page=10, level=senior&work_format=remote (1 контролируемая запись), отсутствие is_shadow в выдаче — все 5 шагов; интеграционный тест List (исключение теней/стек/сорт/пагинация) — PASS.
**Коммиты:** «feat: REST API GET /api/vacancies — фильтры, сортировка, пагинация (TASK-010)».
**Что осталось / блокеры:** нет.

### 2026-06-13 — TASK-011: REST API GET /api/vacancies/:id (детальная)
**Статус:** done
**Что сделано:**
- `GET /api/vacancies/:id` (реализован вместе с TASK-010): `JobRepo.GetByVacancyID(id, includeShadow=false)` — полная запись (title, company, location, salary, description, requirements, skills[], url, source, published).
- Несуществующий или теневой id → 404 `{"error":"vacancy not found"}`; битый uuid отсекается регуляркой (404, не 500).
- Unit-тесты на atoiDefault и валидацию uuid.

**Тесты:** live: существующий uuid → 200 с полными полями (skills — массив, description 2464 символов); нулевой uuid → 404; is_shadow=true → 404 (после отката снова 200); битый uuid → 404. `go test ./internal/handler` — PASS.
**Коммиты:** включены в коммит TASK-010 + «feat: unit-тесты detail-эндпоинта».
**Что осталось / блокеры:** нет.

### 2026-06-13 — TASK-030: Инициализация фронтенда Vue.js 3
**Статус:** done
**Что сделано:**
- `web/`: Vite 7 + Vue 3.5 + TypeScript; подключены Pinia, Vue Router, VueUse, Axios.
- Tailwind v4 через `@tailwindcss/vite`; тёмная тема class-стратегией — `@custom-variant dark` в style.css + Pinia-store `theme` (localStorage + системная prefers-color-scheme), переключатель в шапке.
- Роуты `/`, `/vacancies/:id`, `/tracker`, `/profile` (lazy-загрузка views).
- `vite.config.ts`: proxy `/api` → `http://localhost:8080`; api-клиент (`src/api/client.ts`) к GET /api/vacancies и /api/vacancies/:id; список и детальная страница рендерят данные бэкенда.

**Тесты:** `npm install` ок (esbuild postinstall одобрен); `npm run dev` — Vite на :5173, `/` и `/vacancies/test` отдают 200 (SPA fallback), без ошибок трансформации в логе; `npm run build` (vue-tsc + vite build) — type-check без ошибок, 97 модулей собраны. node_modules/dist/*.tsbuildinfo в .gitignore.
**Коммиты:** «feat: инициализация фронтенда Vue 3 (Vite, Pinia, Router, Tailwind) (TASK-030)».
**Что осталось / блокеры:** переключение тёмной темы проверено по логике (store + @custom-variant) — визуально подтверждается в браузере; полноценный список с фильтрами/сортировкой — TASK-031.

### 2026-06-13 — TASK-031: Фронтенд — список вакансий с карточками и фильтрами
**Статус:** done
**Что сделано:**
- `VacancyCard.vue`: title (ссылка на детальную), company, location, зарплатная вилка с валютой, до 3 skills (чипы), бейдж формата работы, источник, дата (ru-RU). Сетка адаптивная: 1 колонка на мобильном, 2 на ≥sm.
- `VacanciesView.vue`: панель фильтров — рынок СНГ/Глобальный (toggle), стек (мультиселект-чипы из популярных), формат работы, уровень; сортировка по дате/зарплате/рангу; пагинация Назад/Вперёд по total/per_page (PER_PAGE=12); смена любого фильтра сбрасывает на стр.1. Layout `md:grid-cols-[220px_1fr]` (фильтры сбоку на десктопе, сверху на мобильном).
- `vite.config.ts`: цель прокси через `VITE_API_TARGET` (дефолт :8080).

**Тесты:** end-to-end через Vite-прокси на живом бэкенде (compose app): фильтр stack[]=golang&market=cis → 58, карточки со skills; sort_by=salary → убывание; detail через прокси → 200; SPA-маршруты /, /vacancies/:id, /tracker, /profile → 200; `npm run build` (type-check) — без ошибок.
**Коммиты:** «feat: список вакансий с карточками, фильтрами и пагинацией (TASK-031)».
**Что осталось / блокеры:** на этой машине :8080 занят другим проектом (krampus), aggregator-app слушает :8081 — в `web/.env.local` задан `VITE_API_TARGET=http://localhost:8081` (gitignored). Infinite scroll не делал (выбрал Prev/Next — допускается критериями).

### 2026-06-13 — TASK-016: Миграции и репозитории Application и Resume
**Статус:** done
**Что сделано:**
- Миграция 000004: `applications` (FK user_id и vacancy_id → ON DELETE CASCADE, status CHECK sent|viewed|interview|offer|rejected, UNIQUE(user_id,vacancy_id), индекс по user_id) и `resumes` (parsed_skills text[], parsed_experience/education jsonb, частичный UNIQUE-индекс «одно primary на пользователя»).
- `ApplicationRepo`: Create, GetByUser, UpdateStatus (только владелец), Delete (только владелец), CountActiveByUser (active = status ≠ rejected).
- `ResumeRepo`: Create (в транзакции сбрасывает прежнее primary), GetPrimaryByUser, UpdateParsedData.
- `models.ResumeRecord` (строка БД) выделена отдельно от существующей `models.Resume` (доменная модель матчинга в provider/matcher).

**Тесты:** migrate up — \d applications/\d resumes показывают все поля, FK CASCADE и CHECK; интеграционные: CountActiveByUser=3 (после rejected →2), ON DELETE CASCADE удаляет отклики при удалении пользователя, второе primary-резюме сбрасывает первое + UpdateParsedData. Полный `go test ./...` зелёный.
**Коммиты:** «feat: миграции и репозитории Application и Resume (TASK-016)».
**Что осталось / блокеры:** HTTP CRUD трекера и application_history — TASK-017; загрузка/парсинг файла резюме — TASK-018.

### 2026-06-13 — TASK-017: REST CRUD трекера откликов с лимитами Free-плана
**Статус:** done
**Что сделано:**
- POST/GET/PATCH/DELETE `/api/applications` под `RequireAuth`; ответы 201/200/200/204.
- Лимит Free: при ≥5 активных откликах 6-й POST → 429 `{"error":"limit reached"}` (через CountActiveByUser).
- Миграция 000005 `application_history`; история пишется в транзакции при создании (`'' → sent`) и смене статуса (`old → new`), без дублей при установке того же статуса.
- Валидация: битый vacancy_id/id → 422/404 (не 500), дубль вакансии в трекере → 409 (UNIQUE), статус вне enum → 422; операции скоупятся по user_id (чужой отклик → 404).
- Подключено в main; `ApplicationRepo.GetHistory`.

**Тесты:** live (compose app :8081): 5 откликов → 201, 6-й → 429; PATCH interview → 200; application_history = [('',sent),(sent,interview)]; DELETE → 204 (после — 4 отклика); POST без токена → 401. Интеграционный тест истории (вкл. no-op без дубля) — PASS.
**Коммиты:** «feat: REST CRUD трекера откликов с лимитом Free и историей статусов (TASK-017)».
**Что осталось / блокеры:** лимит Free захардкожен (5) — интеграция с планом подписки в TASK-020 (CheckPremium снимет лимит для premium). Frontend Kanban — TASK-034.

### 2026-06-13 — TASK-043: [BUGFIX] Ложные срабатывания ShadowChecker
**Статус:** done
**Что сделано:**
- Проверка мессенджеров (telegram/whatsapp/телеграм/ватсап) теперь применяется только к источникам типа website; для telegram-источников не штрафуется (устранён false positive для вакансий из TG-каналов).
- Добавлены русскоязычные скам-маркеры (regex): «лёгкий/легкий заработок», «гарантированный доход», «без опыта от N <рублей>».
- `repository.Job.SourceType` (из sources.type через JOIN); `CheckJob` учитывает тип источника; `Check(models.Vacancy)` считает источник website.

**Тесты:** `go test ./internal/service/...` — все PASS, в т.ч. требуемые: TG-вакансия с упоминанием telegram → is_shadow=false; title='Работа' + русские скам-фразы → is_shadow=true; website с тем же текстом набирает больше очков, чем telegram.
**Коммиты:** «fix: shadow checker — telegram/whatsapp штраф только для website, рус. паттерны (TASK-043)».
**Что осталось / блокеры:** нет.

### 2026-06-13 — TASK-042: [BUGFIX] Очистка pkg/config/config.go
**Статус:** done
**Что сделано:**
- Удалены неиспользуемые поля прежнего проекта: KafkaConfig, FileConfig, CassandraHosts/Keyspace, GRPCPort, SSEPort (проверено grep — вне config.go не использовались).
- Добавлены: TelegramBotToken, GeminiAPIKey, GroqAPIKey, ProxyURL, ParseInterval (time.Duration, default 6h, безопасный парсинг с fallback).
- Дефолтный POSTGRES_DSN указывает на базу `aggregator` (было `chatdb`); все поля читаются из ENV.
- `.env.example` дополнен новыми переменными.

**Тесты:** `config.Load()` без ENV — дефолты без паники, DSN содержит `aggregator`, ParseInterval=6h; с TELEGRAM_BOT_TOKEN=test → cfg.TelegramBotToken=="test", PARSE_INTERVAL=1m → 1m; `go build ./...` без ошибок; unit-тесты PASS.
**Коммиты:** «refactor: очистка config — только релевантные поля, DSN на aggregator (TASK-042)».
**Что осталось / блокеры:** нет.

### 2026-06-13 — TASK-044: [BUGFIX] Реализация пустых заглушек + сохранение в TimerService
**Статус:** done
**Что сделано:**
- `internal/router/router.go` → `router.New(Deps)`: центральная сборка gin-движка (Logger/Recovery/CORS, /health, auth + vacancies + applications). `cmd/main.go` упрощён — делегирует роутинг сюда.
- `internal/service/RestService.go`: сервисный слой REST-доступа к вакансиям через `VacancyAdminService` (List/GetByID, БД-бэкенд). `handler.VacancyHandler` теперь использует `*RestService` вместо прямого `*JobRepo`.
- `VacancyAdminService` получил БД-методы List/GetByID (делегируют в JobRepo).
- `internal/service/SenderService.go`: диспетчер уведомлений по каналам (Sender-интерфейс + лог-заглушка; SMTP/Telegram-транспорты — TASK-021/023).
- `TimerService` переписан как структура с `*JobRepo`: `RunOnce` парсит источники, мёрджит детальную страницу и **сохраняет** вакансии через BatchInsert (раньше результат терялся: `_ = detailVacancy`). Источники и фабрика парсеров внедряемы → тестируемо.
- `SorterService.go` удалён (сортировка живёт в VacancyQueryService).

**Тесты:** live (compose app): сервер стартует, GET /health → 200, GET /api/vacancies → 200; auth/applications через router работают (register 201, без токена 401). Интеграционный тест `TimerService.RunOnce` с фейковым парсером — 2 вакансии сохранены в БД, зарплата распарсена. Unit: parseSalary, vacancyMapToJob. `go build`/`go vet`/весь набор — чисто.
**Коммиты:** «feat: реализация заглушек (router, RestService, SenderService) и сохранение в TimerService (TASK-044)».
**Что осталось / блокеры:** GET-эндпоинт вакансий доступен по `/api/vacancies` (не `/vacancies` — единый путь с TASK-010, без дублирования). ConfigParserService содержит плейсхолдер-источник; реальные SourceConfig с селекторами — TASK-049. Полноценная точка входа с горутинами (server+aggregator+bot) — TASK-045.

### 2026-06-13 — TASK-045: [BUGFIX] Точка входа приложения (main + internal/cmd)
**Статус:** done
**Что сделано:**
- `cmd/main.go`: загрузка .env/config → postgres pool → redis (опционально, предупреждение при недоступности) → запуск server/aggregator/bot в горутинах через sync.WaitGroup → ожидание SIGINT/SIGTERM → wg.Wait при остановке.
- `internal/cmd/server.go RunServer(ctx, cfg, pool)`: gin через `router.New`, graceful shutdown сервера по ctx.Done.
- `internal/cmd/aggregator.go RunAggregator(ctx, cfg, pool)`: `TimerService.Run` по cfg.ParseInterval.
- `internal/cmd/bot.go RunBot(ctx, cfg)`: заглушка (лог), блокируется до отмены контекста (полный бот — TASK-022).
- `pkg/db/redis.go NewClientRedis`: подключение с PING.

**Тесты:** локальный запуск бинаря — логи `redis connected`, `aggregator: started, interval=6h`, `listening on :18099`; `curl /health` → 200; SIGINT → `aggregator stopped` / `server stopped` / `all components stopped`, паник нет (grep panic = 0). Compose app пересобран, в логах все три компонента стартуют. `go build`/`go vet` чисто.
**Коммиты:** «feat: точка входа с горутинами server/aggregator/bot + graceful shutdown (TASK-045)».
**Что осталось / блокеры:** сигнатуры Run* принимают pool дополнительно к (ctx, cfg) — пул создаётся один раз в main (вместо дублирования соединения в каждом компоненте). Redis-клиент создаётся, но пока используется только для PING — лок парсинга/лимиты на Redis придут в TASK-012/020.

### 2026-06-13 — TASK-047: Дедупликация вакансий по fingerprint
**Статус:** done
**Что сделано:**
- Миграция 000006: колонка `fingerprint`, `BEFORE INSERT` триггер `set_vacancy_fingerprint` (вычисляет SHA256(lower(url+title+company)) при NULL — гарантирует инвариант для любого пути вставки, включая сырой SQL в тестах/сидах), бэкфилл существующих строк, `SET NOT NULL`, UNIQUE-индекс.
- `repository.Fingerprint(url,title,company)` — Go-формула идентична SQL-триггеру (проверено: хэш совпал с бэкфиллом БД до символа). `insertJobSQL` пишет fingerprint.
- `ON CONFLICT DO NOTHING` без указания таргета — пропуск при конфликте по url ИЛИ fingerprint; BatchInsert не плодит дубли.

**Тесты:** unit — детерминизм и регистронезависимость Fingerprint, длина 64 hex; интеграционный — повторный Create/BatchInsert одной вакансии даёт 1 запись, разные url → разные записи; live — повторный `cmd/parser --source=hh` (19 спарсено) не добавил дублей уже виденных. Полный `go test ./...` зелёный; migrate up/down чисто.
**Коммиты:** «feat: дедупликация вакансий по fingerprint SHA256(url+title+company) (TASK-047)».
**Что осталось / блокеры:** нет. (fingerprint включает url, поэтому одна вакансия с разными tracking-URL даст разные записи — нормализация url уже делается в hh-парсере; для других источников нормализацию можно усилить в TASK-049.)

### 2026-06-13 — TASK-046: Ротация User-Agent и защита от блокировок
**Статус:** done
**Что сделано:**
- `helpers.FetchWithColly` / `FetchWithCollyOpts(FetchOptions)`: пул из 12 реальных User-Agent (случайный на каждый запрос), `RespectRobotsTxt=false` (IgnoreRobotsTxt), MaxBodySize 10 MB, задержка 1–3 с между запросами к домену (colly LimitRule Delay+RandomDelay), ретрай при 429/503 (MaxRetries=2 + бэкофф), HTTP-прокси из `PROXY_URL` (опционально).
- UA-пул и `RandomUserAgent`/`RandomDelay` централизованы в helpers; в parser оставлены тонкие обёртки (совместимость с hh_test/cmd). Удалён дублирующий `fetchWithRandomUA` из hh.go и detail.go — оба используют общий `helpers.FetchWithColly`.

**Тесты:** unit (httptest) — после 503 происходит ретрай и возвращается 200, User-Agent выставлен в запросах; DefaultFetchOptions ≥10 UA и MinDelay≥1с; RandomDelay в диапазоне. Live: `cmd/parser --source=hh` — UA меняется (пул), между страницами задержка ~5с (≥1с), дубли отсекаются. build/vet/полный набор — чисто.
**Коммиты:** «feat: ротация User-Agent, задержки, ретраи и прокси в FetchWithColly (TASK-046)».
**Что осталось / блокеры:** прокси протестирован по коду (SetProxy из PROXY_URL); реальный прокси на этой машине не настроен — проверка шага 2 ограничена логикой/конфигом.

### 2026-06-13 — TASK-015: OAuth через Telegram (Login Widget)
**Статус:** done
**Что сделано:**
- `POST /api/auth/telegram`: `VerifyTelegramAuth` проверяет HMAC-SHA256 (secret = SHA256(bot_token), data_check_string из отсортированных непустых полей кроме hash); при успехе создаёт/привязывает аккаунт по telegram_id и выдаёт пару JWT.
- Миграция 000007: `users.email` → nullable (Telegram/OAuth-аккаунты без email; UNIQUE допускает несколько NULL). Откат проставляет плейсхолдер и возвращает NOT NULL.
- `UserRepo.GetByTelegramID` / `CreateTelegramUser`; `models.User` +Avatar +TelegramID; COALESCE(email,'') в выборках (общий scanUser/userColumns).
- `AuthService` принимает botToken; проброшен `router.Deps.BotToken` ← `RunServer(cfg.TelegramBotToken)`. compose `app` прокидывает TELEGRAM_BOT_TOKEN/JWT_SECRET/AI-ключи/CORS.

**Тесты:** unit — валидная подпись принимается, подделка поля/неверный/пустой hash/другой токен отклоняются; интеграция — первый вход создаёт пользователя, повтор привязывает без дубля, подделка → ошибка. Live (compose, BOT_TOKEN задан): валидная подпись → 200 + access/refresh; подделанный hash → 401; telegram_id=555001 / auth_provider=telegram сохранён; повтор → 1 пользователь. Полный `go test ./...` зелёный.
**Коммиты:** «feat: OAuth через Telegram Login Widget (HMAC-SHA256, JWT) (TASK-015)».
**Что осталось / блокеры:** объединение аккаунтов по email (если Telegram-профиль совпадает с существующим email-аккаунтом) — Telegram Login Widget не отдаёт email, поэтому слияние не применимо; общий механизм связывания OAuth-аккаунтов появится с Google/GitHub (TASK-014).

### 2026-06-13 — TASK-008: Парсер Telegram-каналов
**Статус:** done
**Что сделано:**
- `parser.TelegramChannelParser`: разбор публичного веб-превью `t.me/s/<channel>` (без токена). Из каждого `.tgme_widget_message`: title = первая непустая строка текста, url = permalink из `data-post` (`https://t.me/<channel>/<N>`), published_at из `time[datetime]` (RFC3339), первая внешняя ссылка (не t.me) → metadata.link. Сервисные сообщения без текста пропускаются.
- Источники type=telegram: `SourceRepo.Ensure` (upsert с типом/рынком) и `GetActiveByType`. Вакансии сохраняются с источником type=telegram (ensureSource не перетирает тип благодаря предварительному Ensure).
- `cmd/parser --source=telegram [--channel=<name>]`: один канал или все активные telegram-источники из БД; обновляет last_parsed_at.

**Тесты:** unit на фикстуре — 2 вакансии (3-я без текста пропущена), корректные title/permalink/date/metadata.link. Live: `--channel=durov` → 18 сообщений сохранены с датами и permalink-URL; источник создан как type=telegram, is_active=true (тестовые данные затем удалены каскадом).
**Коммиты:** «feat: парсер публичных Telegram-каналов через t.me/s/ (TASK-008)».
**Что осталось / блокеры:** многие job-каналы отключают публичное превью (t.me/s/ отдаёт 0 сообщений) — для них нужен Bot API (TASK-048). Реальные telegram-источники в seed не добавлял (зависят от внешних каналов); поток GetActiveByType готов и сработает при добавлении активных telegram-источников.

### 2026-06-13 — TASK-012: Фоновый воркер парсинга по расписанию (cron + Redis lock)
**Статус:** done
**Что сделано:**
- `service.AggregatorWorker`: проход по активным источникам (SourceRepo.GetActive) с диспетчеризацией — telegram → TelegramChannelParser, hh.ru → HHParser по списку стеков (`PARSE_STACKS`, default golang; MaxPages=5 для фонового прохода); прочие website-источники пропускаются (TASK-049). После каждого источника BatchInsert + обновление sources.last_parsed_at; логируются старт, счётчики добавленных, ошибки.
- `service.RedisLock` (SET NX PX): `RunOnce` под локом `aggregator:parse:lock` (TTL 30м) — второй параллельный инстанс получает отказ и пропускает запуск; при отсутствии Redis (nil-клиент) работает без распределённого лока.
- `RunScheduled` по cfg.ParseInterval; `internal/cmd/aggregator.go RunAggregator` получает redis-клиент из main (rdb теперь хранится и прокидывается).

**Тесты:** интеграционные — RedisLock: первый TryLock захватывает, второй на том же ключе отказывает, после release снова захватывает; AggregatorWorker.RunOnce с инъекцией фейковых hh/tg-парсеров сохраняет 2 вакансии и обновляет last_parsed_at обоих источников. Live-демо лока: worker-1 acquired=true, параллельный worker-2=false, worker-3 после release=true. Compose app в логах: `redis connected`, `aggregator: started, interval=6h, stacks=[golang]`. Полный `go test ./...` зелёный.
**Коммиты:** «feat: фоновый воркер парсинга по расписанию с Redis-локом (TASK-012)».
**Что осталось / блокеры:** hh.ru требует поисковый запрос — воркер парсит по PARSE_STACKS (не «все вакансии»); расширение списка стеков/источников — конфиг/TASK-049.

### 2026-06-13 — TASK-018: Загрузка и парсинг резюме (PDF/DOCX)
**Статус:** done
**Что сделано:**
- `POST /api/resume/upload` (multipart, RequireAuth): `ExtractResumeText` — PDF через ledongthuc/pdf, DOCX через stdlib (zip + извлечение текста из word/document.xml), TXT; неподдерживаемый формат → 422.
- `ExtractSkills`: словарь техскиллов с boundary-aware regex (go не ловится внутри mongodb/algorithm) и нормализацией синонимов (go→golang, postgres→postgresql, k8s→kubernetes, nodejs→node.js).
- Файл сохраняется по имени sha256(содержимое)+ext в `RESUME_STORAGE_PATH` (default ./storage/resumes); создаётся ResumeRecord с parsed_skills, последнее загруженное — primary (Create сбрасывает прежнее в транзакции). Ответ 201 {resume_id, parsed_skills}.

**Тесты:** unit — извлечение из DOCX и PDF (минимальный валидный PDF строится прямо в тесте с корректным xref), ≥3 навыка из обоих форматов, отказ PNG (ErrUnsupportedResume), отсутствие false-positive. Live (локальный бинарь + compose-postgres): DOCX → 201 (5 навыков), PDF → 201 (4 навыка), PNG → 422; parsed_skills сохранены в БД.
**Коммиты:** «feat: загрузка и парсинг резюме (PDF/DOCX) с извлечением навыков (TASK-018)».
**Что осталось / блокеры:** parsed_experience/parsed_education пока не извлекаются (только навыки) — структурный разбор опыта/образования можно добавить позже (AI-парсинг резюме — TASK-025). Хранилище локальное; S3-совместимое — опционально.

### 2026-06-13 — TASK-019: Матчинг навыков резюме с вакансией
**Статус:** done
**Что сделано:**
- `service.MatchSkills(resumeSkills, vacancySkills)`: пересечение множеств с нормализацией синонимов (go→golang, postgres→postgresql, k8s→kubernetes, nodejs→node.js); возвращает score (доля покрытых навыков вакансии, 0..100, округление до 0.1), matched_skills, missing_skills (отсортированы). Простое пересечение как fallback вместо KNN/GoLearn (допускается критериями).
- `GET /api/vacancies/:id/match` (RequireAuth): primary-резюме пользователя + skills вакансии. Нет резюме → 422, нет/теневая вакансия → 404, битый uuid → 404.

**Тесты:** unit — пример из задачи (резюме [golang,postgresql,docker] vs [golang,redis,kafka] → score 33.3, matched=[golang], missing=[kafka,redis]); синонимы → 100%; пустая вакансия → 0. Live: без резюме → 422; после загрузки DOCX-резюме [golang,postgresql,docker] и матча с вакансией [golang,redis,kafka] → score 33.3, matched=[golang], missing=[kafka,redis].
**Коммиты:** «feat: матчинг навыков резюме и вакансии (TASK-019)».
**Что осталось / блокеры:** богатый AI-матчер (must/nice-have, опыт) уже есть в provider.Matcher для AI-флоу (TASK-024+); здесь намеренно простой детерминированный матчинг по skills[].

### 2026-06-13 — TASK-032: Frontend — детальная страница вакансии
**Статус:** done
**Что сделано:**
- `VacancyDetailView.vue`: полные данные из GET /api/vacancies/:id (title, company, location, зарплата, описание, требования, skills-чипы, источник, дата); кнопка «Открыть оригинал» (target=_blank на vacancy.url); кнопка «Добавить в трекер» (для авторизованных).
- Блок матчинга навыков (score%, «есть»/«не хватает») — подгружается при наличии токена; 422 → подсказка загрузить резюме.
- `stores/auth.ts`: токен в localStorage (isAuthenticated, setTokens, logout) — заготовка под TASK-033. Axios-интерсептор подставляет Bearer; api-методы `fetchMatch`, `addToTracker`.

**Тесты:** `npm run build` (vue-tsc) — без ошибок типов; dev-сервер: SPA-маршрут `/vacancies/:id` → 200, API через прокси отдаёт все требуемые поля, модуль трансформируется без ошибок. Auth-gated части (матчинг/трекер) написаны под проверенные ранее контракты API (TASK-017/019).
**Коммиты:** «feat: детальная страница вакансии с матчингом и трекером (TASK-032)».
**Что осталось / блокеры:** полноценная E2E-проверка кнопок в браузере требует UI входа (TASK-033, зависит от OAuth TASK-014) — токен сейчас попадает в localStorage только программно.

### 2026-06-13 — TASK-034: Frontend — дашборд трекера откликов (Kanban)
**Статус:** done
**Что сделано:**
- Бэкенд: `ApplicationRepo.ListByUserWithVacancy` (JOIN vacancies → title/company/url); `GET /api/applications` обогащён vacancy-данными + поля active/free_limit/slots_left.
- Фронтенд `TrackerView.vue`: 5 колонок Kanban (Отправлено/Просмотрено/Собеседование/Оффер/Отклонено), карточки с названием/компанией/датой; native HTML5 drag-and-drop переноса между колонками с оптимистичным обновлением статуса (PATCH) и откатом при ошибке; удаление с window.confirm; счётчик «слотов X из Y».
- api-методы fetchApplications/updateApplicationStatus/deleteApplication.

**Тесты:** `npm run build` (vue-tsc) — без ошибок; live (token): обогащённый GET (vacancy_title/company, active=1, slots_left=4), PATCH→interview 200, после rejected active=0/slots_left=5, DELETE 204. Репозиторий/handler тесты зелёные.
**Коммиты:** «feat: Kanban-дашборд трекера откликов (TASK-034)».
**Что осталось / блокеры:** drag-and-drop проверяется в браузере; контракт API и сборка подтверждены. UI входа — TASK-033 (после OAuth TASK-014).

### 2026-06-13 — TASK-020: Система подписок (план + лимиты)
**Статус:** done
**Что сделано:**
- Миграция 000008: таблица `subscriptions` (user_id UNIQUE, plan free|premium, started_at, expires_at, payment_id); `AFTER INSERT` триггер на users авто-создаёт Free-план (любой путь регистрации) + бэкфилл существующих.
- `SubscriptionRepo.EffectivePlan` (premium активен только если expires_at пуст/в будущем), `SetPlan` (для платёжного вебхука TASK-037).
- Middleware: `OptionalAuth` (user_id из Bearer без обязательности), `CheckPremium` (Free/неавторизованный → 403/401), `CheckDailyLimit` (Redis-счётчик `dailyviews:<uid>:<date>`, INCR + TTL 24ч, Free сверх лимита → 429; premium и анонимные не лимитируются; fail-open при недоступном Redis).
- `GET /api/vacancies` обёрнут OptionalAuth + CheckDailyLimit (DAILY_VIEW_LIMIT, default 15). `router.Deps` получил Redis; rdb проброшен main → RunServer → router.

**Тесты:** интеграционный CheckPremium — новый пользователь free → 403, после SetPlan premium → 200, истёкший premium → снова 403 (авто-free через триггер подтверждён). Live (DAILY_VIEW_LIMIT=3): план нового пользователя = free; 3 GET /api/vacancies с Free JWT → 200, 4-й → 429; анонимный запрос не лимитируется.
**Коммиты:** «feat: подписки и middleware плана/дневного лимита (TASK-020)».
**Что осталось / блокеры:** CheckPremium навешан на аналитику (TASK-028); AI-эндпоинты — TASK-024+. Лимит трекера Free (TASK-017) можно перевести на EffectivePlan, чтобы premium снимал лимит.

### 2026-06-13 — TASK-028: Аналитика рынка труда (Premium)
**Статус:** done
**Что сделано:**
- `AnalyticsRepo.Salaries(stack, market)` — avg/min/max/sample_count по не-теневым вакансиям с salary_min (фильтр по market и стеку: skills[] или title ILIKE). `Trends(days)` — топ-20 навыков за период (unnest skills) с направлением up/down/flat (сравнение свежей половины окна со старшей).
- `GET /api/analytics/salaries` и `/api/analytics/trends?period=7d|30d|90d` под `RequireAuth + CheckPremium` (Free → 403).
- Кэш в Redis на 24ч; заголовок `X-Cache: HIT|MISS`; при недоступном Redis работает без кэша.

**Тесты:** live — Free JWT → 403; premium: salaries → {avg_salary, min_salary, max_salary, sample_count} (sample_count 11, avg 217455), повторный запрос → `X-Cache: HIT` (первый MISS); trends → 20 записей {skill, count, trend}.
**Коммиты:** «feat: аналитика рынка труда — зарплаты и тренды (Premium, Redis-кэш) (TASK-028)».
**Что осталось / блокеры:** навыки в БД не нормализованы при сохранении (hh-детали кладут «Golang» и «Go» раздельно), поэтому в трендах они идут отдельными строками — можно нормализовать на этапе сохранения (parser → normalizeSkill). Frontend-дашборд аналитики — TASK-036.

### 2026-06-14 — TASK-029: Парсеры дополнительных СНГ-источников
**Статус:** done
**Что сделано:**
- Общий CSS-парсер `parser.CardConfig.Parse` + реестр `CardSources`: извлекает title/company/salary/url из статической выдачи, разворачивает относительные ссылки в абсолютные, переиспользует ParseHHSalary. Единый интерфейс для всех card-источников.
- Конфиги: **habr** (career.habr.com) и **geekjob** (geekjob.ru) — парсятся из статического HTML; **getmatch** (getmatch.ru) — SPA, статика карточек не содержит (нужен Playwright), конфиг приведён, парсинг завершается без ошибки (0).
- `cmd/parser --source=habr|geekjob|getmatch --stack=...`; AggregatorWorker диспетчеризует website-источники через CardSources (по sources.name).

**Тесты:** unit на фикстурах — habr (2 карточки, 3-я без заголовка пропущена, абсолютные URL, query срезан), geekjob (1 вакансия, карточка-статья пропущена), неизвестный источник → ошибка. Live: `--source=habr` → 25 вакансий, `--source=geekjob` → 40 (реальные title/company/url), `--source=getmatch` → 0 без ошибки. Источники в БД — website/cis/active.
**Коммиты:** «feat: парсеры СНГ-источников Habr/Geekjob/Getmatch (TASK-029)».
**Что осталось / блокеры:** getmatch требует JS-рендеринга — можно подключить FetchWithPlaywright (если доступны браузерные бинарники) или их API. rabota.ru/superjob/avito/zarplata — TASK-049.

### 2026-06-14 — TASK-051: RSS-парсер вакансий
**Статус:** done
**Что сделано:**
- `parser.ParseRSS` разбирает RSS 2.0 (`channel>item`) и Atom (`feed>entry`) по содержимому: title, link/href (rel=alternate), pubDate (RFC1123Z) / updated (RFC3339), description/summary; пустые записи пропускаются.
- `FactoryService` возвращает `RSSParser` для platform='vacancy_rss' (RSSParser реализует service.Parser через VacancyMap). `FetchRSS → []repository.Job` для CLI и воркера.
- AggregatorWorker диспетчеризует источники `type='rss'` (FetchRSS по source.URL). Миграция 000009 расширила CHECK sources.type значением 'rss'.
- `cmd/parser --source=rss --feed=<url>`.

**Тесты:** unit на фикстурах — RSS 2.0 (2 записи, пустой title пропущен, pubDate распарсен), Atom (1 запись, href из rel=alternate). FactoryService('vacancy_rss') → *parser.RSSParser. Live: remoteok.com/remote-dev-jobs.rss → 100 вакансий с датами сохранены. Полный `go test ./...` зелёный.
**Коммиты:** «feat: RSS/Atom-парсер вакансий (TASK-051)».
**Что осталось / блокеры:** нет.

### 2026-06-14 — TASK-036: Frontend — дашборд аналитики (Premium)
**Статус:** done
**Что сделано:**
- `AnalyticsView.vue`: два bar-графика Chart.js — средняя зарплата по стекам (golang/python/java/js/ts) и тренды спроса (топ-10 навыков); фильтры период (7d/30d/90d) и рынок (СНГ/Глобальный) с перезагрузкой.
- Paywall для Free/неавторизованных: при 403 от API (или без токена) показывается блок «Перейти на Premium» вместо графиков.
- Экспорт CSV (Blob) и PDF (jsPDF) по данным аналитики. Маршрут `/analytics` + пункт навигации; api-методы fetchSalaries/fetchTrends.

**Тесты:** `npm run build` (vue-tsc) — без ошибок; dev-сервер: `/analytics` → 200, модуль трансформируется без ошибок. Контракт API (salaries/trends, 403 для Free) подтверждён в TASK-028. Рендер графиков и экспорт — в браузере (Chart.js/jsPDF).
**Коммиты:** «feat: дашборд аналитики рынка труда (Chart.js, paywall, экспорт) (TASK-036)».
**Что осталось / блокеры:** «Перейти на Premium» ведёт на /profile (апгрейд плана/оплата — TASK-037). Полная визуальная проверка графиков — в браузере.

### 2026-06-14 — TASK-049: оценка (отложена)
**Статус:** pending (требует внешней инфраструктуры)
**Оценка парсибельности:** zarplata.ru — статически парсится (тот же движок hh, идентичные data-qa: vacancy-serp__vacancy / serp-item__title), можно переиспользовать ParseHHSearchPage. rabota.ru — Nuxt SSR, данные карточек в JSON/глубоком DOM (хрупко). superjob.ru — выдача рендерится на клиенте/анти-бот (0 карточек в статике). avito.ru/rabota — жёсткий анти-бот (Cloudflare). Надёжное выполнение для superjob/avito требует headless-браузера (Playwright) и ротации платных прокси — инфраструктура из Milestone 5 PRD, недоступная/ненадёжная в текущем окружении. Поэтому отнесена к задачам с внешними зависимостями.
**Что осталось:** при наличии Playwright + прокси — добавить CardConfig/конфиги для всех 4 (zarplata можно сразу через hh-движок).

### 2026-06-14 — TASK-021: Email-уведомления через SMTP
**Статус:** done
**Что сделано:**
- `SMTPSender` (реализует service.Sender) — отправка через net/smtp (STARTTLS на 587) по `SMTP_HOST/PORT/USER/PASSWORD/FROM`; HTML-шаблоны: новые вакансии (weekly), смена статуса, follow-up.
- `MailQueue` — асинхронная отправка через Redis-список (LPUSH/BRPOP с таймаутом для graceful stop); при отсутствии Redis — синхронный fallback.
- Миграция 000010: `users.notification_settings` jsonb (weekly_vacancies/status_change/follow_up, default true). `UserRepo`: GetNotificationSettings, UpdateNotificationSettings, ListWeeklySubscribers.
- `GET/PATCH /api/users/me/notifications` (частичное обновление — отписка по каждому типу). `WeeklyDigest.Run` ставит подборку в очередь только подписчикам.
- `cmd/worker/mailer`: `--test` (тестовое письмо), `--weekly` (поставить подборку), без флагов — воркер очереди.

**Тесты:** unit — рендер 3 шаблонов, SMTP-not-configured → ошибка; интеграция — очередь (3 письма поставлены и обработаны фейк-sender'ом), weekly-рассылка исключает отписавшегося. Live: GET/PATCH /api/users/me/notifications — weekly_vacancies=false сохраняется в БД. Полный `go test ./...` зелёный.
**Что нужно от пользователя:** SMTP-креды для реальной отправки (шаги 1–2 «получи тестовое письмо»). Gmail: 2FA → пароль приложения → `SMTP_HOST=smtp.gmail.com, SMTP_PORT=587, SMTP_USER=<gmail>, SMTP_PASSWORD=<app-pass>, SMTP_FROM=<gmail>`; затем `go run ./cmd/worker/mailer --test --to=<email>`.
**Коммиты:** «feat: email-уведомления через SMTP — сервис, шаблоны, Redis-очередь, отписки (TASK-021)».

### 2026-06-14 — TASK-022: Telegram-бот (команды и поиск)
**Статус:** done
**Что сделано:**
- `internal/bot` на go-telegram/bot: `/start` (приветствие + инструкция по авторизации), `/search <стек>` (до 5 карточек вакансий, у каждой inline-кнопка «Открыть» → URL оригинала), `/filter` (inline-меню рынок/формат), `/settings` (подсказка про привязку аккаунта), default-обработчик неизвестных команд.
- Персонализация: рынок выдачи определяется по привязанному `telegram_id` (UserRepo.GetByTelegramID), иначе базовый поиск. Поиск — через `JobRepo.List` (тот же путь, что REST API).
- `formatVacancyCard` (текст + URL-кнопка, с экранированием Markdown и лимитом 5 навыков) вынесен отдельно и протестирован. `RunBot` поднимает long-polling, участвует в graceful shutdown (получает pool).

**Тесты:** unit — рендер карточки (title/company/location/зарплата, лимит навыков, кнопка «Открыть»), salaryLine. Live: токен валиден (`getMe` → @vacancies_aggregator_bot), compose-app поднимает бота — в логах `telegram bot: started`, без ошибок getUpdates/conflict. Полный `go test ./...` зелёный.
**Что нужно от пользователя:** интерактивная проверка — написать боту **@vacancies_aggregator_bot**: `/start`, `/search golang` (придут карточки с кнопкой «Открыть»). Токен уже в `.env` (бот запущен в контейнере).
**Что осталось / блокеры:** уведомления о новых вакансиях (TASK-023) — следующий шаг; полноценное управление /settings и persist выбранных /filter — можно расширить.

### 2026-06-14 — TASK-024: Единый AI-клиент (Gemini Flash / Groq)
**Статус:** done
**Что сделано:**
- `provider.AIClient`: общий `Generate(system, user)`; провайдеры по приоритету (Gemini → Groq) с автоматическим fallback при ошибке любого из них.
- `GeminiClient` (gemini-2.5-flash) и `GroqClient` (llama-3.3-70b-versatile) на едином `http.Client` с поддержкой HTTP-прокси из `PROXY_URL`.
- Логирование каждого запроса: провайдер, длительность, статус (ok|error).
- `cmd/tools/ai-test` — проверочный CLI.

**Тесты:** unit — fallback (первый падает → второй отвечает), порядок провайдеров, все упали → ошибка, без ключей → ошибка. Live (ключ Groq пользователя): запрос отработал за ~350мс, лог `provider=groq status=ok`; **fallback вживую** — с невалидным GEMINI_API_KEY Gemini вернул 400, клиент переключился на Groq (ok). `go test ./...`/vet — зелёные.
**Примечание:** у пользователя Gemini недоступен по региону и нет прокси, поэтому live-ответ именно от Gemini не проверялся; код Gemini готов и включается при наличии ключа/прокси. Groq — основной рабочий провайдер.
**Коммиты:** «feat: единый AI-клиент Gemini Flash / Groq с fallback и прокси (TASK-024)».

### 2026-06-14 — TASK-014: OAuth 2.0 (Google и GitHub)
**Статус:** done
**Что сделано:**
- `handler/oauth`: `/api/auth/{google,github}/redirect` и `/callback` на golang.org/x/oauth2 (endpoints google/github). State в httpOnly-cookie (CSRF), обмен code→token, загрузка профиля: Google `oauth2/v2/userinfo` (email/name/picture), GitHub `/user` + `/user/emails` (primary verified).
- `UserRepo.UpsertOAuthUser` — создание или объединение по email (ON CONFLICT email), заполнение avatar/auth_provider; `AuthService.LoginOAuth` → пара JWT. Callback редиректит на `FRONTEND_URL/auth/callback#access_token=...&refresh_token=...`.
- Конфиг: GOOGLE/GITHUB client id/secret, OAUTH_REDIRECT_BASE (default :8081), FRONTEND_URL; compose прокидывает OAuth + SMTP.

**Тесты:** интеграция — LoginOAuth создаёт пользователя (auth_provider=google, avatar заполнен), повторный вход с тем же email (другой провайдер) объединяет без дубля, id не меняется. Live (Google-креды пользователя): `GET /api/auth/google/redirect` → 302 на accounts.google.com с client_id/redirect_uri/scope=openid email profile/state; контейнер обрабатывает; github без кредов → 503.
**Что нужно от пользователя:** интерактивная проверка полного флоу в браузере — открыть `http://localhost:8081/api/auth/google/redirect`, войти Google-аккаунтом → callback создаст аккаунт и редиректнет с токенами. GitHub-креды появятся после деплоя (нужен публичный URL) — код готов, включится при наличии GITHUB_CLIENT_ID/SECRET.
**Коммиты:** «feat: OAuth 2.0 вход через Google и GitHub (TASK-014)».

### 2026-06-14 — TASK-033: Frontend — страницы авторизации
**Статус:** done
**Что сделано:**
- `LoginView` (/login): форма email+пароль с inline-валидацией (неверный email, 401 → «неверный email или пароль»); кнопки «Войти через Google/GitHub» (redirect на `/api/auth/<provider>/redirect` через прокси) и «Войти через Telegram» (ссылка на бота).
- `RegisterView` (/register): имя+email+пароль (min 8, 409 → «email уже зарегистрирован»).
- `OAuthCallbackView` (/auth/callback): читает `access_token`/`refresh_token` из URL-фрагмента после OAuth-редиректа бэкенда, сохраняет в auth-store, редиректит на `/`.
- Редирект после входа на `?redirect=`; токен в localStorage (сессия сохраняется); навигация Войти/Выйти по состоянию авторизации. api-методы login/register.

**Тесты:** `npm run build` (vue-tsc) — без ошибок; dev-сервер: /login, /register, /auth/callback → 200; register (201) и login (возвращает токены) через прокси работают.
**Что нужно от пользователя:** интерактивно — открыть `http://localhost:5173/login`, войти email+паролем или нажать «Войти через Google» (полный OAuth-флоу в браузере).
**Коммиты:** «feat: страницы авторизации (вход, регистрация, OAuth-кнопки) (TASK-033)».

### 2026-06-15 — TASK-026: AI-генератор сопроводительных писем (Premium)
**Статус:** done
**Что сделано:**
- `service.AIFeatures` поверх единого AI-клиента: `CoverLetter(resume, vacancy, style)` со стилями formal|friendly|brief; промпт из навыков резюме + заголовка/компании/навыков/описания вакансии. (Заодно реализованы AdaptResume, FollowUp, AutoReply для TASK-025/050.)
- `POST /api/ai/cover-letter` под `RequireAuth + CheckPremium`; Free → 403, нет вакансии → 404, AI не настроен → 503.
- AI-клиент собирается в router из конфига (Groq/Gemini/Proxy).

**Тесты:** unit — сборка промптов (resumeSummary/vacancySummary), not-configured. Live (Groq-ключ пользователя): Premium formal → письмо 1600 символов по реальной вакансии (Golang-разработчик), brief → 627 (короче); Free → 403.
**Коммиты:** «feat: AI-генератор сопроводительных писем (Premium) (TASK-026)».

### 2026-06-15 — TASK-050: AI follow-up и автоответы (Premium)
**Статус:** done
**Что сделано:**
- `POST /api/ai/follow-up {application_id}` — письмо по данным отклика (компания, должность, дней с подачи через ApplicationRepo.GetByIDWithVacancy) → `AIFeatures.FollowUp`.
- `POST /api/ai/auto-reply {message_text}` — ответ на письмо работодателя → `AIFeatures.AutoReply`.
- Оба под `RequireAuth + CheckPremium`.

**Тесты:** live (Groq): follow-up → письмо 610 символов по реальному отклику; auto-reply → 296 символов; Free → 403.
**Коммиты:** «feat: AI follow-up письма и автоответы работодателям (Premium) (TASK-050)».

### 2026-06-22 — TASK-025: AI-адаптация резюме под вакансию + PDF (Premium)
**Статус:** done
**Что сделано:**
- `POST /api/ai/resume/adapt {vacancy_id}` — `AIFeatures.AdaptResume` по первичному резюме пользователя + вакансии → adapted_text; нет резюме → 422, нет вакансии → 404.
- Генерация PDF (go-pdf/fpdf, Unicode-шрифт DejaVu из FONT_PATH или системных путей через `AddUTF8FontFromBytes`) с кириллицей; файл сохраняется под sha-именем, возвращается `download_url`.
- `GET /api/ai/resume/adapted/:name` (RequireAuth+CheckPremium) отдаёт PDF (валидация имени regex, FileAttachment).
- Dockerfile: `apk add font-dejavu`; compose: `RESUME_STORAGE_PATH=/tmp/aggregator/resumes` (контейнерный uid 1000 не пишет в `/storage` при workdir `/` — заодно починена загрузка резюме в контейнере).

**Тесты:** unit — генерация валидного PDF (`%PDF-`, кириллица). Live (Groq): резюме загружено, adapt → adapted_text 1229 символов + download_url, время 5с (< 30с); GET download_url → 200, PDF 24KB; Free → 403.
**Коммиты:** «feat: AI-адаптация резюме под вакансию + PDF (Premium) (TASK-025)».

### 2026-06-22 — TASK-052: Очистка пустых артефактов
**Статус:** done
**Что сделано:** удалены пустые `pkg/utils/{summarization,embeddings,search}.go` (только `package utils`) и пустая директория `internal/covergen`. Проверено: нигде не импортировались. `go build ./...` зелёный.
**Коммиты:** «chore: удалить пустые артефакты pkg/utils и covergen (TASK-052)».

### 2026-06-22 — TASK-053: TelegramSender для уведомлений
**Статус:** done
**Что сделано:** реализован `TelegramSender` (`internal/service/telegram_sender.go`, implements `Sender`) — отправка в чат через Bot API, `Notification.To` = chat_id, Markdown-заголовок из Subject. Введён интерфейс `tgAPI` для мокабельности. Регистрируется в `SenderService` для канала `telegram`.
**Тесты:** unit — отправка через мок, ошибка на нечисловой chat_id, диспетчеризация через `SenderService.Register/Send`.
**Коммиты:** «feat: TelegramSender для уведомлений в Telegram (TASK-053)».
**Что осталось:** сам `SenderService` ещё не подключён в точке входа приложения (email идёт напрямую через MailQueue) — интеграция в составе TASK-054/digest.

### 2026-06-22 — TASK-023: Telegram-уведомления о новых вакансиях
**Статус:** done
**Что сделано:**
- `UserRepo.ListTelegramSubscribers` — пользователи с `telegram_id` и включённой подпиской `weekly_vacancies`.
- `service/TelegramDigest` (`telegram_digest.go`) — берёт топ-5 видимых вакансий (`JobRepo.ListVisible`), рендерит Markdown-сообщение со ссылкой «Открыть» на каждой вакансии и «Все вакансии» в конце, рассылает через `Sender` (TelegramSender).
- Режим воркера `cmd/worker/mailer --weekly-telegram`: подключает Postgres + TelegramSender, шлёт подборку подписчикам.
**Тесты:** unit — `renderTelegramDigest` (ссылки Открыть/Все вакансии, прочерк для пустой компании).
**Коммиты:** «feat: Telegram-рассылка новых вакансий (TASK-023)».
**Что осталось:** отписка кнопкой прямо в боте — в составе TASK-054 (настройки бота); подписка уже учитывается через notification_settings.

### 2026-06-22 — TASK-054: Персонализация и настройки Telegram-бота
**Статус:** done
**Что сделано:**
- `internal/bot/filters.go` — потокобезопасный per-chat `filterStore` (market, work_format).
- `/filter` показывает текущий выбор; callback-хендлеры `market:`/`format:` сохраняют выбор; `/search` применяет сохранённые фильтры (market + work_format) вместо хардкода.
- `/settings` для привязанного пользователя показывает статус еженедельных уведомлений с кнопками «Включить»/«Отписаться»; callback `notify:on|off` пишет `WeeklyVacancies` через `UserRepo.UpdateNotificationSettings`. Это и есть отписка из бота (закрывает остаток TASK-023).
- Добавлен `answerCallback` и `userByCallback`.
**Тесты:** unit — `filterStore` (изоляция чатов, частичное обновление), `filterSummary`.
**Коммиты:** «feat: персонализация и настройки Telegram-бота (TASK-054)».

### 2026-06-22 — TASK-048: Парсер закрытых TG-каналов через Bot API
**Статус:** done
**Что сделано:**
- `internal/parser/telegram_bot.go` — `TelegramBotParser` (implements service.Parser). go-telegram/bot не экспонирует getUpdates вне long-polling, поэтому запрос к Bot API `getUpdates` идёт напрямую по HTTP (apiBase/client инъектируются для тестов).
- `ExtractTelegramBotVacancies` — из channel_post/message: title=первая строка, url=`t.me/<username>/<id>`, published_at=дата; приватные каналы без username и пустые сообщения пропускаются.
- `FactoryService` теперь возвращает `TelegramBotParser` для platform=`telegram_bot` (раскомментировано).
**Тесты:** unit — извлечение из апдейтов (пропуск пустых/приватных), Parse через httptest-мок, ошибка без токена.
**Коммиты:** «feat: парсер закрытых TG-каналов через Bot API (TASK-048)».

### 2026-06-22 — TASK-027: Тренажёр собеседований (Premium)
**Статус:** done
**Что сделано:**
- Миграция `000011_interview_questions` — таблица + индексы по stack/difficulty + seed (8 вопросов golang). Применена к локальной БД.
- `models.InterviewQuestion`, `repository.InterviewRepo` (List с фильтром stack/difficulty, Top по asked_count, GetByID с инкрементом asked_count).
- `AIFeatures.InterviewFeedback` — AI-фидбек на ответ кандидата.
- `handler.InterviewHandler`: `GET /api/interview/questions`, `GET /api/interview/top`, `POST /api/interview/answer` — все под `RequireAuth + CheckPremium`. Зарегистрирован в router.
**Тесты:** integration (реальная БД, 5434) — List/фильтр/GetByID-инкремент/Top: PASS. Unit-пакеты service/parser/bot/handler зелёные.
**Коммиты:** «feat: тренажёр собеседований с AI-фидбеком (TASK-027)».

### 2026-06-22 — TASK-035: Страница профиля и загрузка резюме (Frontend)
**Статус:** done
**Что сделано:**
- Бэкенд: `GET /api/users/me` (имя, email, avatar, plan через SubscriptionRepo.EffectivePlan); `GET /api/resume` (первичное резюме/навыки, 404 без резюме); `PATCH /api/resume/skills` (ручная правка списка навыков → UpdateParsedData). UserHandler получил SubscriptionRepo.
- Фронтенд `web/src/api/client.ts`: `fetchProfile`, `fetchNotifications`/`updateNotifications`, `fetchResume`/`uploadResume`/`updateResumeSkills` + типы.
- `ProfileView.vue` (вместо заглушки): карточка пользователя с бейджем плана; drag-and-drop + выбор файла (PDF/DOCX) загрузки резюме с обработкой 422; редактируемый список навыков (добавить/удалить/сохранить); тумблеры уведомлений (weekly/status/follow-up) с оптимистичным обновлением и откатом.
**Тесты:** `npm run build` — ProfileView компилируется, типы валидны; backend go build + handler-тесты зелёные.
**Коммиты:** «feat: страница профиля, загрузка резюме и правка навыков (TASK-035)».

### 2026-06-22 — TASK-037: Платёжная интеграция Premium (ЮKassa)
**Статус:** done
**Что сделано:**
- `config.YooKassaConfig` (ShopID/SecretKey/цена/валюта/return_url/период) из ENV; `.env.example` дополнен.
- `service.PaymentService`: `CreateSession` → POST `/v3/payments` (Basic-auth, Idempotence-Key, metadata.user_id) → confirmation_url; `HandleWebhook` → на `payment.succeeded`+status `succeeded` выдаёт premium через `SubscriptionRepo.SetPlan` с expires_at = now+период. apiBase/client инъектируются.
- `handler.PaymentHandler`: `POST /api/payments/create-session` (RequireAuth), `POST /api/payments/webhook` (без auth). Зарегистрирован при наличии Config.
- Фронт: `createPaymentSession` + кнопка «Перейти на Premium» в ProfileView с редиректом на оплату.
**Тесты:** unit — CreateSession (httptest: basic-auth, idempotence, confirmation_url), not-configured, webhook игнор pending, ошибка без user_id. Integration (БД 5434) — webhook succeeded переводит план free→premium с будущим expires_at: PASS. `npm run build` ок.
**Выбор провайдера:** пользователь выбрал ЮMoney/ЮKassa (СНГ-фокус).
**Коммиты:** «feat: платёжная интеграция Premium через ЮKassa (TASK-037)».

### 2026-06-22 — TASK-038 и TASK-049: отложены по решению пользователя
- TASK-038 (массовые отклики через Chromedp на hh.ru) — пропущено: нарушает ToS площадок, не тестируется без реальных аккаунтов. Остаётся pending.
- TASK-049 (парсеры rabota.ru/SuperJob/Avito/zarplata) — пропущено: CSS-селекторы нельзя проверить без живого DOM. Остаётся pending до доступа к источникам.

### 2026-07-10 — автоотклики и Google Calendar feed
**Статус:** частично done без внешних аккаунтов
**Что сделано:**
- Автоотклики доведены до безопасного контура: миграция `000021_auto_apply`, настройки Premium, дневной лимит до 200, фоновый worker, ручной запуск, подбор кандидатов, создание `applications.auto=true`, автозаполнение анкеты и сопроводительного.
- Добавлена фронтенд-страница `/auto-apply` для настроек фильтров, анкеты, статуса квоты и ручного запуска.
- Для Google Calendar добавлен приватный iCalendar feed: миграция `000022_calendar_feed_token`, API выдачи/сброса URL и публичный `.ics` endpoint по токену. В трекере появилась кнопка получения ссылки для подписки в Google Calendar.
**Тесты:** `npm run build` — успешно; `GOCACHE=/tmp/aggregator-gocache go test ./internal/service ./internal/handler ./internal/repository` — успешно; `GOCACHE=/tmp/aggregator-gocache go test ./...` — успешно после запуска вне sandbox для `httptest` listen socket.
**Что осталось / блокеры:** TASK-038 остаётся pending в исходной формулировке, потому что реальная отправка откликов через Chromedp на hh.ru/другие площадки требует пользовательских аккаунтов, согласий и проверки правил площадок. Прямой Google Calendar API sync требует Google OAuth consent/scopes и хранения refresh-токенов; без этого реализован подписочный `.ics` feed.

### 2026-06-29 — TASK-055/049/056: RSS-источники + HTML-парсеры по образцам
**Статус:** TASK-055 done, TASK-049 done, TASK-056 частично (CSS-сайты готовы; SPA — остаток)
**Что сделано:**
- RSS (TASK-055): миграция 000012 — weworkremotely.com, jobspresso.co, remoteok.com (active), golang.cafe (inactive, стабильный 429). Воркер уже обрабатывает type='rss' через FetchRSS. Live-проверка: WeWorkRemotely 21, Jobspresso 10, RemoteOK 100 (ротация UA пробила 403).
- HTML-источники: добавлены конфиги в parser.CardSources с селекторами, выведенными из docs/samples. hh-движок (zarplata.ru, rabota.by) — через стабильные data-qa. Миграция 000013 заводит источники (воркер парсит по cardConfigByName).
- TASK-049 done: rabota.ru, superjob.ru, zarplata.ru (avito → антибот, перенесён в TASK-057).
- TASK-056 частично: work.ua, rabota.by, praca.by, jobs.devby.io готовы; olx.ua is_active=false (по golang выдаёт книги).
**Тесты:** card_samples_test.go прогоняет ParseCards на сохранённых образцах (skip без файла): superjob 23, zarplata 29, rabota.by 50, praca 20, jobs.devby 6, rabota.ru 3, work.ua 2, olx 3 — все с непустыми title/url.
**Анализ образцов:** таблица итогов в docs/samples/README.md. Ошибки/404: belmeta, enbek.kz, gorodrabot.kz, golangprojects, geeklink. Лендинги (не та страница): aidoos, krop. Антибот: avito. SPA (нужен __NEXT_DATA__): arc.dev, remote.co, wellfound.
**Коммиты:** «feat: HTML-парсеры СНГ-источников по образцам + RSS (TASK-049/055/056)».

### 2026-06-29 — TASK-056: парсеры доп. СНГ + SPA (__NEXT_DATA__)
**Статус:** done (мелкий долг: wellfound, golangprojects, geeklink)
**Что сделано:**
- CardSources: добавлены gorodrabot.kz, belmeta.com, enbek.kz (селекторы из пересохранённых образцов). belmeta — флаг KeepQuery (ссылка /jobdesc?id=). Миграция 000014.
- nextdata.go: парсер SPA-сайтов на Next.js из `__NEXT_DATA__` — ParseArcDev (30 вакансий: title/url/company/published) и ParseRemoteCo (50: + salary). Реестр NextDataSources, диспетч в aggregator_worker.parseSource через NextDataByName. Миграция 000015 (arc.dev, remote.co; global).
- golang.cafe оставлен на RSS (Tailwind-классы нестабильны для CSS).
**Тесты:** card_samples_test.go (+gorodrabot/belmeta/enbek, проверка уникальности URL), nextdata_test.go (arc.dev 30, remote.co 50). Все зелёные.
**Долг:** wellfound (Apollo-кэш сложной формы + антибот при live), golangprojects (ждёт пересохранения), geeklink (ERROR 520 на стороне сайта).
**Коммиты:** «feat: SPA-парсер __NEXT_DATA__ для arc.dev/remote.co (TASK-056)».

### 2026-06-29 — TASK-056: golangprojects.com
**Статус:** добавлен. CardSources-конфиг (List `a[href*='/golang-go-job-']`, Title `b`, URLSel `:self`). В ParseCards добавлена поддержка URLSel ":self" — ссылка из атрибута самого элемента карточки (карточка = `<a>`). Тест: 40 вакансий, уникальные URL. Миграция 000016. Остаток долга TASK-056: wellfound, geeklink (520).
