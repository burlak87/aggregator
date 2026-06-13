package repository

import (
	"context"
	"testing"
)

func TestJobRepoListFiltersAndPagination(t *testing.T) {
	repo, pool := newTestRepo(t)
	ctx := context.Background()

	const source = "integration-list-source"
	t.Cleanup(func() {
		_ = repo.DeleteBySource(ctx, source)
		_, _ = pool.Exec(ctx, `DELETE FROM sources WHERE name = $1`, source)
	})

	seed := []Job{
		{Source: source, Title: "Go Developer", Company: "A", URL: "https://ex.com/list/1", Salary: 100000, Skills: []string{"Golang", "PostgreSQL"}},
		{Source: source, Title: "Senior Go Engineer", Company: "B", URL: "https://ex.com/list/2", Salary: 300000, Skills: []string{"Go", "Kafka"}},
		{Source: source, Title: "Python Developer", Company: "C", URL: "https://ex.com/list/3", Salary: 200000, Skills: []string{"Python"}},
		{Source: source, Title: "Shadow Job", Company: "D", URL: "https://ex.com/list/4", Salary: 999000, Skills: []string{"Golang"}, IsShadow: true},
	}
	if err := repo.BatchInsert(ctx, seed); err != nil {
		t.Fatalf("BatchInsert: %v", err)
	}

	t.Run("excludes shadow", func(t *testing.T) {
		jobs, total, err := repo.List(ctx, ListParams{Market: "cis", PerPage: 50})
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		for _, j := range jobs {
			if j.URL == "https://ex.com/list/4" {
				t.Error("shadow vacancy must be excluded")
			}
		}
		if total < 3 {
			t.Errorf("expected at least 3 visible, got total=%d", total)
		}
	})

	t.Run("filter by stack", func(t *testing.T) {
		jobs, _, err := repo.List(ctx, ListParams{Stacks: []string{"golang"}, PerPage: 50})
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		// должны попасть "Go Developer" (skill Golang) и "Senior Go Engineer" (title содержит Go)
		var got []string
		for _, j := range jobs {
			if j.Source == source {
				got = append(got, j.Title)
			}
		}
		if !containsStr(got, "Go Developer") {
			t.Errorf("stack filter: ожидали 'Go Developer', got %v", got)
		}
		if containsStr(got, "Python Developer") {
			t.Errorf("stack filter: 'Python Developer' не должен попасть, got %v", got)
		}
	})

	t.Run("sort by salary desc", func(t *testing.T) {
		jobs, _, err := repo.List(ctx, ListParams{SortBy: "salary", PerPage: 50})
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		prev := 1 << 30
		for _, j := range jobs {
			key := j.Salary
			if j.Salary == 0 {
				key = j.SalaryMax
			}
			if key > prev {
				t.Errorf("salary sort нарушен: %d > %d", key, prev)
			}
			prev = key
		}
	})

	t.Run("pagination", func(t *testing.T) {
		p1, total, err := repo.List(ctx, ListParams{Market: "cis", Page: 1, PerPage: 2})
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		if len(p1) > 2 {
			t.Errorf("per_page=2, got %d", len(p1))
		}
		if total < 3 {
			t.Errorf("total должен учитывать все совпадения, got %d", total)
		}
	})
}

func containsStr(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
