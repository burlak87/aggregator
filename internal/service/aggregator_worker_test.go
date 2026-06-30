package service

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"aggregator/internal/parser"
	"aggregator/internal/repository"
)

func TestEnrichWithDetails(t *testing.T) {
	w := &AggregatorWorker{
		DetailFetch: func(url string) (parser.VacancyDetails, error) {
			if url == "https://hh.ru/vacancy/fail" {
				return parser.VacancyDetails{}, errors.New("boom")
			}
			return parser.VacancyDetails{
				Description:  "desc for " + url,
				Requirements: "требования",
				Skills:       []string{"Go", "PostgreSQL"},
			}, nil
		},
	}

	jobs := []repository.Job{
		{URL: "https://hh.ru/vacancy/1"},                          // обогащаем
		{URL: "https://hh.ru/vacancy/2", Description: "уже есть"}, // пропуск: есть описание
		{URL: ""},                           // пропуск: нет URL
		{URL: "https://hh.ru/vacancy/fail"}, // ошибка: остаётся пустым
	}

	budget := 100
	w.enrichWithDetails(context.Background(), jobs, &budget)

	if jobs[0].Description == "" || jobs[0].Requirements == "" || len(jobs[0].Skills) != 2 {
		t.Errorf("job0 должна быть обогащена, получили %+v", jobs[0])
	}
	if jobs[1].Description != "уже есть" || len(jobs[1].Skills) != 0 {
		t.Errorf("job1 не должна меняться, получили %+v", jobs[1])
	}
	if jobs[3].Description != "" {
		t.Errorf("job3 при ошибке должна остаться пустой, получили %+v", jobs[3])
	}
	// Бюджет тратится только на попытки fetch: job0 (успех) и job3 (ошибка).
	if budget != 98 {
		t.Errorf("budget = %d, ожидали 98", budget)
	}
}

func TestEnrichWithDetailsBudgetLimit(t *testing.T) {
	w := &AggregatorWorker{
		DetailFetch: func(url string) (parser.VacancyDetails, error) {
			return parser.VacancyDetails{Description: "d"}, nil
		},
	}

	jobs := make([]repository.Job, 10)
	for i := range jobs {
		jobs[i].URL = fmt.Sprintf("https://hh.ru/vacancy/%d", i)
	}

	budget := 3
	w.enrichWithDetails(context.Background(), jobs, &budget)

	enriched := 0
	for _, j := range jobs {
		if j.Description != "" {
			enriched++
		}
	}
	if enriched != 3 {
		t.Errorf("обогащено %d вакансий, ожидали 3 (по бюджету)", enriched)
	}
	if budget != 0 {
		t.Errorf("budget = %d, ожидали 0", budget)
	}
}

func TestMarkShadow(t *testing.T) {
	w := &AggregatorWorker{shadow: NewShadowChecker()}

	jobs := []repository.Job{
		{ // нормальная: длинное описание, есть компания и зарплата
			Title:       "Senior Go Developer",
			Company:     "Acme",
			Description: "Разрабатываем платёжную платформу на Go: gRPC, PostgreSQL, Kafka. Команда из 10 инженеров, удалёнка.",
			Salary:      300000,
		},
		{ // теневая: пустое описание, нет компании, нет зарплаты
			Title:   "Работа",
			Company: "",
		},
	}

	w.markShadow(jobs, "website")

	if jobs[0].IsShadow {
		t.Errorf("нормальная вакансия не должна быть теневой: reason=%q", jobs[0].ShadowReason)
	}
	if !jobs[1].IsShadow {
		t.Errorf("пустая вакансия должна быть помечена теневой")
	}
}

func TestMarkShadowTelegramNotPenalizedForMessenger(t *testing.T) {
	w := &AggregatorWorker{shadow: NewShadowChecker()}
	jobs := []repository.Job{{
		Title:       "Go Developer",
		Company:     "Стартап",
		Description: "Ищем backend-разработчика на Go. Пишите в телеграм для связи. Опыт коммерческой разработки, PostgreSQL, Docker.",
		Salary:      250000,
	}}

	w.markShadow(jobs, SourceTypeTelegram)

	if jobs[0].SourceType != SourceTypeTelegram {
		t.Errorf("source_type должен проставиться из источника")
	}
	if jobs[0].IsShadow {
		t.Errorf("для telegram-источника упоминание мессенджера не должно делать вакансию теневой: %q", jobs[0].ShadowReason)
	}
}

func TestEnrichWithDetailsDisabled(t *testing.T) {
	// nil DetailFetch — шаг полностью отключён, паники нет.
	w := &AggregatorWorker{DetailFetch: nil}
	jobs := []repository.Job{{URL: "https://hh.ru/vacancy/1"}}
	budget := 10
	w.enrichWithDetails(context.Background(), jobs, &budget)

	if jobs[0].Description != "" {
		t.Errorf("при nil DetailFetch обогащения быть не должно")
	}
	if budget != 10 {
		t.Errorf("budget = %d, ожидали 10 (не тратится)", budget)
	}
}
