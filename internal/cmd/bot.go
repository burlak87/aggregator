package cmd

import (
	"context"
	"log"

	"aggregator/pkg/config"
)

// RunBot — заглушка Telegram-бота. Полноценная реализация — TASK-022.
// Блокируется до отмены контекста, чтобы участвовать в graceful shutdown.
func RunBot(ctx context.Context, cfg *config.Config) error {
	if cfg.TelegramBotToken == "" {
		log.Println("bot: TELEGRAM_BOT_TOKEN не задан, бот не запущен")
		<-ctx.Done()
		return nil
	}

	log.Println("bot: запущен (заглушка)")
	<-ctx.Done()
	log.Println("bot stopped")
	return nil
}
