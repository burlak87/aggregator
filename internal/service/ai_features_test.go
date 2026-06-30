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

func TestParseVacancyAnalysisJSON(t *testing.T) {
	// LLM часто оборачивает JSON в ```json ... ``` и добавляет текст вокруг.
	out := "Вот анализ:\n```json\n{\"summary\":\"Бэкенд на Go\",\"pros\":[\"удалёнка\"],\"red_flags\":[\"нет зарплаты\"],\"required_level\":\"middle\",\"fit_score\":150,\"fit_explanation\":\"совпадает по стеку\",\"missing_skills\":[\"Kafka\"]}\n```\nУдачи!"

	a := parseVacancyAnalysis(out)
	if a.Summary != "Бэкенд на Go" {
		t.Errorf("summary: %q", a.Summary)
	}
	if a.RequiredLevel != "middle" || len(a.RedFlags) != 1 || len(a.MissingSkills) != 1 {
		t.Errorf("поля распарсились неверно: %+v", a)
	}
	if a.FitScore != 100 {
		t.Errorf("fit_score должен клампиться к 100, получили %d", a.FitScore)
	}
	if a.Raw != "" {
		t.Errorf("при успешном парсинге Raw должен быть пустым")
	}
}

func TestParseSkillList(t *testing.T) {
	out := "Навыки: ```json\n[\"Go\", \"go\", \"PostgreSQL\", \" Docker \", \"\"]\n```"
	skills := parseSkillList(out)
	// Дубликаты (Go/go) схлопываются без учёта регистра, пустые отбрасываются, пробелы тримаются.
	if len(skills) != 3 {
		t.Fatalf("ожидали 3 навыка, получили %d: %v", len(skills), skills)
	}
	if skills[0] != "Go" || skills[2] != "Docker" {
		t.Errorf("неверный разбор/тримминг: %v", skills)
	}
}

func TestParseSkillListInvalid(t *testing.T) {
	if s := parseSkillList("нет массива тут"); s != nil {
		t.Errorf("при отсутствии JSON-массива ожидали nil, получили %v", s)
	}
}

func TestParseVacancyAnalysisFallback(t *testing.T) {
	// Невалидный JSON → возвращаем сырой текст в Raw, без паники.
	out := "Извините, не могу ответить в формате JSON."
	a := parseVacancyAnalysis(out)
	if a.Raw == "" {
		t.Errorf("ожидали Raw с исходным текстом")
	}
	if a.Summary != "" {
		t.Errorf("при неудачном парсинге структурные поля должны быть пустыми")
	}
}
