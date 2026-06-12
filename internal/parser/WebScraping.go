package parser

import (
	"aggregator/internal/models"
	"strings"

	"aggregator/internal/helpers"
)

type WebScraping struct {
	url    string
	source string
}

func NewWebScrapingParser(source models.SourceConfig) *WebScraping {
	return &WebScraping{
		url:    source.URL,
		source: source.Name,
	}
}

func (w *WebScraping) Parse(source models.SourceConfig) ([]models.VacancyMap, error) {
	html, err := helpers.FetchWithColly(source.URL)
	if err != nil || strings.TrimSpace(html) == "" {
		html, err = helpers.FetchWithPlaywright(source.URL)
		if err != nil || strings.TrimSpace(html) == "" {
			return nil, err
		}
	}

	if source.ListSelector != "" {
		return helpers.ExtractListWithGoquery(html, source.ListSelector, source.Fields)
	}
	return helpers.ExtractWithGoquery(html, source.Fields)
}
