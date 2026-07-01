package service

import (
	"strings"
	"testing"

	"aggregator/pkg/config"
)

func TestRenderWeeklyVacancies(t *testing.T) {
	subject, body, err := RenderWeeklyVacancies([]VacancyBrief{
		{Title: "Go Developer", Company: "Acme", URL: "https://hh.ru/vacancy/1"},
		{Title: "Backend Engineer", Company: "Globex", URL: "https://hh.ru/vacancy/2"},
	}, "https://app.example")
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if subject == "" {
		t.Error("пустая тема")
	}
	for _, want := range []string{"Go Developer", "Acme", "https://hh.ru/vacancy/1", "Все вакансии"} {
		if !strings.Contains(body, want) {
			t.Errorf("в письме нет %q", want)
		}
	}
}

func TestRenderStatusChange(t *testing.T) {
	_, body, err := RenderStatusChange("Go Developer", "Acme", "interview")
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if !strings.Contains(body, "interview") || !strings.Contains(body, "Go Developer") {
		t.Errorf("письмо о статусе некорректно: %s", body)
	}
}

func TestRenderFollowUp(t *testing.T) {
	_, body, err := RenderFollowUp("Go Developer", "Acme", 7)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if !strings.Contains(body, "7") || !strings.Contains(body, "Go Developer") {
		t.Errorf("follow-up письмо некорректно: %s", body)
	}
}

func TestSMTPSenderNotConfigured(t *testing.T) {
	s := NewSMTPSender(config.SMTPConfig{})
	if s.Configured() {
		t.Error("пустой конфиг не должен считаться настроенным")
	}
	if err := s.Send(Notification{To: "x@y.z", Subject: "t", Body: "b"}); err == nil {
		t.Error("отправка без настроек должна возвращать ошибку")
	}
}
