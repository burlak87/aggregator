package parser

import (
	"aggregator/internal/models"
	"fmt"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/gocolly/colly"
)

type TelegramWebScraping struct {
	url    string
	source string
}

func NewTelegramWebScraping(source models.SourceConfig) *TelegramWebScraping {
	return &TelegramWebScraping{
		url:    source.URL,
		source: source.Name,
	}
}

func (w *TelegramWebScraping) Parse(source models.SourceConfig) (*models.Vacancy, error) {
	html, err := w.fetchWithColly(source.URL)

	if err != nil || strings.TrimSpace(html) == "" {
		return nil, err
	}

	vacancy, err := w.ExtractWithGoquery(html, source.Field)
	if err != nil {
		return nil, err
	}

	return vacancy, nil
}

func (w *TelegramWebScraping) fetchWithColly(url string) (string, error) {
	var html string
	c := colly.NewCollector()

	c.OnRequest(func(r *colly.Request) {
		fmt.Printf("Visiting %s\n", r.URL)
	})
	c.OnResponse(func(r *colly.Response) {
		html = string(r.Body)
	})

	err := c.Visit(url)
	if err != nil {
		return "", err
	}

	c.Wait()
	return html, nil
}

func (w *TelegramWebScraping) ExtractWithGoquery(html string, fields []models.FieldConfig) (*models.Vacancy, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil, err
	}

	result := &models.Vacancy{Values: map[string]string{}}

	for _, field := range fields {
		value := ""
		for _, sel := range field.Selectors {
			s := doc.Find(string(sel)).First()
			if s.Length() == 0 {
				continue
			}

			if field.Attr != "" {
				v, ok := s.Attr(field.Attr)
				if ok {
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
			return nil, fmt.Errorf("required field not found: %s", field.Name)
		}

		result.Values[field.Name] = value
	}

	return result, nil
}
