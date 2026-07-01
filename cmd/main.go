package main

import (
	"context"
	"log"
	"os/signal"
	"sync"
	"syscall"

	"aggregator/internal/cmd"
	"aggregator/pkg/config"
	"aggregator/pkg/db"

	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, using environment variables")
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := db.NewClientPostgres(ctx, 5, *cfg)
	if err != nil {
		log.Fatalf("connect postgres: %v", err)
	}
	defer pool.Close()

	// Redis опционален на старте: предупреждаем, но не падаем.
	// rdb используется агрегатором как мьютекс против параллельного парсинга.
	var rdb *redis.Client
	if client, err := db.NewClientRedis(ctx, *cfg); err != nil {
		log.Printf("WARNING: redis unavailable: %v", err)
	} else {
		rdb = client
		defer rdb.Close()
		log.Println("redis connected")
	}

	var wg sync.WaitGroup
	run := func(name string, fn func() error) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := fn(); err != nil {
				log.Printf("%s exited with error: %v", name, err)
			}
		}()
	}

	run("server", func() error { return cmd.RunServer(ctx, cfg, pool, rdb) })
	run("aggregator", func() error { return cmd.RunAggregator(ctx, cfg, pool, rdb) })
	run("workers", func() error { return cmd.RunWorkers(ctx, cfg, pool, rdb) })
	run("bot", func() error { return cmd.RunBot(ctx, cfg, pool) })

	<-ctx.Done()
	log.Println("shutdown signal received, stopping...")
	wg.Wait()
	log.Println("all components stopped")
}
