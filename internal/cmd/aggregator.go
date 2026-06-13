package cmd

import (
	"context"
	"log"

	"aggregator/internal/repository"
	"aggregator/internal/service"
	"aggregator/pkg/config"

	"github.com/jackc/pgx/v5/pgxpool"
)

// RunAggregator запускает фоновый парсинг источников по расписанию
// (cfg.ParseInterval) до отмены контекста.
func RunAggregator(ctx context.Context, cfg *config.Config, pool *pgxpool.Pool) error {
	timer := service.NewTimerService(repository.NewJobRepo(pool))
	log.Printf("aggregator: started, interval=%s", cfg.ParseInterval)
	timer.Run(ctx, cfg.ParseInterval)
	log.Println("aggregator stopped")
	return nil
}
