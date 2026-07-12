package repository

import (
	"testing"
	"time"
)

func TestCalculateVacancyRank(t *testing.T) {
	rank := CalculateVacancyRank(Job{
		Title:        "Senior Go Developer",
		Company:      "Acme",
		Description:  longText(1200),
		Skills:       []string{"Go", "PostgreSQL", "Kafka", "Redis", "Docker"},
		Salary:       320000,
		WorkFormat:   "remote",
		Relocation:   true,
		Published:    time.Now().Add(-24 * time.Hour),
		Requirements: "production experience",
	})

	if rank != 100 {
		t.Fatalf("rank = %d, want capped 100", rank)
	}

	rank = CalculateVacancyRank(Job{Title: "No salary"})
	if rank != 20 {
		t.Fatalf("minimal rank = %d, want 20", rank)
	}

	rank = CalculateVacancyRank(Job{Title: "Shadow", IsShadow: true})
	if rank != 0 {
		t.Fatalf("shadow rank = %d, want clamped 0", rank)
	}
}

func longText(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = 'a'
	}
	return string(b)
}
