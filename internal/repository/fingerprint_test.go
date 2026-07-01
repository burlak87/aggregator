package repository

import (
	"context"
	"testing"
)

func TestFingerprintDeterministicAndCaseInsensitive(t *testing.T) {
	a := Fingerprint("https://hh.ru/vacancy/1", "Go Developer", "Acme")
	b := Fingerprint("https://hh.ru/vacancy/1", "Go Developer", "Acme")
	if a != b {
		t.Error("fingerprint должен быть детерминированным")
	}
	if a != Fingerprint("HTTPS://HH.RU/VACANCY/1", "GO DEVELOPER", "ACME") {
		t.Error("fingerprint должен быть регистронезависимым")
	}
	if a == Fingerprint("https://hh.ru/vacancy/2", "Go Developer", "Acme") {
		t.Error("разные url -> разные fingerprint")
	}
	if len(a) != 64 {
		t.Errorf("ожидали hex SHA256 (64 символа), got %d", len(a))
	}
}

func TestBatchInsertDeduplicatesByFingerprint(t *testing.T) {
	repo, _ := newTestRepo(t)
	ctx := context.Background()

	const source = "fingerprint-test-source"
	t.Cleanup(func() { _ = repo.DeleteBySource(ctx, source) })

	// та же вакансия (title+company), но разные URL — fingerprint включает url,
	// поэтому это РАЗНЫЕ записи; дубль по тому же url+title+company отсекается.
	base := Job{Source: source, Title: "Go Developer", Company: "Acme", URL: "https://ex.com/fp/1"}

	if err := repo.Create(ctx, base); err != nil {
		t.Fatalf("Create 1: %v", err)
	}
	// повтор той же вакансии — не должен создать дубль
	if err := repo.Create(ctx, base); err != nil {
		t.Fatalf("Create 2 (dup): %v", err)
	}

	jobs, err := repo.ListBySource(ctx, source)
	if err != nil {
		t.Fatalf("ListBySource: %v", err)
	}
	if len(jobs) != 1 {
		t.Fatalf("ожидали 1 запись после дубля, got %d", len(jobs))
	}

	// BatchInsert с тем же fingerprint внутри пачки и повтором — тоже 1
	dup := []Job{base, base, {Source: source, Title: "Go Developer", Company: "Acme", URL: "https://ex.com/fp/2"}}
	if err := repo.BatchInsert(ctx, dup); err != nil {
		t.Fatalf("BatchInsert: %v", err)
	}
	jobs, _ = repo.ListBySource(ctx, source)
	if len(jobs) != 2 {
		t.Fatalf("ожидали 2 уникальные записи (fp/1, fp/2), got %d", len(jobs))
	}
}
