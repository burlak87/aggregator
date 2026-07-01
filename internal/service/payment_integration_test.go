package service

import (
	"context"
	"os"
	"testing"
	"time"

	"aggregator/internal/repository"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestPaymentWebhookGrantsPremium(t *testing.T) {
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

	// Пользователь (триггер создаёт ему free-подписку).
	var userID string
	if err := pool.QueryRow(ctx, `INSERT INTO users (name) VALUES ('pay-test') RETURNING id`).Scan(&userID); err != nil {
		t.Fatalf("insert user: %v", err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(ctx, `DELETE FROM users WHERE id=$1`, userID) })

	subs := repository.NewSubscriptionRepo(pool)
	if plan, _ := subs.EffectivePlan(ctx, userID); plan != repository.PlanFree {
		t.Fatalf("ожидали free до оплаты, получили %s", plan)
	}

	s := NewPaymentService(testYooCfg(), subs)
	raw := []byte(`{"event":"payment.succeeded","object":{"id":"pay-xyz","status":"succeeded","metadata":{"user_id":"` + userID + `","plan":"premium"}}}`)
	updated, err := s.HandleWebhook(ctx, raw)
	if err != nil {
		t.Fatalf("HandleWebhook: %v", err)
	}
	if !updated {
		t.Fatal("план должен был обновиться")
	}

	if plan, _ := subs.EffectivePlan(ctx, userID); plan != repository.PlanPremium {
		t.Fatalf("ожидали premium после оплаты, получили %s", plan)
	}

	// expires_at в будущем.
	var expires *time.Time
	_ = pool.QueryRow(ctx, `SELECT expires_at FROM subscriptions WHERE user_id=$1`, userID).Scan(&expires)
	if expires == nil || expires.Before(time.Now()) {
		t.Fatalf("expires_at должен быть в будущем: %v", expires)
	}
}
