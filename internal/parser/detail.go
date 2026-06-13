package parser

import (
	"fmt"
	"regexp"
	"strings"

	"aggregator/internal/helpers"

	"github.com/PuerkitoBio/goquery"
)

// VacancyDetails — данные с детальной страницы вакансии.
type VacancyDetails struct {
	Description  string
	Requirements string
	Skills       []string
}

// FetchVacancyDetails скачивает и разбирает детальную страницу вакансии.
// При недоступной странице возвращает пустые поля и ошибку (без паники) —
// запись в БД остаётся нетронутой.
func FetchVacancyDetails(vacancyURL string) (VacancyDetails, error) {
	html, err := helpers.FetchWithColly(vacancyURL)
	if err != nil {
		return VacancyDetails{}, fmt.Errorf("fetch detail %s: %w", vacancyURL, err)
	}
	return ParseVacancyDetails(vacancyURL, html)
}

// ParseVacancyDetails выбирает разборщик по домену вакансии.
func ParseVacancyDetails(vacancyURL, html string) (VacancyDetails, error) {
	switch {
	case strings.Contains(vacancyURL, "hh.ru"):
		return parseHHDetails(html)
	case strings.Contains(vacancyURL, "career.habr.com"):
		return parseHabrDetails(html)
	default:
		return VacancyDetails{}, fmt.Errorf("unsupported detail source: %s", vacancyURL)
	}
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
