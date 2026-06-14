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
}

// CardSources — реестр конфигов СНГ-источников (CSS-парсинг статической выдачи).
var CardSources = map[string]*CardConfig{
	"habr": {
		Name:      "career.habr.com",
		BaseURL:   "https://career.habr.com",
		SearchURL: func(s string) string { return "https://career.habr.com/vacancies?q=" + url.QueryEscape(s) + "&type=all" },
		List:      ".vacancy-card",
		Title:     ".vacancy-card__title-link",
		Company:   ".vacancy-card__company a",
		Salary:    ".vacancy-card__salary",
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
		href, _ := card.Find(urlSel).First().Attr(urlAttr)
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
	if i := strings.IndexByte(href, '?'); i > 0 {
		href = href[:i]
	}
	return href
}
