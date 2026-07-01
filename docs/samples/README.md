# Образцы HTML страниц поиска для парсеров (TASK-049 / TASK-056)

## Итоги анализа сохранённых файлов (2026-06-29)

| Файл | Размер | Статус | Вывод |
|------|--------|--------|-------|
| `superjob.html`     | 562K | ✅ годен | Карточки `f-test-vacancy-item-*` (стабильные test-атрибуты) |
| `rabota_ru.html`    | 674K | ✅ годен | Реальная выдача, ссылки `/vacancy/...` |
| `zarplata_ru.html`  | 1.8M | ✅ годен | ~130 карточек вакансий |
| `rabota_by.html`    | 2.0M | ✅ годен | hh-движок, ~150 ссылок `/vacancy/<id>` |
| `work_ua.html`      | 163K | ✅ годен | Выдача по `golang` |
| `olx_ua.html`       | 374K | ✅ годен | Выдача по `golang` |
| `praca_by.html`     | 366K | ✅ годен | Много карточек вакансий |
| `jobs_devby.html`   | 75K  | ✅ годен | IT-вакансии Беларуси |
| `arc_dev.html`      | 200K | ⚠️ SPA  | Next.js, данные в `__NEXT_DATA__` — нужен JSON-парсер, не CSS |
| `remote_co.html`    | 405K | ⚠️ SPA  | Next.js, аналогично — JSON-парсер |
| `wellfound.html`    | 393K | ⚠️ SPA  | Hydrated DOM, классы хешированы — нужен JSON/`__NEXT_DATA__` |
| `avito.html`        | 1.6M | ⛔ антибот | Страница «Доступ ограничен» + captcha → в TASK-057 |
| `aidoos.html`       | 265K | ⛔ не та страница | Лендинг AiDOOS, не поиск вакансий |
| `krop.html`         | 50K  | ⛔ не та страница | Лендинг Krop Portfolio Builder, не поиск вакансий |
| `belmeta.html`      | 36B  | ⛔ ошибка | «Страница не найдена» (404) |
| `enbek_kz.html`     | 39B  | ⛔ ошибка | «Страница не найдена» (404) |
| `gorodrabot_kz.html`| 39B  | ⛔ ошибка | «Страница не найдена» (404) |
| `golangprojects.html`| 14B | ⛔ ошибка | «Page Not Found» (404) |
| `geeklink.html`     | 9B   | ⛔ ошибка | «ERROR 520» (Cloudflare) |

**Реализую сейчас (CSS-парсинг):** superjob, rabota.ru, zarplata.ru, rabota.by, work.ua, olx.ua, praca.by, jobs.dev.by.
**JSON-парсер `__NEXT_DATA__` РЕАЛИЗОВАН (parser/nextdata.go):** arc.dev (30 вакансий), remote.co (50). wellfound — отложен (Apollo-кэш сложной формы + антибот при live-загрузке).
**Нужно пересохранить (правильный URL поиска):** aidoos, krop, belmeta, enbek.kz, gorodrabot.kz, golangprojects, geeklink — открытые ссылки вели на 404/лендинг. Уточнённые URL ниже в таблице.
**В TASK-057 (антибот):** avito.

---

## ⚠️ ФАЙЛЫ, КОТОРЫЕ НУЖНО ПЕРЕСОХРАНИТЬ

Эти 7 файлов сейчас содержат 404/лендинг — открытые ранее ссылки были неверные.
Перезапиши файл тем же способом (F12 → Elements → Copy outerHTML), но по правильному URL.
Если URL ниже всё равно даёт 404 — **открой главную сайта, введи `golang` в поиск
и скопируй URL из адресной строки результатов**, это самый надёжный путь.

| Файл | Исправленный URL | Статус |
|------|------------------|--------|
| `gorodrabot_kz.html`  | https://kazahstan.gorodrabot.kz/golang_developer | ✅ ГОТОВО (145 вакансий, конфиг+тест) |
| `belmeta.html`        | https://belmeta.com/vacansii?q=golang | ✅ ГОТОВО (JS-список, в DOM 2 карточки; конфиг+тест) |
| `enbek_kz.html`       | https://enbek.kz/ru/search/vacancy?prof=golang+developer | ✅ ГОТОВО (Livewire, в DOM 2 карточки; конфиг+тест) |
| `golang_cafe.html`    | (добавлен пользователем) | ↩️ оставлен на RSS (Tailwind-классы нестабильны для CSS) |
| `golangprojects.html` | https://www.golangprojects.com/ | ✅ ГОТОВО (40 вакансий, конфиг+тест, URLSel `:self`) |
| `geeklink.html`       | https://geeklink.io/job-category/golang-razrabotchik/ | ⛔ снова ERROR 520 (Cloudflare) — повторить позже |

### Эти два — НЕ пересохранять (выкинуть из списка)
| Сайт | Почему |
|------|--------|
| `aidoos.html` | AiDOOS — платформа аутсорс-доставки, публичного борда вакансий по golang нет |
| `krop.html`   | Krop — конструктор портфолио-сайтов, не job-борд |

> После пересохранения напиши мне, например «готов golangprojects и gorodrabot» —
> я выведу селекторы и добавлю их в `parser.CardSources` с тестами.

---

Сюда нужно положить **сохранённый HTML страницы поиска по запросу `golang`** для каждого
сайта. Из этих файлов я (Claude) выведу CSS-селекторы, напишу конфиги `SourceConfig`
и юнит-тесты на этих же файлах — тебе не нужно работать с DevTools вручную.

## Как сохранить HTML (универсальный способ, работает и для SPA)

1. Открой URL поиска (см. таблицу ниже) в браузере, дождись полной загрузки списка вакансий.
2. Нажми **F12** → вкладка **Elements** (Элементы).
3. Правый клик по самому верхнему тегу `<html>` → **Copy → Copy outerHTML**.
4. Создай файл `docs/samples/<имя>.html` и вставь скопированное.

> Почему именно «Copy outerHTML», а не Ctrl+S: он сохраняет **уже отрисованный** DOM
> (после отработки JS). Для Arc.dev/Wellfound (SPA) это единственный надёжный путь.
> Для обычных сайтов тоже подходит.

Альтернатива для не-SPA сайтов: `Ctrl+S` → «Веб-страница, только HTML».

## Имена файлов и URL поиска по `golang`

> Если URL не открывается / сайт изменил формат — просто введи `golang` в поиск на сайте
> и скопируй URL из адресной строки результатов. Точный URL не критичен, важен сам HTML.

### TASK-049 (СНГ, приоритетные)
| Файл | URL поиска |
|------|-----------|
| `rabota_ru.html`    | https://www.rabota.ru/vacancy?query=golang |
| `superjob.html`     | https://russia.superjob.ru/vacancy/search/?keywords=golang |
| `avito.html`        | https://www.avito.ru/all/vakansii?q=golang |
| `zarplata_ru.html`  | https://www.zarplata.ru/vacancies?text=golang |

### TASK-056 (СНГ)
| Файл | URL поиска |
|------|-----------|
| `work_ua.html`      | https://www.work.ua/jobs-golang/ |
| `olx_ua.html`       | https://www.olx.ua/uk/rabota/q-golang/ |
| `rabota_by.html`    | https://rabota.by/search/vacancy?text=golang |
| `belmeta.html`      | https://belmeta.com/vacancies?q=golang |
| `praca_by.html`     | https://praca.by/search/vacancies/?query=golang |
| `gorodrabot_kz.html`| https://gorodrabot.kz/golang |
| `enbek_kz.html`     | https://www.enbek.kz/ru/vacancies?text=golang |
| `remote_co.html`    | https://remote.co/remote-jobs/developer/ |
| `jobs_devby.html`   | https://jobs.devby.io/?search=golang |

### TASK-056 (глобальные)
| Файл | URL поиска |
|------|-----------|
| `golangprojects.html` | https://www.golangprojects.com/golang-go-job-vacancies.html |
| `krop.html`           | https://www.krop.com/creative-jobs/?q=golang |
| `geeklink.html`       | https://geeklink.io/job-category/golang-razrabotchik/ |
| `aidoos.html`         | (введи golang в поиск на https://www.aidoos.com и скопируй URL) |
| `arc_dev.html`        | https://arc.dev/remote-jobs?search=golang  (SPA → только Copy outerHTML) |
| `wellfound.html`      | https://wellfound.com/role/r/golang-developer  (SPA → только Copy outerHTML) |

## Что делать после

Сохрани сколько успеешь файлов (не обязательно все сразу) и напиши мне, например:
«готов superjob и work.ua». Я сразу выведу селекторы по этим файлам, заведу конфиги и тесты.

Файлы `*.html` в этой папке игнорируются git (см. .gitignore) — они большие и нужны
только локально для вывода селекторов.
