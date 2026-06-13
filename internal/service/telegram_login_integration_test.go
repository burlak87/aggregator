package service

import (
	"context"
	"os"
	"testing"

	"aggregator/internal/repository"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestLoginTelegramCreatesAndLinks(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set, skipping integration test")
	}

	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)

	ctx := context.Background()
	const botToken = "123456:integration-bot"
	const tgID int64 = 424242
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM users WHERE telegram_id = $1`, tgID)
	})

	auth := NewAuthService(repository.NewUserRepo(pool), "secret", botToken)

	data := TelegramAuthData{ID: "424242", FirstName: "Telegram", Username: "tg_user", AuthDate: "1700000000"}
	data.Hash = signTelegram(data, botToken)

	// первый вход — создаёт пользователя
	tokens, err := auth.LoginTelegram(ctx, data)
	if err != nil {
		t.Fatalf("LoginTelegram (create): %v", err)
	}
	if tokens.AccessToken == "" || tokens.RefreshToken == "" {
		t.Fatal("ожидали пару токенов")
	}

	// telegram_id сохранён
	var count int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE telegram_id = $1`, tgID).Scan(&count); err != nil {
		t.Fatalf("count: %v", err)
	}
	if count != 1 {
		t.Fatalf("ожидали 1 пользователя с telegram_id, got %d", count)
	}

	// повторный вход — привязка к тому же аккаунту, без дубля
	if _, err := auth.LoginTelegram(ctx, data); err != nil {
		t.Fatalf("LoginTelegram (link): %v", err)
	}
	_ = pool.QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE telegram_id = $1`, tgID).Scan(&count)
	if count != 1 {
		t.Errorf("повторный вход не должен создавать дубль, got %d", count)
	}

	// подделанная подпись -> ошибка
	forged := data
	forged.Hash = "deadbeef"
	if _, err := auth.LoginTelegram(ctx, forged); err == nil {
		t.Error("подделанная подпись должна возвращать ошибку")
	}
}
