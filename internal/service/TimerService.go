package service

import (
	"context"
	"log"
	"regexp"
	"strconv"
	"time"

	"aggregator/internal/models"
	"aggregator/internal/parser"
	"aggregator/internal/repository"
)

// TimerService периодически запускает парсеры активных источников и
// сохраняет результаты в репозиторий вакансий.
type TimerService struct {
	repo    *repository.JobRepo
	sources func() []models.SourceConfig
	factory func(models.SourceConfig) Parser
}

func NewTimerService(repo *repository.JobRepo) *TimerService {
	return &TimerService{
		repo:    repo,
		sources: ConfigParserService,
		factory: FactoryService,
	}
}

// Run запускает парсинг по тикеру до отмены контекста.
func (t *TimerService) Run(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if _, err := t.RunOnce(ctx); err != nil {
				log.Printf("timer: parse cycle error: %v", err)
			}
		}
	}
}

// RunOnce выполняет один проход по всем источникам и сохраняет вакансии.
// Возвращает количество отправленных на сохранение записей.
func (t *TimerService) RunOnce(ctx context.Context) (int, error) {
	saved := 0

	for _, source := range t.sources() {
		listParser := t.factory(source)
		if listParser == nil {
			continue
		}

		vacancies, err := listParser.Parse(source)
		if err != nil {
			log.Printf("list parse error source=%s err=%v", source.Name, err)
			continue
		}

		var detailParser *parser.DetailParser
		if source.HasDetailPage {
			detailParser = parser.NewDetailParser(source)
		}

		jobs := make([]repository.Job, 0, len(vacancies))
		for _, v := range vacancies {
			if detailParser != nil {
				if url := v.Values["url"]; url != "" {
					if detail, err := detailParser.DetailParse(source, url); err != nil {
						log.Printf("detail parse error source=%s url=%s err=%v", source.Name, url, err)
					} else if len(detail) > 0 {
						for k, val := range detail[0].Values {
							v.Values[k] = val
						}
					}
				}
			}
			jobs = append(jobs, vacancyMapToJob(source.Name, v))
		}

		if len(jobs) == 0 {
			continue
		}
		if err := t.repo.BatchInsert(ctx, jobs); err != nil {
			log.Printf("save vacancies error source=%s err=%v", source.Name, err)
			continue
		}
		saved += len(jobs)
		log.Printf("timer: source=%s saved=%d", source.Name, len(jobs))
	}

	return saved, nil
}

var (
	spacesRe = regexp.MustCompile(`[\s\x{00a0}\x{202f}]`)
	digitsRe = regexp.MustCompile(`\d+`)
)

// vacancyMapToJob превращает извлечённую карту полей в запись репозитория.
func vacancyMapToJob(source string, v models.VacancyMap) repository.Job {
	return repository.Job{
		Source:       source,
		Title:        v.Values["title"],
		Company:      v.Values["company"],
		Location:     v.Values["location"],
		URL:          v.Values["url"],
		Description:  v.Values["description"],
		Requirements: v.Values["requirements"],
		Salary:       parseSalary(v.Values["salary"]),
	}
}

// parseSalary извлекает первое число из строки зарплаты:
// «от 150 000 ₽» → 150000, «150 000 – 200 000 ₽» → 150000.
func parseSalary(s string) int {
	cleaned := spacesRe.ReplaceAllString(s, "")
	num := digitsRe.FindString(cleaned)
	if num == "" {
		return 0
	}
	val, _ := strconv.Atoi(num)
	return val
}
