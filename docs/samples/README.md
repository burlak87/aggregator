# Образцы HTML страниц поиска для парсеров (TASK-049 / TASK-056)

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
