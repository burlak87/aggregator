package models

type SourceConfig struct {
	Platform  string
	Name      string
	URL       string
	channelID string
	botToken  string
	apiKey    string
	Field     []FieldConfig
}
