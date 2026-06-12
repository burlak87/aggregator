package models

import "time"

// Source — источник парсинга (таблица sources).
type Source struct {
	ID           string     `json:"id"`
	Name         string     `json:"name"`
	URL          string     `json:"url"`
	Type         string     `json:"type"`   // website | telegram
	Market       string     `json:"market"` // cis | global
	IsActive     bool       `json:"is_active"`
	LastParsedAt *time.Time `json:"last_parsed_at"`
}

type SourceConfig struct {
	Platform      string
	Name          string
	URL           string
	ChannelID     string
	BotToken      string
	APIKey        string
	HasDetailPage bool
	// ListSelector — CSS-селектор контейнера карточки вакансии на странице-списке.
	// Если задан, парсер извлекает все карточки; иначе страница считается детальной.
	ListSelector string
	Fields       []FieldConfig
	DetailFields []FieldConfig
}
