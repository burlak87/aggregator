package service

import "aggregator/internal/models"

func ConfigParserService() []models.SourceConfig {
	source := []models.SourceConfig{}
	source = append(source, models.SourceConfig{
		Platform:      "telegram_scraping",
		Name:          "sfdsf",
		URL:           "sfdsfd",
		HasDetailPage: true,
		Fields: []models.FieldConfig{
			{
				Name:      "title",
				Selectors: []string{".vacancy-title"},
				Required:  true,
			},
			{
				Name:      "salary",
				Selectors: []string{".salary"},
			},
			{
				Name:      "company",
				Selectors: []string{".vacancy-company"},
			},
			{
				Name:      "url",
				Selectors: []string{".vacancy-link"},
				Required:  true,
				Attr:      "href",
			},
		},
		DetailFields: []models.FieldConfig{
			{
				Name:      "description",
				Selectors: []string{".vacancy-description"},
				Required:  true,
			},
			{
				Name:      "requirements",
				Selectors: []string{".vacancy-requirements"},
			},
			{
				Name:      "contacts",
				Selectors: []string{".contacts"},
			},
		},
	})

	return source
}
