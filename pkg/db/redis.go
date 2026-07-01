package db

import (
	"context"
	"time"

	"aggregator/pkg/config"

	"github.com/redis/go-redis/v9"
)

// NewClientRedis создаёт и проверяет (PING) подключение к Redis.
func NewClientRedis(ctx context.Context, cfg config.Config) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := client.Ping(pingCtx).Err(); err != nil {
		return nil, err
	}
	return client, nil
}
