package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"time"

	"aggregator/internal/provider"
	"aggregator/pkg/config"

	"github.com/joho/godotenv"
)

func main() {
	prompt := flag.String("prompt", "Назови три популярных языка для backend-разработки одним предложением.", "запрос к модели")
	flag.Parse()

	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, using environment variables")
	}
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	client := provider.NewAIClient(provider.AIConfig{
		GeminiAPIKey: cfg.GeminiAPIKey,
		GroqAPIKey:   cfg.GroqAPIKey,
		ProxyURL:     cfg.ProxyURL,
	})
	if !client.Configured() {
		log.Fatal("AI не настроен: задайте GROQ_API_KEY и/или GEMINI_API_KEY")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	out, err := client.Generate(ctx, "Ты — лаконичный помощник.", *prompt)
	if err != nil {
		log.Fatalf("generate: %v", err)
	}
	fmt.Println("=== Ответ модели ===")
	fmt.Println(out)
}
