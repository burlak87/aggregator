package parser

import (
	"aggregator/internal/helpers"
	"aggregator/internal/models"
	"strings"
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

func (t *TelegramWebScraping) Parse(source models.SourceConfig) ([]models.VacancyMap, error) {
	html, err := helpers.FetchWithColly(source.URL)
	if err != nil || strings.TrimSpace(html) == "" {
		return nil, err
	}

	if source.ListSelector != "" {
		return helpers.ExtractListWithGoquery(html, source.ListSelector, source.Fields)
	}
	return helpers.ExtractWithGoquery(html, source.Fields)
}
