package service

import (
	"context"
	"os"
	"testing"
	"time"

	"aggregator/internal/repository"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestLoginOAuthCreatesAndLinks(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)
	ctx := context.Background()

	email := "oauth-" + time.Now().Format("150405.000") + "@example.com"
	t.Cleanup(func() { _, _ = pool.Exec(ctx, `DELETE FROM users WHERE email=$1`, email) })

	auth := NewAuthService(repository.NewUserRepo(pool), "secret", "")

	// первый вход через Google — создаёт аккаунт
	tokens, err := auth.LoginOAuth(ctx, OAuthProfile{Email: email, Name: "Ivan", Avatar: "http://a/1.png", Provider: "google"})
	if err != nil {
		t.Fatalf("LoginOAuth (create): %v", err)
	}
	if tokens.AccessToken == "" {
		t.Fatal("ожидали токены")
	}

	var id1, provider, avatar string
	if err := pool.QueryRow(ctx, `SELECT id, auth_provider, avatar FROM users WHERE email=$1`, email).Scan(&id1, &provider, &avatar); err != nil {
		t.Fatalf("query: %v", err)
	}
	if provider != "google" || avatar != "http://a/1.png" {
		t.Errorf("auth_provider/avatar не заполнены: %s / %s", provider, avatar)
	}

	// повторный вход через тот же email (другой провайдер) — объединение, без дубля
	if _, err := auth.LoginOAuth(ctx, OAuthProfile{Email: email, Name: "Ivan", Avatar: "http://a/2.png", Provider: "github"}); err != nil {
		t.Fatalf("LoginOAuth (link): %v", err)
	}
	var count int
	_ = pool.QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE email=$1`, email).Scan(&count)
	if count != 1 {
		t.Errorf("объединение по email не сработало, дублей: %d", count)
	}
	var id2 string
	_ = pool.QueryRow(ctx, `SELECT id FROM users WHERE email=$1`, email).Scan(&id2)
	if id1 != id2 {
		t.Error("id не должен меняться при объединении")
	}
}
