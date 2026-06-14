package bot

import (
	"strings"
	"testing"

	"aggregator/internal/repository"
)

func TestFormatVacancyCard(t *testing.T) {
	text, markup := formatVacancyCard(repository.Job{
		Title:     "Senior Go Developer",
		Company:   "Acme",
		Location:  "Москва",
		URL:       "https://hh.ru/vacancy/1",
		Salary:    250000,
		SalaryMax: 350000,
		Currency:  "RUR",
		Skills:    []string{"Golang", "PostgreSQL", "Kafka", "Docker", "Redis", "K8s"},
	})

	for _, want := range []string{"Senior Go Developer", "Acme", "Москва", "250000", "350000"} {
		if !strings.Contains(text, want) {
			t.Errorf("в карточке нет %q: %s", want, text)
		}
	}
	// не более 5 навыков
	if strings.Contains(text, "K8s") {
		t.Errorf("навыки должны быть ограничены 5: %s", text)
	}

	if markup == nil || len(markup.InlineKeyboard) == 0 {
		t.Fatal("ожидали inline-кнопку")
	}
	btn := markup.InlineKeyboard[0][0]
	if btn.Text != "Открыть" || btn.URL != "https://hh.ru/vacancy/1" {
		t.Errorf("кнопка 'Открыть' некорректна: %+v", btn)
	}
}

func TestFormatVacancyCardNoSalaryNoURL(t *testing.T) {
	text, markup := formatVacancyCard(repository.Job{Title: "Job", Company: ""})
	if !strings.Contains(text, "Job") {
		t.Errorf("нет заголовка: %s", text)
	}
	if markup != nil {
		t.Error("без url не должно быть кнопки")
	}
}

func TestSalaryLine(t *testing.T) {
	cases := map[string]repository.Job{
		"💰 250000–350000 RUR": {Salary: 250000, SalaryMax: 350000, Currency: "RUR"},
		"💰 от 200000 USD":     {Salary: 200000, Currency: "USD"},
		"💰 до 90000 EUR":      {SalaryMax: 90000, Currency: "EUR"},
		"":                    {},
	}
	for want, j := range cases {
		if got := salaryLine(j); got != want {
			t.Errorf("salaryLine = %q, want %q", got, want)
		}
	}
}
