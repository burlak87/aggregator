package repository

import (
	"context"
	"testing"
	"time"

	"aggregator/internal/models"
)

func TestSourceRepoGetActive(t *testing.T) {
	jobRepo, pool := newTestRepo(t)
	_ = jobRepo
	repo := NewSourceRepo(pool)
	ctx := context.Background()

	inactiveID, err := repo.Create(ctx, models.Source{
		Name:     "integration-test-inactive",
		URL:      "https://example.com/inactive",
		IsActive: false,
	})
	if err != nil {
		t.Fatalf("Create inactive: %v", err)
	}
	activeID, err := repo.Create(ctx, models.Source{
		Name:     "integration-test-active",
		URL:      "https://example.com/active",
		IsActive: true,
	})
	if err != nil {
		t.Fatalf("Create active: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM sources WHERE name LIKE 'integration-test-%'`)
	})

	active, err := repo.GetActive(ctx)
	if err != nil {
		t.Fatalf("GetActive: %v", err)
	}
	for _, s := range active {
		if !s.IsActive {
			t.Errorf("GetActive вернул неактивный источник: %+v", s)
		}
		if s.ID == inactiveID {
			t.Errorf("GetActive вернул выключенный тестовый источник")
		}
	}

	found := false
	for _, s := range active {
		if s.ID == activeID {
			found = true
		}
	}
	if !found {
		t.Error("GetActive не вернул активный тестовый источник")
	}

	got, err := repo.GetByID(ctx, activeID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got == nil || got.Name != "integration-test-active" {
		t.Fatalf("GetByID: unexpected %+v", got)
	}

	if err := repo.UpdateLastParsedAt(ctx, activeID, time.Now()); err != nil {
		t.Fatalf("UpdateLastParsedAt: %v", err)
	}
	got, err = repo.GetByID(ctx, activeID)
	if err != nil || got == nil || got.LastParsedAt == nil {
		t.Fatalf("last_parsed_at не обновился: %+v err=%v", got, err)
	}
}
