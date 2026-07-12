package cmd

import (
	"context"
	"log"

	"aggregator/internal/bot"
	"aggregator/internal/repository"
	"aggregator/pkg/config"

	"github.com/jackc/pgx/v5/pgxpool"
)

// RunBot запускает Telegram-бота (поиск вакансий, команды) до отмены контекста.
func RunBot(ctx context.Context, cfg *config.Config, pool *pgxpool.Pool) error {
	if cfg.TelegramBotToken == "" {
		log.Println("bot: TELEGRAM_BOT_TOKEN не задан, бот не запущен")
		<-ctx.Done()
		return nil
	}

	b, err := bot.New(cfg.TelegramBotToken, repository.NewJobRepo(pool), repository.NewUserRepo(pool), repository.NewSavedSearchRepo(pool))
	if err != nil {
		log.Printf("bot: init error: %v", err)
		<-ctx.Done()
		return err
	}

	b.Start(ctx) // блокируется до ctx.Done()
	return nil
}
