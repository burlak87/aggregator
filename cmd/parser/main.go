package main

import (
	"context"
	"flag"
	"log"
	"strings"
	"time"

	"aggregator/internal/parser"
	"aggregator/internal/repository"
	"aggregator/internal/service"
	"aggregator/pkg/config"
	"aggregator/pkg/db"

	"github.com/joho/godotenv"
)

func main() {
	source := flag.String("source", "hh", "источник парсинга (hh|telegram)")
	stack := flag.String("stack", "golang", "поисковый запрос (стек)")
	pages := flag.Int("pages", 0, "максимум страниц выдачи (0 — по умолчанию парсера)")
	details := flag.Bool("details", false, "дозаполнить description/requirements/skills для вакансий без описания")
	detailURL := flag.String("url", "", "обработать детальную страницу одной вакансии по URL")
	channel := flag.String("channel", "", "Telegram-канал (для --source=telegram); если пусто — все активные telegram-источники")
	feed := flag.String("feed", "", "URL RSS/Atom-ленты (для --source=rss)")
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
	case "telegram":
		runTelegram(ctx, jobRepo, sourceRepo, *channel)
	case "habr", "geekjob", "getmatch":
		runCard(ctx, jobRepo, sourceRepo, *source, *stack)
	case "rss":
		runRSS(ctx, jobRepo, sourceRepo, *feed)
	default:
		if _, err := parser.NewCardParser(*source); err == nil {
			runCard(ctx, jobRepo, sourceRepo, *source, *stack)
			return
		}
		log.Fatalf("unknown source: %s", *source)
	}
}

// runRSS парсит RSS/Atom-ленту по URL (флаг --url).
func runRSS(ctx context.Context, jobRepo *repository.JobRepo, sourceRepo *repository.SourceRepo, feedURL string) {
	if feedURL == "" {
		log.Fatal("укажите ленту через --url=<rss feed>")
	}
	name := "rss:" + feedURL
	if _, err := sourceRepo.Ensure(ctx, name, feedURL, "rss", "global"); err != nil {
		log.Fatalf("ensure rss source: %v", err)
	}

	jobs, err := parser.FetchRSS(feedURL, name)
	if err != nil {
		log.Fatalf("parse rss: %v", err)
	}
	if err := jobRepo.BatchInsert(ctx, jobs); err != nil {
		log.Fatalf("save vacancies: %v", err)
	}
	if src, err := sourceRepo.GetByName(ctx, name); err == nil && src != nil {
		_ = sourceRepo.UpdateLastParsedAt(ctx, src.ID, time.Now())
	}
	log.Printf("done: %d vacancies parsed and saved (duplicates skipped)", len(jobs))
}

// runCard парсит СНГ-источник по CSS-конфигу (habr/geekjob/getmatch).
func runCard(ctx context.Context, jobRepo *repository.JobRepo, sourceRepo *repository.SourceRepo, name, stack string) {
	cfg, err := parser.NewCardParser(name)
	if err != nil {
		log.Fatalf("%v", err)
	}

	log.Printf("parsing %s, stack=%q", cfg.Name, stack)
	jobs, err := cfg.Parse(stack)
	if err != nil {
		log.Fatalf("parse: %v", err)
	}
	for i := range jobs {
		jobs[i].Metadata = map[string]string{"stack": stack}
	}

	if err := jobRepo.BatchInsert(ctx, jobs); err != nil {
		log.Fatalf("save vacancies: %v", err)
	}
	if src, err := sourceRepo.GetByName(ctx, cfg.Name); err == nil && src != nil {
		_ = sourceRepo.UpdateLastParsedAt(ctx, src.ID, time.Now())
	}
	log.Printf("done: %d vacancies parsed and saved (duplicates skipped)", len(jobs))
}

// runTelegram парсит публичные Telegram-каналы (один из --channel или все активные telegram-источники).
func runTelegram(ctx context.Context, jobRepo *repository.JobRepo, sourceRepo *repository.SourceRepo, channel string) {
	var channels []string
	if channel != "" {
		name := strings.TrimPrefix(strings.TrimSpace(channel), "@")
		if _, err := sourceRepo.Ensure(ctx, name, "https://t.me/"+name, "telegram", "cis"); err != nil {
			log.Fatalf("ensure telegram source: %v", err)
		}
		channels = []string{name}
	} else {
		sources, err := sourceRepo.GetActiveByType(ctx, "telegram")
		if err != nil {
			log.Fatalf("list telegram sources: %v", err)
		}
		for _, s := range sources {
			channels = append(channels, s.Name)
		}
	}
	if len(channels) == 0 {
		log.Println("нет telegram-каналов для парсинга (укажите --channel или добавьте активные telegram-источники)")
		return
	}

	p := parser.NewTelegramChannelParser()
	for _, ch := range channels {
		jobs, err := p.Parse(ch)
		if err != nil {
			log.Printf("telegram parse %s: %v", ch, err)
			continue
		}
		if err := jobRepo.BatchInsert(ctx, jobs); err != nil {
			log.Printf("save telegram vacancies %s: %v", ch, err)
			continue
		}
		if src, err := sourceRepo.GetByName(ctx, ch); err == nil && src != nil {
			_ = sourceRepo.UpdateLastParsedAt(ctx, src.ID, time.Now())
		}
		log.Printf("telegram %s: %d сообщений сохранено (дубли пропущены)", ch, len(jobs))
	}
}

// runDetailOne обрабатывает одну детальную страницу по URL.
func runDetailOne(ctx context.Context, jobRepo *repository.JobRepo, url string) {
	d, err := parser.FetchVacancyDetails(url)
	if err != nil {
		log.Printf("detail parse failed (запись не тронута): %v", err)
		return
	}

	text := d.Description + " " + d.Requirements
	if err := jobRepo.UpdateDetails(ctx, url, d.Description, d.Requirements, d.Skills,
		service.ClassifyWorkFormat(text), service.ClassifyLevel(text)); err != nil {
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
		text := j.Title + " " + d.Description + " " + d.Requirements
		if err := jobRepo.UpdateDetails(ctx, j.URL, d.Description, d.Requirements, d.Skills,
			service.ClassifyWorkFormat(text), service.ClassifyLevel(text)); err != nil {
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
