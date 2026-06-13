package parser

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"aggregator/internal/helpers"
	"aggregator/internal/repository"

	"github.com/PuerkitoBio/goquery"
)

// HHParser — парсер поисковой выдачи hh.ru.
type HHParser struct {
	BaseURL  string
	MaxPages int
	MinDelay time.Duration
	MaxDelay time.Duration
}

func NewHHParser() *HHParser {
	return &HHParser{
		BaseURL:  "https://hh.ru",
		MaxPages: 40,
		MinDelay: 1 * time.Second,
		MaxDelay: 3 * time.Second,
	}
}

// RandomUserAgent / RandomDelay — тонкие обёртки над общим пулом в helpers
// (ротация User-Agent и задержки реализованы централизованно, TASK-046).
func RandomUserAgent() string { return helpers.RandomUserAgent() }

func RandomDelay(min, max time.Duration) time.Duration { return helpers.RandomDelay(min, max) }

// Parse обходит все страницы поисковой выдачи hh.ru по запросу stack.
func (p *HHParser) Parse(ctx context.Context, stack string) ([]repository.Job, error) {
	var all []repository.Job

	for page := 0; page < p.MaxPages; page++ {
		select {
		case <-ctx.Done():
			return all, ctx.Err()
		default:
		}

		if page > 0 {
			time.Sleep(RandomDelay(p.MinDelay, p.MaxDelay))
		}

		pageURL := fmt.Sprintf("%s/search/vacancy?text=%s&page=%d",
			p.BaseURL, url.QueryEscape(stack), page)

		html, err := helpers.FetchWithColly(pageURL)
		if err != nil {
			if page == 0 {
				return nil, fmt.Errorf("fetch hh page 0: %w", err)
			}
			log.Printf("hh: fetch page %d failed, stopping: %v", page, err)
			break
		}

		jobs, err := ParseHHSearchPage(html, p.BaseURL)
		if err != nil {
			return all, err
		}
		if len(jobs) == 0 {
			break // выдача закончилась
		}

		log.Printf("hh: page %d — %d vacancies", page, len(jobs))
		all = append(all, jobs...)
	}

	return all, nil
}

// ParseHHSearchPage извлекает вакансии из HTML поисковой выдачи hh.ru.
func ParseHHSearchPage(html, baseURL string) ([]repository.Job, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil, err
	}

	var jobs []repository.Job
	doc.Find(`[data-qa~="vacancy-serp__vacancy"]`).Each(func(_ int, card *goquery.Selection) {
		titleEl := card.Find(`a[data-qa~="serp-item__title"]`).First()
		title := strings.TrimSpace(titleEl.Text())
		href, _ := titleEl.Attr("href")
		if title == "" || href == "" {
			return
		}

		vacancyURL := normalizeHHURL(href, baseURL)
		// рекламные карточки ведут на adsrv.hh.ru — реальный адрес вакансии недоступен
		if !strings.Contains(vacancyURL, "/vacancy/") {
			return
		}

		min, max, currency := ParseHHSalary(card.Text())

		jobs = append(jobs, repository.Job{
			Title:     title,
			Company:   strings.TrimSpace(card.Find(`[data-qa~="vacancy-serp__vacancy-employer"]`).First().Text()),
			Location:  strings.TrimSpace(card.Find(`[data-qa~="vacancy-serp__vacancy-address"]`).First().Text()),
			URL:       vacancyURL,
			Salary:    min,
			SalaryMax: max,
			Currency:  currency,
		})
	})

	return jobs, nil
}

// normalizeHHURL приводит ссылку вакансии к канонической форме без query-параметров.
func normalizeHHURL(href, baseURL string) string {
	if strings.HasPrefix(href, "/") {
		href = baseURL + href
	}
	if i := strings.IndexByte(href, '?'); i > 0 {
		href = href[:i]
	}
	return href
}

var hhSalaryRe = regexp.MustCompile(`(от|до)?\s*(\d[\d ]*)(?:\s*(?:[–—-]|до)\s*(\d[\d ]*))?\s*(₽|\$|€|₸|сом|Br|руб)`)

var currencyNames = map[string]string{
	"₽": "RUR", "руб": "RUR", "$": "USD", "€": "EUR", "₸": "KZT", "Br": "BYR", "сом": "KGS",
}

// ParseHHSalary извлекает вилку зарплаты из текста карточки.
// Понимает форматы: «150 000 – 200 000 ₽», «от 150 000 ₽», «до 90 000 ₽».
func ParseHHSalary(text string) (min, max int, currency string) {
	// нормализуем неразрывные и узкие пробелы
	text = strings.NewReplacer(" ", " ", " ", " ", " ", " ").Replace(text)

	m := hhSalaryRe.FindStringSubmatch(text)
	if m == nil {
		return 0, 0, ""
	}

	first := parseSpacedInt(m[2])
	second := parseSpacedInt(m[3])
	currency = currencyNames[m[4]]

	switch {
	case second > 0:
		return first, second, currency
	case m[1] == "до":
		return 0, first, currency
	default: // «от X» либо просто число
		return first, 0, currency
	}
}

func parseSpacedInt(s string) int {
	n, _ := strconv.Atoi(strings.ReplaceAll(strings.TrimSpace(s), " ", ""))
	return n
}
