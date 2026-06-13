package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"aggregator/internal/handler"
	"aggregator/internal/repository"
	"aggregator/internal/service"
	"aggregator/pkg/config"
	"aggregator/pkg/db"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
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

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := db.NewClientPostgres(ctx, 5, *cfg)
	if err != nil {
		log.Fatalf("connect postgres: %v", err)
	}
	defer pool.Close()

	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery(), cors.New(corsConfig()))

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	authService := service.NewAuthService(repository.NewUserRepo(pool), jwtSecret())
	handler.NewAuthHandler(authService).RegisterRoutes(router)

	jobRepo := repository.NewJobRepo(pool)
	handler.NewVacancyHandler(jobRepo).RegisterRoutes(router)

	handler.NewApplicationHandler(repository.NewApplicationRepo(pool), authService).RegisterRoutes(router)

	srv := &http.Server{Addr: cfg.HTTPPort, Handler: router}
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
		log.Printf("shutdown: %v", err)
	}
	log.Println("server stopped")
}

func jwtSecret() string {
	if s := os.Getenv("JWT_SECRET"); s != "" {
		return s
	}
	log.Println("WARNING: JWT_SECRET is not set, using insecure development secret")
	return "dev-insecure-secret-change-me"
}

// corsConfig разрешает запросы с frontend origin (CORS_ORIGINS, через запятую).
func corsConfig() cors.Config {
	origins := os.Getenv("CORS_ORIGINS")
	if origins == "" {
		origins = "http://localhost:5173"
	}

	c := cors.DefaultConfig()
	c.AllowOrigins = strings.Split(origins, ",")
	c.AllowHeaders = append(c.AllowHeaders, "Authorization")
	c.AllowCredentials = true
	return c
}
