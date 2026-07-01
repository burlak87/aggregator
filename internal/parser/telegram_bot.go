package parser

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"aggregator/internal/models"

	tgmodels "github.com/go-telegram/bot/models"
)

// TelegramBotParser читает сообщения каналов через Bot API (getUpdates).
// Применяется для закрытых каналов, где бот добавлен администратором и
// получает channel_post-апдейты. Активируется для source.Platform == "telegram_bot".
//
// Библиотека go-telegram/bot не экспонирует getUpdates вне long-polling,
// поэтому запрос к Bot API выполняется напрямую по HTTP.
type TelegramBotParser struct {
	token   string
	apiBase string
	client  *http.Client
}

func NewTelegramBotParser(source models.SourceConfig) *TelegramBotParser {
	return &TelegramBotParser{
		token:   source.BotToken,
		apiBase: "https://api.telegram.org",
		client:  &http.Client{Timeout: 30 * time.Second},
	}
}

type getUpdatesResponse struct {
	OK          bool               `json:"ok"`
	Description string             `json:"description"`
	Result      []*tgmodels.Update `json:"result"`
}

// Parse запрашивает буферизованные апдейты бота и извлекает из сообщений вакансии.
func (p *TelegramBotParser) Parse(source models.SourceConfig) ([]models.VacancyMap, error) {
	token := source.BotToken
	if token == "" {
		token = p.token
	}
	if token == "" {
		return nil, fmt.Errorf("telegram_bot: BotToken не задан для источника %q", source.Name)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	url := fmt.Sprintf("%s/bot%s/getUpdates", p.apiBase, token)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("telegram_bot: build request: %w", err)
	}

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("telegram_bot: getUpdates: %w", err)
	}
	defer resp.Body.Close()

	var data getUpdatesResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("telegram_bot: decode: %w", err)
	}
	if !data.OK {
		return nil, fmt.Errorf("telegram_bot: api error: %s", data.Description)
	}

	return ExtractTelegramBotVacancies(data.Result), nil
}

// ExtractTelegramBotVacancies превращает апдейты в карты полей вакансий.
// Берёт текст из channel_post/message: title = первая строка, url = ссылка
// на сообщение, published_at = дата сообщения.
func ExtractTelegramBotVacancies(updates []*tgmodels.Update) []models.VacancyMap {
	var out []models.VacancyMap
	for _, u := range updates {
		msg := u.ChannelPost
		if msg == nil {
			msg = u.Message
		}
		if msg == nil {
			continue
		}

		text := msg.Text
		if text == "" {
			text = msg.Caption
		}
		title := firstLine(text)
		if title == "" {
			continue
		}

		url := messageURL(msg)
		if url == "" {
			continue
		}

		vm := models.VacancyMap{Values: map[string]string{
			"title":        truncate(title, 250),
			"url":          url,
			"description":  text,
			"published_at": messageTime(msg).Format(time.RFC3339),
		}}
		out = append(out, vm)
	}
	return out
}

// messageURL строит постоянную ссылку на сообщение канала:
// https://t.me/<username>/<message_id>. Для приватных каналов без username
// ссылка недоступна — сообщение пропускается.
func messageURL(msg *tgmodels.Message) string {
	if msg.Chat.Username == "" {
		return ""
	}
	return fmt.Sprintf("https://t.me/%s/%d", strings.TrimPrefix(msg.Chat.Username, "@"), msg.ID)
}

func messageTime(msg *tgmodels.Message) time.Time {
	if msg.Date == 0 {
		return time.Time{}
	}
	return time.Unix(int64(msg.Date), 0).UTC()
}
