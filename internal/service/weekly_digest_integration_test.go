package service

import (
	"context"
	"os"
	"testing"
	"time"

	"aggregator/internal/repository"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestWeeklyDigestRespectsOptOut(t *testing.T) {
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

	users := repository.NewUserRepo(pool)
	suffix := time.Now().Format("150405.000")
	subEmail := "weekly-sub-" + suffix + "@example.com"
	optOutEmail := "weekly-opt-" + suffix + "@example.com"

	var subID, optID string
	_ = pool.QueryRow(ctx, `INSERT INTO users (email,name,password_hash) VALUES ($1,'A','x') RETURNING id`, subEmail).Scan(&subID)
	_ = pool.QueryRow(ctx, `INSERT INTO users (email,name,password_hash) VALUES ($1,'B','x') RETURNING id`, optOutEmail).Scan(&optID)
	t.Cleanup(func() { _, _ = pool.Exec(ctx, `DELETE FROM users WHERE id IN ($1::uuid,$2::uuid)`, subID, optID) })

	// второй пользователь отписывается от weekly
	if err := users.UpdateNotificationSettings(ctx, optID, repository.NotificationSettings{
		WeeklyVacancies: false, StatusChange: true, FollowUp: true,
	}); err != nil {
		t.Fatalf("opt-out: %v", err)
	}

	subs, err := users.ListWeeklySubscribers(ctx)
	if err != nil {
		t.Fatalf("ListWeeklySubscribers: %v", err)
	}
	emails := map[string]bool{}
	for _, s := range subs {
		emails[s.Email] = true
	}
	if !emails[subEmail] {
		t.Error("подписчик должен быть в списке рассылки")
	}
	if emails[optOutEmail] {
		t.Error("отписавшийся не должен попадать в рассылку")
	}
}
