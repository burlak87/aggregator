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
	details := flag.Bool("details", false, "дозаполнить description/requirements/skills для вакансий без описания")
	detailURL := flag.String("url", "", "обработать детальную страницу одной вакансии по URL")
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

	if *detailURL != "" {
		runDetailOne(ctx, jobRepo, *detailURL)
		return
	}
	if *details {
		sourceName := map[string]string{"hh": "hh.ru", "habr": "career.habr.com"}[*source]
		if sourceName == "" {
			log.Fatalf("unknown source for details: %s", *source)
		}
		runDetails(ctx, jobRepo, sourceName)
		return
	}

	switch *source {
	case "hh":
		runHH(ctx, jobRepo, sourceRepo, *stack, *pages)
	default:
		log.Fatalf("unknown source: %s", *source)
	}
}

// runDetailOne обрабатывает одну детальную страницу по URL.
func runDetailOne(ctx context.Context, jobRepo *repository.JobRepo, url string) {
	d, err := parser.FetchVacancyDetails(url)
	if err != nil {
		log.Printf("detail parse failed (запись не тронута): %v", err)
		return
	}

	if err := jobRepo.UpdateDetails(ctx, url, d.Description, d.Requirements, d.Skills); err != nil {
		log.Fatalf("update details: %v", err)
	}
	log.Printf("details updated: url=%s skills=%v description=%d chars", url, d.Skills, len(d.Description))
}

// runDetails дозаполняет вакансии источника без описания.
func runDetails(ctx context.Context, jobRepo *repository.JobRepo, sourceName string) {
	jobs, err := jobRepo.ListWithoutDetails(ctx, sourceName, 50)
	if err != nil {
		log.Fatalf("list without details: %v", err)
	}
	log.Printf("found %d vacancies without details for %s", len(jobs), sourceName)

	updated := 0
	for i, j := range jobs {
		if i > 0 {
			time.Sleep(parser.RandomDelay(time.Second, 3*time.Second))
		}

		d, err := parser.FetchVacancyDetails(j.URL)
		if err != nil {
			log.Printf("skip %s: %v", j.URL, err)
			continue
		}
		if err := jobRepo.UpdateDetails(ctx, j.URL, d.Description, d.Requirements, d.Skills); err != nil {
			log.Printf("update %s: %v", j.URL, err)
			continue
		}
		updated++
	}
	log.Printf("details updated for %d/%d vacancies", updated, len(jobs))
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
