package service

import "aggregator/internal/models"

func ConfigParserService() {
	source := []models.SourceConfig{}
	source = append(source, models.SourceConfig{
		Platform: "telegram_scraping",
		Name:     "sfdsf",
		URL:      "sfdsfd",
		Field: []models.FieldConfig{
			{
				Name:      "title",
				Selectors: ".vacancy-title",
				Required:  true,
			},
			{
				Name:      "salary",
				Selectors: ".salary",
			},
			{
				Name:      "company",
				Selectors: ".vacancy-company",
			},
			{
				Name:      "url",
				Selectors: ".vacancy-link",
				Attr:      "href",
			},
		},
	})

	for i := 0; i < len(source); i++ {
		parser := FactoryService(source[i])
		if parser == nil {
			continue
		}
	}
}
