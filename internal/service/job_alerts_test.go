package service

import (
	"encoding/json"
	"strings"
	"testing"

	"aggregator/internal/repository"
)

func TestJobAlertEmail(t *testing.T) {
	v := repository.Job{
		Title:    "Senior Go Developer",
		Company:  "Acme",
		URL:      "https://hh.ru/vacancy/1",
		Salary:   300000,
		Currency: "RUR",
	}

	n := jobAlertEmail("https://app.example", "user@example.com", v, 82)

	if n.Channel != "email" || n.To != "user@example.com" {
		t.Errorf("неверный канал/адрес: %+v", n)
	}
	if !strings.Contains(n.Subject, "82%") || !strings.Contains(n.Subject, "Senior Go Developer") {
		t.Errorf("в теме должны быть процент и заголовок: %q", n.Subject)
	}
	for _, want := range []string{"Senior Go Developer", "Acme", "82%", "300000", "https://hh.ru/vacancy/1"} {
		if !strings.Contains(n.Body, want) {
			t.Errorf("в теле письма нет %q\nbody: %s", want, n.Body)
		}
	}
}

func TestSavedSearchListParams(t *testing.T) {
	raw := json.RawMessage(`{"q":"backend","stack":["golang"],"market":"cis","level":"senior","salary_min":250000,"rank_min":70,"sort_by":"rank","relocation":true}`)
	p := savedSearchListParams(raw)
	if p.Query != "backend" || p.Market != "cis" || p.Level != "senior" {
		t.Fatalf("basic params mismatch: %+v", p)
	}
	if len(p.Stacks) != 1 || p.Stacks[0] != "golang" {
		t.Fatalf("stacks mismatch: %+v", p.Stacks)
	}
	if p.SalaryMin != 250000 || p.RankMin != 70 || !p.RelocationOnly || p.SortBy != "rank" {
		t.Fatalf("filters mismatch: %+v", p)
	}
	if p.Page != 1 || p.PerPage != 20 {
		t.Fatalf("pagination defaults mismatch: %+v", p)
	}
}

func TestJobAlertSavedSearchEmail(t *testing.T) {
	v := repository.Job{ID: "vac-1", Title: "Go Backend", Company: "Acme", URL: "urn:local", Salary: 280000, Currency: "RUB"}
	n := jobAlertSavedSearchEmail("https://app.example", "user@example.com", "Go senior", "/vacancies?stack=golang", v)
	if n.Channel != "email" || n.To != "user@example.com" {
		t.Fatalf("bad notification: %+v", n)
	}
	for _, want := range []string{"Go senior", "Go Backend", "Acme", "280000", "https://app.example/vacancies/vac-1", "https://app.example/vacancies?stack=golang"} {
		if !strings.Contains(n.Body, want) && !strings.Contains(n.Subject, want) {
			t.Fatalf("missing %q in saved search email\nsubject=%s\nbody=%s", want, n.Subject, n.Body)
		}
	}
}

func TestJobAlertSavedSearchTelegram(t *testing.T) {
	v := repository.Job{ID: "vac-2", Title: "Senior Go", Company: "Acme", URL: "", Salary: 320000, Currency: "RUB"}
	n := jobAlertSavedSearchTelegram("https://app.example", 4242, "Senior Go remote", "/vacancies?stack=golang", v)
	if n.Channel != "telegram" || n.To != "4242" || n.Subject == "" {
		t.Fatalf("bad telegram notification: %+v", n)
	}
	for _, want := range []string{"Senior Go", "Acme", "320000", "Senior Go remote", "https://app.example/vacancies/vac-2", "https://app.example/vacancies?stack=golang"} {
		if !strings.Contains(n.Body, want) {
			t.Fatalf("missing %q in telegram body: %s", want, n.Body)
		}
	}
}

func TestJobAlertEmailLinkFallback(t *testing.T) {
	// Без http-ссылки на вакансию используем appURL.
	v := repository.Job{Title: "Go Dev", URL: "urn:aggregator:xxx"}
	n := jobAlertEmail("https://app.example/vacancies", "u@e.com", v, 70)

	if !strings.Contains(n.Body, "https://app.example/vacancies") {
		t.Errorf("ожидали фолбэк на appURL, body: %s", n.Body)
	}
	if strings.Contains(n.Body, "urn:aggregator") {
		t.Errorf("urn-заглушка не должна попадать в ссылку, body: %s", n.Body)
	}
}
