package service

import (
	"context"
	"log"
	"strings"
	"sync"
	"time"

	"aggregator/internal/models"
	"aggregator/internal/parser"
	"aggregator/internal/repository"

	"github.com/redis/go-redis/v9"
)

const (
	aggregatorLockKey = "aggregator:parse:lock"

	// detailConcurrency — сколько детальных страниц тянем параллельно.
	detailConcurrency = 4
	// defaultMaxDetailFetch — бюджет detail-запросов за один проход (защита от
	// долгих циклов и бана источника). Переопределяется через AGGREGATOR_MAX_DETAIL.
	defaultMaxDetailFetch = 200
)

// AggregatorWorker запускает парсеры активных источников по расписанию,
// защищаясь Redis-локом от параллельных запусков.
type AggregatorWorker struct {
	jobs    *repository.JobRepo
	sources *repository.SourceRepo
	lock    *RedisLock
	stacks  []string
	shadow  *ShadowChecker

	// HHSourceName — имя источника, парсимого через HHParser (по умолчанию hh.ru).
	HHSourceName string

	// инъектируемые парсеры (для тестов)
	HHParse func(ctx context.Context, stack string) ([]repository.Job, error)
	TGParse func(channel string) ([]repository.Job, error)

	// DetailFetch дозагружает описание/требования/навыки с детальной страницы
	// вакансии. Инъектируется для тестов; nil или MaxDetailFetch<=0 отключает шаг.
	DetailFetch func(url string) (parser.VacancyDetails, error)
	// MaxDetailFetch — бюджет detail-запросов за один проход агрегатора.
	MaxDetailFetch int

	// SkillExtract — опциональный AI-фолбэк извлечения навыков из описания,
	// когда HTML-парсер их не дал. Используется только в BackfillDetails. nil — выкл.
	SkillExtract func(ctx context.Context, title, description string) ([]string, error)
}

func NewAggregatorWorker(jobs *repository.JobRepo, sources *repository.SourceRepo, rdb *redis.Client, stacks []string) *AggregatorWorker {
	if len(stacks) == 0 {
		stacks = []string{"golang"}
	}
	hh := parser.NewHHParser()
	hh.MaxPages = 5 // ограничиваем глубину для фонового прохода
	tg := parser.NewTelegramChannelParser()

	return &AggregatorWorker{
		jobs:           jobs,
		sources:        sources,
		lock:           NewRedisLock(rdb),
		stacks:         stacks,
		shadow:         NewShadowChecker(),
		HHSourceName:   "hh.ru",
		HHParse:        hh.Parse,
		TGParse:        tg.Parse,
		DetailFetch:    parser.FetchVacancyDetails,
		MaxDetailFetch: defaultMaxDetailFetch,
	}
}

// RunScheduled запускает проходы по тикеру до отмены контекста.
func (w *AggregatorWorker) RunScheduled(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	if _, err := w.RunOnce(ctx); err != nil {
		log.Printf("aggregator: initial pass error: %v", err)
	}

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
	detailBudget := w.MaxDetailFetch
	for _, s := range sources {
		jobs, err := w.parseSource(ctx, s)
		if err != nil {
			log.Printf("aggregator: parse source=%s err=%v", s.Name, err)
			continue
		}
		if len(jobs) > 0 {
			w.enrichWithDetails(ctx, jobs, &detailBudget)
			classifyJobs(jobs)
			w.markShadow(jobs, s.Type)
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

// enrichWithDetails дозагружает описание/требования/навыки с детальных страниц
// для вакансий без описания. Best-effort: ошибки и неподдержанные домены
// логируются на debug-уровне и не прерывают проход. budget ограничивает число
// detail-запросов за проход (общий на все источники); расходуется по указателю.
func (w *AggregatorWorker) enrichWithDetails(ctx context.Context, jobs []repository.Job, budget *int) {
	if w.DetailFetch == nil {
		return
	}

	sem := make(chan struct{}, detailConcurrency)
	var wg sync.WaitGroup

	for i := range jobs {
		if *budget <= 0 || ctx.Err() != nil {
			break
		}
		// Обогащаем только то, где описание пустое и есть ссылка на детальную страницу.
		if strings.TrimSpace(jobs[i].Description) != "" || strings.TrimSpace(jobs[i].URL) == "" {
			continue
		}
		*budget--

		wg.Add(1)
		sem <- struct{}{}
		go func(idx int) {
			defer wg.Done()
			defer func() { <-sem }()

			d, err := w.DetailFetch(jobs[idx].URL)
			if err != nil {
				return // best-effort: запись остаётся как есть
			}
			// Запись по индексу — каждая горутина владеет своим элементом.
			if d.Description != "" {
				jobs[idx].Description = d.Description
			}
			if d.Requirements != "" {
				jobs[idx].Requirements = d.Requirements
			}
			if len(d.Skills) > 0 {
				jobs[idx].Skills = d.Skills
			}
		}(i)
	}

	wg.Wait()
}

// BackfillDetails дозагружает описание/требования/навыки для уже сохранённых
// вакансий с пустым описанием (ON CONFLICT DO NOTHING при парсинге не обновляет
// существующие строки, поэтому нужен отдельный проход). После обогащения
// переоценивает признак теневой вакансии. Возвращает число обогащённых записей.
func (w *AggregatorWorker) BackfillDetails(ctx context.Context, limit int) (int, error) {
	if w.DetailFetch == nil {
		return 0, nil
	}

	jobs, err := w.jobs.ListWithoutDetailsAll(ctx, limit)
	if err != nil {
		return 0, err
	}

	updated := 0
	for i := range jobs {
		if ctx.Err() != nil {
			break
		}
		d, err := w.DetailFetch(jobs[i].URL)
		if err != nil || d.Description == "" {
			continue // best-effort: нечего записывать
		}

		// AI-фолбэк: если со страницы навыки не пришли — извлекаем их из описания.
		if len(d.Skills) == 0 && w.SkillExtract != nil {
			if skills, err := w.SkillExtract(ctx, jobs[i].Title, d.Description); err == nil {
				d.Skills = skills
			}
		}

		text := jobs[i].Title + " " + d.Description + " " + d.Requirements
		wf, lvl := ClassifyWorkFormat(text), ClassifyLevel(text)
		if err := w.jobs.UpdateDetails(ctx, jobs[i].URL, d.Description, d.Requirements, d.Skills, wf, lvl); err != nil {
			log.Printf("backfill: update url=%s err=%v", jobs[i].URL, err)
			continue
		}
		updated++

		// Переоценка теневой вакансии теперь, когда появилось описание.
		if w.shadow != nil {
			jobs[i].Description = d.Description
			res := w.shadow.CheckJob(jobs[i])
			if res.IsShadow != jobs[i].IsShadow {
				if err := w.jobs.MarkShadow(ctx, jobs[i].ID, res.IsShadow, res.Reason); err != nil {
					log.Printf("backfill: mark shadow id=%s err=%v", jobs[i].ID, err)
				}
			}
		}
	}

	log.Printf("backfill: scanned %d, enriched %d", len(jobs), updated)
	return updated, nil
}

// markShadow проставляет is_shadow/shadow_reason свежим вакансиям перед вставкой.
// Вызывается после enrichWithDetails — эвристика опирается на описание и компанию,
// поэтому важно сначала дозагрузить детали. Списочная выдача API уже фильтрует
// is_shadow=false, так что пометки достаточно (жёсткое удаление не нужно).
func (w *AggregatorWorker) markShadow(jobs []repository.Job, sourceType string) {
	if w.shadow == nil {
		return
	}
	for i := range jobs {
		// Тип источника влияет на эвристику (для telegram упоминание мессенджеров
		// не штрафуется). У парсеров он часто не проставлен — берём из источника.
		if jobs[i].SourceType == "" {
			jobs[i].SourceType = sourceType
		}
		res := w.shadow.CheckJob(jobs[i])
		jobs[i].IsShadow = res.IsShadow
		jobs[i].ShadowReason = res.Reason
	}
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
