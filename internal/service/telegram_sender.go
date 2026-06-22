package service

import (
	"context"
	"fmt"
	"strconv"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

// tgAPI — минимальный интерфейс Telegram Bot API, нужный для отправки
// уведомлений. Позволяет подменять реальный клиент моком в тестах.
type tgAPI interface {
	SendMessage(ctx context.Context, params *bot.SendMessageParams) (*models.Message, error)
}

// TelegramSender отправляет уведомления в Telegram-чат (реализует Sender).
// Notification.To трактуется как telegram chat_id (числовая строка).
type TelegramSender struct {
	api tgAPI
}

// NewTelegramSender создаёт sender поверх Bot API с заданным токеном.
// Бот создаётся без запуска long-polling — используется только для отправки.
func NewTelegramSender(token string) (*TelegramSender, error) {
	api, err := bot.New(token)
	if err != nil {
		return nil, err
	}
	return &TelegramSender{api: api}, nil
}

func (s *TelegramSender) Send(n Notification) error {
	chatID, err := strconv.ParseInt(n.To, 10, 64)
	if err != nil {
		return fmt.Errorf("telegram sender: invalid chat id %q: %w", n.To, err)
	}

	text := n.Body
	if n.Subject != "" {
		text = "*" + n.Subject + "*\n\n" + n.Body
	}

	_, err = s.api.SendMessage(context.Background(), &bot.SendMessageParams{
		ChatID:    chatID,
		Text:      text,
		ParseMode: models.ParseModeMarkdown,
	})
	return err
}
