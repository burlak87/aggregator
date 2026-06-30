package parser

import (
	"fmt"
	"strings"

	"aggregator/internal/helpers"
	"aggregator/internal/models"
)

type DetailParser struct {
	source string
}

func NewDetailParser(source models.SourceConfig) *DetailParser {
	return &DetailParser{source: source.Name}
}

func (d *DetailParser) DetailParse(source models.SourceConfig, detailURL string) ([]models.VacancyMap, error) {
	if strings.TrimSpace(detailURL) == "" {
		return nil, fmt.Errorf("empty detail url")
	}

	html, err := helpers.FetchWithColly(detailURL)
	if err != nil || strings.TrimSpace(html) == "" {
		html, err = helpers.FetchWithPlaywright(detailURL)
		if err != nil || strings.TrimSpace(html) == "" {
			return nil, err
		}
	}

	return helpers.ExtractWithGoquery(html, source.DetailFields)
}
