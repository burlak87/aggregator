package parser

import (
	"fmt"
	"net/url"
	"strings"

	"aggregator/internal/helpers"
	"aggregator/internal/repository"

	"github.com/PuerkitoBio/goquery"
)

// CardConfig описывает CSS-парсер списка вакансий конкретного сайта.
type CardConfig struct {
	Name      string // имя источника (= sources.name)
	BaseURL   string // для разворачивания относительных ссылок
	SearchURL func(stack string) string
	List      string // селектор карточки
	Title     string // селектор заголовка (обязателен)
	URLSel    string // селектор ссылки (если пусто — Title)
	URLAttr   string // атрибут ссылки (по умолчанию href)
	Company   string // селектор компании (опционально)
	Salary    string // селектор зарплаты (опционально)
	KeepQuery bool   // не срезать query-параметры из URL (когда id передаётся в ?id=)
}

// CardSources — реестр конфигов СНГ-источников (CSS-парсинг статической выдачи).
var CardSources = map[string]*CardConfig{
	"habr": {
		Name:    "career.habr.com",
		BaseURL: "https://career.habr.com",
		SearchURL: func(s string) string {
			return "https://career.habr.com/vacancies?q=" + url.QueryEscape(s) + "&type=all"
		},
		List:    ".vacancy-card",
		Title:   ".vacancy-card__title-link",
		Company: ".vacancy-card__company a",
		Salary:  ".vacancy-card__salary",
	},
	"geekjob": {
		Name:      "geekjob.ru",
		BaseURL:   "https://geekjob.ru",
		SearchURL: func(s string) string { return "https://geekjob.ru/?q=" + url.QueryEscape(s) },
		List:      "li.collection-item",
		Title:     "a.title.truncate",
		Company:   "p.company-name a",
	},
	"getmatch": {
		// getmatch.ru рендерит выдачу на клиенте (SPA); статический HTML карточек
		// не содержит — требуется JS-рендеринг (Playwright). Конфиг приведён для
		// единообразия; селекторы — предположительные.
		Name:      "getmatch.ru",
		BaseURL:   "https://getmatch.ru",
		SearchURL: func(s string) string { return "https://getmatch.ru/vacancies?sp=" + url.QueryEscape(s) },
		List:      "b-vacancy-card, .b-vacancy-card",
		Title:     ".b-vacancy-card__title, h3",
		Company:   ".b-vacancy-card__company",
		Salary:    ".b-vacancy-card__salary",
	},

	// --- TASK-049 / TASK-056: источники, селекторы которых выведены из
	// сохранённых образцов docs/samples (см. card_samples_test.go). ---

	"superjob": {
		Name:    "superjob.ru",
		BaseURL: "https://russia.superjob.ru",
		SearchURL: func(s string) string {
			return "https://russia.superjob.ru/vacancy/search/?keywords=" + url.QueryEscape(s)
		},
		List:    "[class*='f-test-vacancy-item-']",
		Title:   "a[href*='/vakansii/']",
		Company: ".f-test-text-vacancy-item-company-name",
		Salary:  ".f-test-text-company-item-salary",
	},
	"rabota_ru": {
		Name:      "rabota.ru",
		BaseURL:   "https://www.rabota.ru",
		SearchURL: func(s string) string { return "https://www.rabota.ru/vacancy?query=" + url.QueryEscape(s) },
		List:      ".vacancy-preview-card",
		Title:     ".vacancy-preview-card__title",
		URLSel:    "a[href*='/vacancy/']",
		Company:   ".vacancy-preview-card__company-name",
		Salary:    ".vacancy-preview-card__salary",
	},
	// zarplata.ru и rabota.by работают на движке hh (magritte) — классы хешированы,
	// поэтому используем стабильные data-qa атрибуты.
	"zarplata": {
		Name:      "zarplata.ru",
		BaseURL:   "https://www.zarplata.ru",
		SearchURL: func(s string) string { return "https://www.zarplata.ru/vacancies?text=" + url.QueryEscape(s) },
		List:      "[data-qa='vacancy-serp__vacancy'], [data-qa='serp-item']",
		Title:     "[data-qa='serp-item__title'], [data-qa='vacancy-serp__vacancy-title']",
		Company:   "[data-qa='vacancy-serp__vacancy-employer']",
		Salary:    "[data-qa='vacancy-serp__vacancy-compensation']",
	},
	"rabota_by": {
		Name:      "rabota.by",
		BaseURL:   "https://rabota.by",
		SearchURL: func(s string) string { return "https://rabota.by/search/vacancy?text=" + url.QueryEscape(s) },
		List:      "[data-qa='vacancy-serp__vacancy'], [data-qa='serp-item']",
		Title:     "[data-qa='serp-item__title'], [data-qa='vacancy-serp__vacancy-title']",
		Company:   "[data-qa='vacancy-serp__vacancy-employer']",
		Salary:    "[data-qa='vacancy-serp__vacancy-compensation']",
	},
	"work_ua": {
		Name:      "work.ua",
		BaseURL:   "https://www.work.ua",
		SearchURL: func(s string) string { return "https://www.work.ua/jobs-" + url.QueryEscape(s) + "/" },
		List:      ".job-link",
		Title:     "h2 a",
		Company:   ".strong-600",
	},
	"olx_ua": {
		Name:      "olx.ua",
		BaseURL:   "https://www.olx.ua",
		SearchURL: func(s string) string { return "https://www.olx.ua/uk/rabota/q-" + url.QueryEscape(s) + "/" },
		List:      "[data-cy='l-card'], .jobs-ad-card",
		Title:     "h4, h6",
		URLSel:    "a[href*='/d/']",
	},
	"praca_by": {
		Name:      "praca.by",
		BaseURL:   "https://praca.by",
		SearchURL: func(s string) string { return "https://praca.by/search/vacancies/?query=" + url.QueryEscape(s) },
		List:      ".vac-small",
		Title:     ".vac-small__title-link",
		Salary:    ".vac-small__salary",
	},
	"jobs_devby": {
		Name:      "jobs.devby.io",
		BaseURL:   "https://jobs.devby.io",
		SearchURL: func(s string) string { return "https://jobs.devby.io/?search=" + url.QueryEscape(s) },
		List:      ".vacancies-list-item",
		Title:     ".vacancies-list-item__position",
		URLSel:    "a[href*='/vacancies/']",
		Company:   ".vacancies-list-item__company",
		Salary:    ".vacancies-list-item__salary",
	},
	"gorodrabot_kz": {
		Name:      "gorodrabot.kz",
		BaseURL:   "https://gorodrabot.kz",
		SearchURL: func(s string) string { return "https://kazahstan.gorodrabot.kz/" + sourceSlug(s+" developer") },
		List:      ".vacancy.snippet",
		Title:     ".snippet__title-link",
		Company:   ".snippet__meta-item_company",
		Salary:    ".snippet__salary",
	},
	"belmeta": {
		Name:      "belmeta.com",
		BaseURL:   "https://belmeta.com",
		SearchURL: func(s string) string { return "https://belmeta.com/vacansii?q=" + url.QueryEscape(s) },
		List:      "article.job",
		Title:     "a.job-title",
		Company:   ".job-data.company",
		Salary:    ".job-data.salary",
		KeepQuery: true, // belmeta ссылается через /jobdesc?id=<n>
	},
	"enbek_kz": {
		Name:      "enbek.kz",
		BaseURL:   "https://enbek.kz",
		SearchURL: func(s string) string { return "https://enbek.kz/ru/search/vacancy?prof=" + url.QueryEscape(s) },
		List:      ".item-list",
		Title:     ".title .stretched, .title a",
		URLSel:    ".title .stretched, .title a",
		Company:   ".company",
		Salary:    ".price",
	},
	"golangprojects": {
		Name:      "golangprojects.com",
		BaseURL:   "https://www.golangprojects.com",
		SearchURL: func(s string) string { return "https://www.golangprojects.com/" },
		List:      "a[href*='/golang-go-job-']",
		Title:     "b",
		URLSel:    ":self", // карточка и есть ссылка <a>
	},
}

func sourceSlug(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, " ", "_")
	return url.PathEscape(s)
}

func NewCardParser(name string) (*CardConfig, error) {
	c, ok := CardSources[name]
	if !ok {
		return nil, fmt.Errorf("unknown card source: %s", name)
	}
	return c, nil
}

// Parse загружает страницу выдачи по стеку и извлекает вакансии.
func (c *CardConfig) Parse(stack string) ([]repository.Job, error) {
	html, err := helpers.FetchWithColly(c.SearchURL(stack))
	if err != nil {
		return nil, fmt.Errorf("fetch %s: %w", c.Name, err)
	}
	return ParseCards(html, c)
}

// ParseCards извлекает вакансии из HTML по конфигу (чистая функция).
func ParseCards(html string, c *CardConfig) ([]repository.Job, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil, err
	}

	urlSel := c.URLSel
	if urlSel == "" {
		urlSel = c.Title
	}
	urlAttr := c.URLAttr
	if urlAttr == "" {
		urlAttr = "href"
	}

	var jobs []repository.Job
	doc.Find(c.List).Each(func(_ int, card *goquery.Selection) {
		title := strings.TrimSpace(card.Find(c.Title).First().Text())
		if title == "" {
			return // не карточка вакансии — пропускаем
		}
		// URLSel ":self" — ссылка берётся из атрибута самого элемента карточки
		// (когда карточка и есть <a>, как на golangprojects).
		var href string
		if urlSel == ":self" {
			href, _ = card.Attr(urlAttr)
		} else {
			href, _ = card.Find(urlSel).First().Attr(urlAttr)
		}
		href = c.resolveURL(strings.TrimSpace(href))
		if href == "" {
			return
		}

		job := repository.Job{
			Source: c.Name,
			Title:  title,
			URL:    href,
		}
		if c.Company != "" {
			job.Company = strings.TrimSpace(card.Find(c.Company).First().Text())
		}
		if c.Salary != "" {
			min, max, cur := ParseHHSalary(card.Find(c.Salary).First().Text())
			job.Salary, job.SalaryMax, job.Currency = min, max, cur
		}
		jobs = append(jobs, job)
	})

	return jobs, nil
}

// resolveURL разворачивает относительную ссылку и срезает query-параметры.
func (c *CardConfig) resolveURL(href string) string {
	if href == "" {
		return ""
	}
	if strings.HasPrefix(href, "/") {
		href = c.BaseURL + href
	}
	if !c.KeepQuery {
		if i := strings.IndexByte(href, '?'); i > 0 {
			href = href[:i]
		}
	}
	return href
}
