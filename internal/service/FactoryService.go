package service

import (
	"aggregator/internal/models"
	"aggregator/internal/parser"
)

type Parser interface {
	Parse(source models.SourceConfig) ([]models.VacancyMap, error)
}

func FactoryService(source models.SourceConfig) Parser {
	switch source.Platform {
	// case "telegram_bot":
	// 	return parser.NewTelegremParser(source)
	case "telegram_scraping":
		return parser.NewTelegramWebScraping(source)
	case "web_scraping":
		return parser.NewWebScrapingParser(source)
	case "vacancy_rss":
		return parser.NewRSSParser(source)
	default:
		return nil
	}
}
