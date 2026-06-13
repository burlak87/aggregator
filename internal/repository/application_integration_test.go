package repository

import (
	"context"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"aggregator/internal/models"
)

var suffixCounter atomic.Int64

func randomSuffix() string {
	return strconv.FormatInt(time.Now().UnixNano(), 36) + "-" + strconv.FormatInt(suffixCounter.Add(1), 36)
}

// createTestUserAndVacancies — вспомогательный сетап: пользователь, источник, N вакансий.
func createTestUserAndVacancies(t *testing.T, n int) (userID string, vacancyIDs []string) {
	t.Helper()
	_, pool := newTestRepo(t)
	ctx := context.Background()

	err := pool.QueryRow(ctx, `
		INSERT INTO users (email, name, password_hash) VALUES ($1, 'App Test', 'x')
		RETURNING id`, "app-test-"+randomSuffix()+"@example.com").Scan(&userID)
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	var sourceID string
	_ = pool.QueryRow(ctx, `
		INSERT INTO sources (name, url) VALUES ($1, '')
		ON CONFLICT (name) DO UPDATE SET name = EXCLUDED.name RETURNING id`,
		"app-test-source").Scan(&sourceID)

	for i := 0; i < n; i++ {
		var vid string
		err := pool.QueryRow(ctx, `
			INSERT INTO vacancies (source_id, title, url) VALUES ($1, 'V', $2) RETURNING id`,
			sourceID, "https://ex.com/app-test/"+randomSuffix()).Scan(&vid)
		if err != nil {
			t.Fatalf("create vacancy: %v", err)
		}
		vacancyIDs = append(vacancyIDs, vid)
	}

	t.Cleanup(func() {
		// каскад удалит applications/resumes; вакансии и источник чистим вручную
		_, _ = pool.Exec(ctx, `DELETE FROM users WHERE id = $1::uuid`, userID)
		_, _ = pool.Exec(ctx, `DELETE FROM vacancies WHERE source_id = $1::uuid`, sourceID)
		_, _ = pool.Exec(ctx, `DELETE FROM sources WHERE id = $1::uuid`, sourceID)
	})

	return userID, vacancyIDs
}

func TestApplicationCountActiveByUser(t *testing.T) {
	userID, vacancies := createTestUserAndVacancies(t, 3)
	_, pool := newTestRepo(t)
	repo := NewApplicationRepo(pool)
	ctx := context.Background()

	for _, vid := range vacancies {
		if _, err := repo.Create(ctx, userID, vid, ""); err != nil {
			t.Fatalf("create application: %v", err)
		}
	}

	n, err := repo.CountActiveByUser(ctx, userID)
	if err != nil {
		t.Fatalf("CountActiveByUser: %v", err)
	}
	if n != 3 {
		t.Errorf("ожидали 3 активных отклика, got %d", n)
	}

	// rejected перестаёт быть активным
	ok, err := repo.UpdateStatus(ctx, userID, mustFirstAppID(t, repo, userID), models.StatusRejected)
	if err != nil || !ok {
		t.Fatalf("UpdateStatus: ok=%v err=%v", ok, err)
	}
	n, _ = repo.CountActiveByUser(ctx, userID)
	if n != 2 {
		t.Errorf("после rejected ожидали 2 активных, got %d", n)
	}
}

func TestApplicationStatusHistory(t *testing.T) {
	userID, vacancies := createTestUserAndVacancies(t, 1)
	_, pool := newTestRepo(t)
	repo := NewApplicationRepo(pool)
	ctx := context.Background()

	app, err := repo.Create(ctx, userID, vacancies[0], "")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	// после создания — одна запись истории: '' -> sent
	hist, err := repo.GetHistory(ctx, app.ID)
	if err != nil {
		t.Fatalf("GetHistory: %v", err)
	}
	if len(hist) != 1 || hist[0].OldStatus != "" || hist[0].NewStatus != models.StatusSent {
		t.Fatalf("initial history: %+v", hist)
	}

	// смена статуса добавляет запись sent -> interview
	if _, err := repo.UpdateStatus(ctx, userID, app.ID, models.StatusInterview); err != nil {
		t.Fatalf("UpdateStatus: %v", err)
	}
	hist, _ = repo.GetHistory(ctx, app.ID)
	if len(hist) != 2 || hist[1].OldStatus != models.StatusSent || hist[1].NewStatus != models.StatusInterview {
		t.Fatalf("history after update: %+v", hist)
	}

	// повторная установка того же статуса не дублирует историю
	if _, err := repo.UpdateStatus(ctx, userID, app.ID, models.StatusInterview); err != nil {
		t.Fatalf("UpdateStatus (same): %v", err)
	}
	hist, _ = repo.GetHistory(ctx, app.ID)
	if len(hist) != 2 {
		t.Errorf("повтор того же статуса не должен добавлять историю: %+v", hist)
	}
}

func TestApplicationCascadeOnUserDelete(t *testing.T) {
	userID, vacancies := createTestUserAndVacancies(t, 1)
	_, pool := newTestRepo(t)
	repo := NewApplicationRepo(pool)
	ctx := context.Background()

	if _, err := repo.Create(ctx, userID, vacancies[0], "note"); err != nil {
		t.Fatalf("create application: %v", err)
	}

	// удаляем пользователя — отклики должны исчезнуть по ON DELETE CASCADE
	if _, err := pool.Exec(ctx, `DELETE FROM users WHERE id = $1::uuid`, userID); err != nil {
		t.Fatalf("delete user: %v", err)
	}

	var cnt int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM applications WHERE user_id = $1::uuid`, userID).Scan(&cnt); err != nil {
		t.Fatalf("count: %v", err)
	}
	if cnt != 0 {
		t.Errorf("ON DELETE CASCADE не сработал: осталось %d откликов", cnt)
	}
}

func TestResumePrimaryUniqueness(t *testing.T) {
	userID, _ := createTestUserAndVacancies(t, 0)
	_, pool := newTestRepo(t)
	repo := NewResumeRepo(pool)
	ctx := context.Background()

	id1, err := repo.Create(ctx, models.ResumeRecord{
		UserID: userID, FileURL: "a.pdf", ParsedSkills: []string{"go"}, IsPrimary: true,
	})
	if err != nil {
		t.Fatalf("create resume 1: %v", err)
	}

	// второе первичное резюме должно сбросить первое
	if _, err := repo.Create(ctx, models.ResumeRecord{
		UserID: userID, FileURL: "b.pdf", ParsedSkills: []string{"rust"}, IsPrimary: true,
	}); err != nil {
		t.Fatalf("create resume 2: %v", err)
	}

	primary, err := repo.GetPrimaryByUser(ctx, userID)
	if err != nil {
		t.Fatalf("GetPrimaryByUser: %v", err)
	}
	if primary == nil || primary.ID == id1 {
		t.Errorf("первичным должно стать второе резюме, got %+v", primary)
	}
	if primary.FileURL != "b.pdf" {
		t.Errorf("ожидали b.pdf, got %s", primary.FileURL)
	}

	// UpdateParsedData
	if err := repo.UpdateParsedData(ctx, primary.ID, []string{"go", "k8s"}, `[{"company":"X"}]`, `[]`); err != nil {
		t.Fatalf("UpdateParsedData: %v", err)
	}
	primary, _ = repo.GetPrimaryByUser(ctx, userID)
	if len(primary.ParsedSkills) != 2 {
		t.Errorf("ожидали 2 навыка после обновления, got %v", primary.ParsedSkills)
	}
}

func mustFirstAppID(t *testing.T, repo *ApplicationRepo, userID string) string {
	t.Helper()
	apps, err := repo.GetByUser(context.Background(), userID)
	if err != nil || len(apps) == 0 {
		t.Fatalf("GetByUser: %v (len=%d)", err, len(apps))
	}
	return apps[0].ID
}
