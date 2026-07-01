package repository

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Запуск: TEST_DATABASE_URL=postgres://... go test ./internal/repository/
func newTestRepo(t *testing.T) (*JobRepo, *pgxpool.Pool) {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set, skipping integration test")
	}

	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)

	return NewJobRepo(pool), pool
}

func TestJobRepoCreateAndListBySource(t *testing.T) {
	repo, _ := newTestRepo(t)
	ctx := context.Background()

	source := "integration-test-source"
	t.Cleanup(func() {
		_ = repo.DeleteBySource(ctx, source)
	})

	job := Job{
		Source:      source,
		Title:       "Go Developer (integration test)",
		Company:     "Test Co",
		URL:         "https://example.com/vacancy/integration-test-1",
		Description: "test description",
		Salary:      250000,
		Published:   time.Now().UTC(),
		Metadata:    map[string]string{"stack": "golang"},
	}

	if err := repo.Create(ctx, job); err != nil {
		t.Fatalf("Create: %v", err)
	}

	// Повторная вставка с тем же URL не должна падать и не должна дублировать
	if err := repo.Create(ctx, job); err != nil {
		t.Fatalf("Create (duplicate): %v", err)
	}

	jobs, err := repo.ListBySource(ctx, source)
	if err != nil {
		t.Fatalf("ListBySource: %v", err)
	}
	if len(jobs) != 1 {
		t.Fatalf("expected 1 job, got %d", len(jobs))
	}

	got := jobs[0]
	if got.Title != job.Title || got.Company != job.Company || got.URL != job.URL {
		t.Errorf("unexpected job: %+v", got)
	}
	if got.Salary != job.Salary {
		t.Errorf("salary: want %d, got %d", job.Salary, got.Salary)
	}
	if got.Metadata["stack"] != "golang" {
		t.Errorf("metadata not preserved: %+v", got.Metadata)
	}
	if got.ID == "" {
		t.Error("ID must be generated")
	}
}
