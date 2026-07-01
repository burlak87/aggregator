package service

import (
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
