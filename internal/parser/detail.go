package parser

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"aggregator/internal/helpers"

	"github.com/PuerkitoBio/goquery"
)

// ErrUnsupportedDetailSource — у домена нет специализированного разборщика.
// FetchVacancyDetails в этом случае переходит на generic-извлечение.
var ErrUnsupportedDetailSource = errors.New("unsupported detail source")

// VacancyDetails — данные с детальной страницы вакансии.
type VacancyDetails struct {
	Description  string
	Requirements string
	Skills       []string
}

// FetchVacancyDetails скачивает и разбирает детальную страницу вакансии.
// Для известных доменов (hh.ru, career.habr.com) используется точный разборщик,
// для остальных — generic best-effort. При недоступной странице возвращает
// пустые поля и ошибку (без паники) — запись в БД остаётся нетронутой.
func FetchVacancyDetails(vacancyURL string) (VacancyDetails, error) {
	html, err := helpers.FetchWithColly(vacancyURL)
	if err != nil {
		return VacancyDetails{}, fmt.Errorf("fetch detail %s: %w", vacancyURL, err)
	}
	d, err := ParseVacancyDetails(vacancyURL, html)
	if errors.Is(err, ErrUnsupportedDetailSource) {
		return parseGenericDetails(html)
	}
	return d, err
}

// ParseVacancyDetails выбирает разборщик по домену вакансии.
func ParseVacancyDetails(vacancyURL, html string) (VacancyDetails, error) {
	switch {
	case strings.Contains(vacancyURL, "hh.ru"):
		return parseHHDetails(html)
	case strings.Contains(vacancyURL, "career.habr.com"):
		return parseHabrDetails(html)
	default:
		return VacancyDetails{}, fmt.Errorf("%w: %s", ErrUnsupportedDetailSource, vacancyURL)
	}
}

// minGenericDescLen — минимальная длина текста контейнера, чтобы считать его
// описанием (отсекаем меню/хлебные крошки).
const minGenericDescLen = 120

// genericContentSelectors — частые контейнеры описания вакансии.
var genericContentSelectors = []string{
	`[class*="vacancy-description"]`,
	`[class*="job-description"]`,
	`[class*="vacancy__description"]`,
	`[itemprop="description"]`,
	`[class*="description"]`,
	`article`,
	`main`,
}

var genericWSRe = regexp.MustCompile(`[ \t\x{00a0}\x{202f}]+`)
var genericNLRe = regexp.MustCompile(`\n{3,}`)

// parseGenericDetails — best-effort извлечение описания с произвольного сайта.
// Сначала пробует типовые контейнеры с осмысленным текстом, затем чистые
// meta-описания (og:description / description). Если ничего годного нет —
// возвращает пустой результат (мусор намеренно не тащим).
func parseGenericDetails(html string) (VacancyDetails, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return VacancyDetails{}, err
	}

	var d VacancyDetails

	for _, sel := range genericContentSelectors {
		text := collapseGenericSpaces(doc.Find(sel).First().Text())
		if len([]rune(text)) >= minGenericDescLen {
			d.Description = clampRunes(text, 4000)
			break
		}
	}

	if d.Description == "" {
		for _, sel := range []string{`meta[property="og:description"]`, `meta[name="description"]`} {
			if v, ok := doc.Find(sel).First().Attr("content"); ok {
				if v = strings.TrimSpace(v); len([]rune(v)) >= 40 {
					d.Description = v
					break
				}
			}
		}
	}

	d.Requirements = extractRequirements(d.Description)
	return d, nil
}

func collapseGenericSpaces(s string) string {
	s = genericWSRe.ReplaceAllString(s, " ")
	s = genericNLRe.ReplaceAllString(s, "\n\n")
	return strings.TrimSpace(s)
}

func clampRunes(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n])
	}
	return s
}

func parseHHDetails(html string) (VacancyDetails, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return VacancyDetails{}, err
	}

	var d VacancyDetails
	d.Description = strings.TrimSpace(doc.Find(`[data-qa="vacancy-description"]`).First().Text())

	doc.Find(`[data-qa="skills-element"]`).Each(func(_ int, s *goquery.Selection) {
		if skill := strings.TrimSpace(s.Text()); skill != "" {
			d.Skills = append(d.Skills, skill)
		}
	})

	d.Requirements = extractRequirements(d.Description)
	return d, nil
}

var habrSkillsBlockRe = regexp.MustCompile(`"skills":\[(.*?)\]`)
var habrSkillTitleRe = regexp.MustCompile(`"title":"([^"]+)"`)

func parseHabrDetails(html string) (VacancyDetails, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return VacancyDetails{}, err
	}

	var d VacancyDetails
	d.Description = strings.TrimSpace(doc.Find(`.vacancy-description__text`).First().Text())

	// Навыки рендерятся из встроенного JSON: "skills":[{"title":"...","href":"/vacancies/skills/..."}]
	if block := habrSkillsBlockRe.FindStringSubmatch(html); block != nil {
		seen := map[string]bool{}
		for _, m := range habrSkillTitleRe.FindAllStringSubmatch(block[1], -1) {
			skill := strings.TrimSpace(m[1])
			if skill != "" && !seen[skill] {
				seen[skill] = true
				d.Skills = append(d.Skills, skill)
			}
		}
	}

	d.Requirements = extractRequirements(d.Description)
	return d, nil
}

var requirementsHeaderRe = regexp.MustCompile(`(?i)(требования|ожидаем|мы ждём|мы ждем|qualifications|requirements)[:\s]`)

// extractRequirements выделяет блок требований из текста описания (best-effort):
// от заголовка «Требования…» до конца абзаца-секции.
func extractRequirements(description string) string {
	loc := requirementsHeaderRe.FindStringIndex(description)
	if loc == nil {
		return ""
	}

	rest := []rune(description[loc[0]:])
	if len(rest) > 1500 {
		rest = rest[:1500]
	}
	return strings.TrimSpace(string(rest))
}
