package service

import (
	"strings"
	"testing"

	"aggregator/internal/models"
	"aggregator/internal/repository"
)

func TestStatusChangeEmail(t *testing.T) {
	view := &repository.ApplicationView{
		VacancyTitle:   "Senior Go Developer",
		VacancyCompany: "Acme",
	}

	n := statusChangeEmail("https://app.example/tracker", "user@example.com", view, models.StatusInterview)

	if n.Channel != "email" || n.To != "user@example.com" {
		t.Errorf("неверный канал/адрес: %+v", n)
	}
	if !strings.Contains(n.Subject, "Собеседование") {
		t.Errorf("в теме должен быть человекочитаемый статус, получили %q", n.Subject)
	}
	for _, want := range []string{"Senior Go Developer", "Acme", "Собеседование", "https://app.example/tracker"} {
		if !strings.Contains(n.Body, want) {
			t.Errorf("в теле письма нет %q\nbody: %s", want, n.Body)
		}
	}
}

func TestStatusChangeEmailFallbacks(t *testing.T) {
	// Пустой заголовок вакансии и без appURL/компании — письмо всё равно валидно.
	view := &repository.ApplicationView{}
	n := statusChangeEmail("", "u@e.com", view, "weird-status")

	if !strings.Contains(n.Body, "вакансия") {
		t.Errorf("ожидали запасной заголовок 'вакансия', body: %s", n.Body)
	}
	if strings.Contains(n.Body, "href") {
		t.Errorf("без appURL не должно быть ссылки, body: %s", n.Body)
	}
	// Неизвестный статус выводится как есть.
	if !strings.Contains(n.Subject, "weird-status") {
		t.Errorf("неизвестный статус должен выводиться как есть, subject: %s", n.Subject)
	}
}
