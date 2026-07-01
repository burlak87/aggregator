package helpers

import (
	"fmt"
	"strings"

	"aggregator/internal/models"

	"github.com/PuerkitoBio/goquery"
)

// ExtractWithGoquery извлекает поля одной вакансии с детальной страницы.
// Возвращает срез из одного VacancyMap со всеми заполненными полями.
func ExtractWithGoquery(html string, fields []models.FieldConfig) ([]models.VacancyMap, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil, err
	}

	result, err := extractFields(doc.Selection, fields)
	if err != nil {
		return nil, err
	}

	return []models.VacancyMap{result}, nil
}

// ExtractListWithGoquery извлекает вакансии со страницы-списка: итерирует по
// контейнерам карточек (listSelector) и собирает поля внутри каждой карточки.
// Карточки без обязательных полей пропускаются.
func ExtractListWithGoquery(html, listSelector string, fields []models.FieldConfig) ([]models.VacancyMap, error) {
	if listSelector == "" {
		return nil, fmt.Errorf("empty list selector")
	}

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil, err
	}

	var vacancies []models.VacancyMap
	doc.Find(listSelector).Each(func(_ int, card *goquery.Selection) {
		result, err := extractFields(card, fields)
		if err != nil {
			return // карточка без обязательного поля — пропускаем
		}
		vacancies = append(vacancies, result)
	})

	return vacancies, nil
}

// extractFields собирает значения полей внутри root в один VacancyMap.
func extractFields(root *goquery.Selection, fields []models.FieldConfig) (models.VacancyMap, error) {
	result := models.VacancyMap{Values: map[string]string{}}

	for _, field := range fields {
		value := ""
		for _, sel := range field.Selectors {
			s := root.Find(sel).First()
			if s.Length() == 0 {
				continue
			}

			if field.Attr != "" {
				if v, ok := s.Attr(field.Attr); ok {
					value = strings.TrimSpace(v)
				}
			} else {
				value = strings.TrimSpace(s.Text())
			}

			if value != "" {
				break
			}
		}

		if value == "" && field.Required {
			return models.VacancyMap{}, fmt.Errorf("required field not found: %s", field.Name)
		}

		result.Values[field.Name] = value
	}

	return result, nil
}
