package main

import (
	"context"
	"flag"
	"log"
	"time"

	"aggregator/internal/parser"
	"aggregator/internal/repository"
	"aggregator/pkg/config"
	"aggregator/pkg/db"

	"github.com/joho/godotenv"
)

func main() {
	source := flag.String("source", "hh", "источник парсинга (hh)")
	stack := flag.String("stack", "golang", "поисковый запрос (стек)")
	pages := flag.Int("pages", 0, "максимум страниц выдачи (0 — по умолчанию парсера)")
	flag.Parse()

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

	jobRepo := repository.NewJobRepo(pool)
	sourceRepo := repository.NewSourceRepo(pool)

	switch *source {
	case "hh":
		runHH(ctx, jobRepo, sourceRepo, *stack, *pages)
	default:
		log.Fatalf("unknown source: %s", *source)
	}
}

func runHH(ctx context.Context, jobRepo *repository.JobRepo, sourceRepo *repository.SourceRepo, stack string, pages int) {
	const sourceName = "hh.ru"

	p := parser.NewHHParser()
	if pages > 0 {
		p.MaxPages = pages
	}

	log.Printf("parsing %s, stack=%q, max pages=%d", sourceName, stack, p.MaxPages)
	jobs, err := p.Parse(ctx, stack)
	if err != nil {
		log.Fatalf("parse: %v", err)
	}

	for i := range jobs {
		jobs[i].Source = sourceName
		jobs[i].Metadata = map[string]string{"stack": stack}
	}

	if err := jobRepo.BatchInsert(ctx, jobs); err != nil {
		log.Fatalf("save vacancies: %v", err)
	}

	if src, err := sourceRepo.GetByName(ctx, sourceName); err == nil && src != nil {
		if err := sourceRepo.UpdateLastParsedAt(ctx, src.ID, time.Now()); err != nil {
			log.Printf("update last_parsed_at: %v", err)
		}
	}

	log.Printf("done: %d vacancies parsed and saved (duplicates skipped)", len(jobs))
}
