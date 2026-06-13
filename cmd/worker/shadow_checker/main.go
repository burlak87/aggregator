package main

import (
	"context"
	"log"

	"aggregator/internal/repository"
	"aggregator/internal/service"
	"aggregator/pkg/config"
	"aggregator/pkg/db"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, using environment variables")
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	ctx := context.Background()
	pool, err := db.NewClientPostgres(ctx, 5, *cfg)
	if err != nil {
		log.Fatalf("connect postgres: %v", err)
	}
	defer pool.Close()

	worker := service.NewShadowWorker(repository.NewJobRepo(pool))
	if _, err := worker.Run(ctx); err != nil {
		log.Fatalf("shadow worker: %v", err)
	}
}
