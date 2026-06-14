package service

import (
	"strings"
	"testing"

	"aggregator/internal/models"
	"aggregator/internal/repository"
)

func TestResumeSummary(t *testing.T) {
	if got := resumeSummary(nil); !strings.Contains(got, "не загружено") {
		t.Errorf("nil-резюме: %q", got)
	}
	got := resumeSummary(&models.ResumeRecord{ParsedSkills: []string{"golang", "redis"}})
	if !strings.Contains(got, "golang") || !strings.Contains(got, "redis") {
		t.Errorf("навыки не попали в summary: %q", got)
	}
}

func TestVacancySummary(t *testing.T) {
	got := vacancySummary(&repository.Job{
		Title:       "Go Developer",
		Company:     "Acme",
		Skills:      []string{"Golang", "Kafka"},
		Description: "Описание вакансии",
	})
	for _, want := range []string{"Go Developer", "Acme", "Golang", "Kafka", "Описание"} {
		if !strings.Contains(got, want) {
			t.Errorf("в summary нет %q: %s", want, got)
		}
	}
}

func TestAIFeaturesNotConfigured(t *testing.T) {
	f := NewAIFeatures(nil)
	if f.Configured() {
		t.Error("nil AI-клиент не должен считаться настроенным")
	}
}
