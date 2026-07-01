package cmd

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	"aggregator/internal/router"
	"aggregator/pkg/config"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

// RunServer поднимает HTTP-сервер на cfg.HTTPPort и корректно останавливает
// его при отмене контекста.
func RunServer(ctx context.Context, cfg *config.Config, pool *pgxpool.Pool, rdb *redis.Client) error {
	engine := router.New(router.Deps{
		Pool:      pool,
		Redis:     rdb,
		JWTSecret: jwtSecret(),
		BotToken:  cfg.TelegramBotToken,
		Config:    cfg,
	})

	srv := &http.Server{Addr: cfg.HTTPPort, Handler: engine}

	go func() {
		log.Printf("listening on %s", cfg.HTTPPort)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("http server: %v", err)
		}
	}()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("server shutdown: %v", err)
		return err
	}
	log.Println("server stopped")
	return nil
}

func jwtSecret() string {
	if s := os.Getenv("JWT_SECRET"); s != "" {
		return s
	}
	log.Println("WARNING: JWT_SECRET is not set, using insecure development secret")
	return "dev-insecure-secret-change-me"
}
