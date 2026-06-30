package service

import (
	"context"
	"os"
	"testing"
	"time"

	"aggregator/internal/repository"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func redisAddr() string {
	if a := os.Getenv("TEST_REDIS_ADDR"); a != "" {
		return a
	}
	return "localhost:6379"
}

func TestRedisLockMutualExclusion(t *testing.T) {
	if os.Getenv("TEST_DATABASE_URL") == "" {
		t.Skip("integration env not set")
	}
	rdb := redis.NewClient(&redis.Options{Addr: redisAddr()})
	ctx := context.Background()
	if err := rdb.Ping(ctx).Err(); err != nil {
		t.Skipf("redis недоступен: %v", err)
	}
	t.Cleanup(func() { _ = rdb.Close() })

	lock := NewRedisLock(rdb)
	key := "test:lock:" + time.Now().Format("150405.000")

	acquired, release := lock.TryLock(ctx, key, 10*time.Second)
	if !acquired {
		t.Fatal("первый TryLock должен захватить лок")
	}

	// второй захват того же ключа должен провалиться
	acquired2, _ := lock.TryLock(ctx, key, 10*time.Second)
	if acquired2 {
		t.Error("второй TryLock не должен захватить занятый лок")
	}

	release()

	// после release лок снова доступен
	acquired3, release3 := lock.TryLock(ctx, key, 10*time.Second)
	if !acquired3 {
		t.Error("после release лок должен снова захватываться")
	}
	release3()
}

func TestAggregatorWorkerRunOnce(t *testing.T) {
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
	jobRepo := repository.NewJobRepo(pool)
	sourceRepo := repository.NewSourceRepo(pool)

	// тестовые источники: hh.ru-подобный и telegram
	const hhName = "agg-test-hh"
	const tgName = "agg-test-tg"
	hhID, _ := sourceRepo.Ensure(ctx, hhName, "https://hh.ru", "website", "cis")
	tgID, _ := sourceRepo.Ensure(ctx, tgName, "https://t.me/"+tgName, "telegram", "cis")
	t.Cleanup(func() {
		_ = jobRepo.DeleteBySource(ctx, hhName)
		_ = jobRepo.DeleteBySource(ctx, tgName)
		_, _ = pool.Exec(ctx, `DELETE FROM sources WHERE name IN ($1,$2)`, hhName, tgName)
	})

	worker := NewAggregatorWorker(jobRepo, sourceRepo, nil, []string{"golang"})
	// подменяем источник hh на тестовое имя и инъектируем фейковые парсеры (без сети)
	worker.DetailFetch = nil // тест проверяет parse+save+last_parsed_at, не сетевое обогащение
	worker.HHSourceName = hhName
	worker.HHParse = func(context.Context, string) ([]repository.Job, error) {
		return []repository.Job{{Title: "Go Dev", URL: "https://hh.ru/vacancy/agg-1"}}, nil
	}
	worker.TGParse = func(channel string) ([]repository.Job, error) {
		return []repository.Job{{Source: channel, Title: "TG Vacancy", URL: "https://t.me/" + channel + "/1"}}, nil
	}

	total, err := worker.RunOnce(ctx)
	if err != nil {
		t.Fatalf("RunOnce: %v", err)
	}
	if total < 2 {
		t.Errorf("ожидали минимум 2 сохранённые вакансии (hh+tg), got %d", total)
	}

	// last_parsed_at обновлён для обоих
	for _, id := range []string{hhID, tgID} {
		s, _ := sourceRepo.GetByID(ctx, id)
		if s == nil || s.LastParsedAt == nil {
			t.Errorf("last_parsed_at не обновлён для %s", id)
		}
	}
}
