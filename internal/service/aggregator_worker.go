package service

import (
	"context"
	"log"
	"time"

	"aggregator/internal/models"
	"aggregator/internal/parser"
	"aggregator/internal/repository"

	"github.com/redis/go-redis/v9"
)

const aggregatorLockKey = "aggregator:parse:lock"

// AggregatorWorker запускает парсеры активных источников по расписанию,
// защищаясь Redis-локом от параллельных запусков.
type AggregatorWorker struct {
	jobs    *repository.JobRepo
	sources *repository.SourceRepo
	lock    *RedisLock
	stacks  []string

	// HHSourceName — имя источника, парсимого через HHParser (по умолчанию hh.ru).
	HHSourceName string

	// инъектируемые парсеры (для тестов)
	HHParse func(ctx context.Context, stack string) ([]repository.Job, error)
	TGParse func(channel string) ([]repository.Job, error)
}

func NewAggregatorWorker(jobs *repository.JobRepo, sources *repository.SourceRepo, rdb *redis.Client, stacks []string) *AggregatorWorker {
	if len(stacks) == 0 {
		stacks = []string{"golang"}
	}
	hh := parser.NewHHParser()
	hh.MaxPages = 5 // ограничиваем глубину для фонового прохода
	tg := parser.NewTelegramChannelParser()

	return &AggregatorWorker{
		jobs:         jobs,
		sources:      sources,
		lock:         NewRedisLock(rdb),
		stacks:       stacks,
		HHSourceName: "hh.ru",
		HHParse:      hh.Parse,
		TGParse:      tg.Parse,
	}
}

// RunScheduled запускает проходы по тикеру до отмены контекста.
func (w *AggregatorWorker) RunScheduled(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if _, err := w.RunOnce(ctx); err != nil {
				log.Printf("aggregator: pass error: %v", err)
			}
		}
	}
}

// RunOnce выполняет один проход по активным источникам под Redis-локом.
// Если лок занят (другой инстанс парсит) — пропускает запуск.
func (w *AggregatorWorker) RunOnce(ctx context.Context) (int, error) {
	acquired, release := w.lock.TryLock(ctx, aggregatorLockKey, 30*time.Minute)
	if !acquired {
		log.Println("aggregator: предыдущий парсинг ещё идёт, пропускаем запуск")
		return 0, nil
	}
	defer release()

	sources, err := w.sources.GetActive(ctx)
	if err != nil {
		return 0, err
	}

	total := 0
	for _, s := range sources {
		jobs, err := w.parseSource(ctx, s)
		if err != nil {
			log.Printf("aggregator: parse source=%s err=%v", s.Name, err)
			continue
		}
		if len(jobs) > 0 {
			if err := w.jobs.BatchInsert(ctx, jobs); err != nil {
				log.Printf("aggregator: save source=%s err=%v", s.Name, err)
				continue
			}
		}
		if err := w.sources.UpdateLastParsedAt(ctx, s.ID, time.Now()); err != nil {
			log.Printf("aggregator: update last_parsed_at source=%s err=%v", s.Name, err)
		}
		total += len(jobs)
		log.Printf("aggregator: source=%s added=%d", s.Name, len(jobs))
	}

	log.Printf("aggregator: pass complete, total added=%d", total)
	return total, nil
}

// parseSource выбирает конкретный парсер по источнику.
func (w *AggregatorWorker) parseSource(ctx context.Context, s models.Source) ([]repository.Job, error) {
	if s.Type == SourceTypeTelegram {
		return w.TGParse(s.Name)
	}

	if s.Type == "rss" {
		return parser.FetchRSS(s.URL, s.Name)
	}

	if s.Name == w.HHSourceName {
		var all []repository.Job
		for _, stack := range w.stacks {
			jobs, err := w.HHParse(ctx, stack)
			if err != nil {
				return all, err
			}
			for i := range jobs {
				jobs[i].Source = s.Name
				jobs[i].Metadata = map[string]string{"stack": stack}
			}
			all = append(all, jobs...)
		}
		return all, nil
	}

	// SPA-источники на Next.js (arc.dev, remote.co) — данные в __NEXT_DATA__
	if nd := parser.NextDataByName(s.Name); nd != nil {
		var all []repository.Job
		for _, stack := range w.stacks {
			jobs, err := nd.Fetch(stack)
			if err != nil {
				return all, err
			}
			for i := range jobs {
				jobs[i].Metadata = map[string]string{"stack": stack}
			}
			all = append(all, jobs...)
		}
		return all, nil
	}

	// СНГ-источники с CSS-конфигом (habr/geekjob/getmatch)
	if cfg := cardConfigByName(s.Name); cfg != nil {
		var all []repository.Job
		for _, stack := range w.stacks {
			jobs, err := cfg.Parse(stack)
			if err != nil {
				return all, err
			}
			for i := range jobs {
				jobs[i].Metadata = map[string]string{"stack": stack}
			}
			all = append(all, jobs...)
		}
		return all, nil
	}

	return nil, nil
}

// cardConfigByName ищет CSS-конфиг по имени источника (sources.name).
func cardConfigByName(name string) *parser.CardConfig {
	for _, cfg := range parser.CardSources {
		if cfg.Name == name {
			return cfg
		}
	}
	return nil
}
