package cmd

import (
	"context"
	"log"
	"os"
	"strings"

	"aggregator/internal/repository"
	"aggregator/internal/service"
	"aggregator/pkg/config"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

// RunAggregator запускает фоновый парсинг активных источников по расписанию
// (cfg.ParseInterval) до отмены контекста. Redis (если задан) используется
// как мьютекс против параллельных запусков.
func RunAggregator(ctx context.Context, cfg *config.Config, pool *pgxpool.Pool, rdb *redis.Client) error {
	worker := service.NewAggregatorWorker(
		repository.NewJobRepo(pool),
		repository.NewSourceRepo(pool),
		rdb,
		parseStacks(),
	)
	log.Printf("aggregator: started, interval=%s, stacks=%v", cfg.ParseInterval, parseStacks())
	worker.RunScheduled(ctx, cfg.ParseInterval)
	log.Println("aggregator stopped")
	return nil
}

// parseStacks читает список стеков для парсинга hh.ru из PARSE_STACKS.
func parseStacks() []string {
	raw := os.Getenv("PARSE_STACKS")
	if raw == "" {
		raw = "golang"
	}
	parts := strings.Split(raw, ",")
	stacks := make([]string, 0, len(parts))
	for _, p := range parts {
		if s := strings.TrimSpace(p); s != "" {
			stacks = append(stacks, s)
		}
	}
	return stacks
}
