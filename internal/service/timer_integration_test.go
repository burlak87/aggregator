package service

import (
	"context"
	"os"
	"testing"

	"aggregator/internal/models"
	"aggregator/internal/repository"

	"github.com/jackc/pgx/v5/pgxpool"
)

// fakeParser возвращает заранее заданные вакансии без сети.
type fakeParser struct {
	vacancies []models.VacancyMap
}

func (f *fakeParser) Parse(models.SourceConfig) ([]models.VacancyMap, error) {
	return f.vacancies, nil
}

func TestTimerServiceRunOncePersists(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set, skipping integration test")
	}

	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)

	repo := repository.NewJobRepo(pool)
	ctx := context.Background()

	const source = "timer-test-source"
	t.Cleanup(func() {
		_ = repo.DeleteBySource(ctx, source)
		_, _ = pool.Exec(ctx, `DELETE FROM sources WHERE name = $1`, source)
	})

	ts := NewTimerService(repo)
	// внедряем тестовый источник без детальной страницы и фейковый парсер
	ts.sources = func() []models.SourceConfig {
		return []models.SourceConfig{{Name: source, Platform: "web_scraping", HasDetailPage: false}}
	}
	ts.factory = func(models.SourceConfig) Parser {
		return &fakeParser{vacancies: []models.VacancyMap{
			{Values: map[string]string{"title": "Go Dev", "company": "A", "url": "https://ex.com/timer/1", "salary": "от 200 000 ₽"}},
			{Values: map[string]string{"title": "Rust Dev", "company": "B", "url": "https://ex.com/timer/2", "salary": "150 000 – 250 000 ₽"}},
		}}
	}

	saved, err := ts.RunOnce(ctx)
	if err != nil {
		t.Fatalf("RunOnce: %v", err)
	}
	if saved != 2 {
		t.Errorf("ожидали 2 сохранённых, got %d", saved)
	}

	jobs, err := repo.ListBySource(ctx, source)
	if err != nil {
		t.Fatalf("ListBySource: %v", err)
	}
	if len(jobs) != 2 {
		t.Fatalf("в БД должно быть 2 вакансии, got %d", len(jobs))
	}

	byURL := map[string]repository.Job{}
	for _, j := range jobs {
		byURL[j.URL] = j
	}
	if byURL["https://ex.com/timer/1"].Salary != 200000 {
		t.Errorf("salary не распарсилась: %+v", byURL["https://ex.com/timer/1"])
	}
}
