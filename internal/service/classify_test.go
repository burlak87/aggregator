package service

import (
	"testing"

	"aggregator/internal/repository"
)

func TestClassifySpecialization(t *testing.T) {
	cases := []struct {
		title string
		want  string
	}{
		{"Senior Golang разработчик", "development"},
		{"Frontend Developer (Vue)", "development"},
		{"QA Engineer", "qa"},
		{"Инженер по автотестированию", "qa"},
		{"DevOps Engineer", "devops"},
		{"Продуктовый дизайнер", "design"},
		{"UX/UI Designer", "design"},
		{"3D-моделлер", "modeling"},
		{"Бизнес-аналитик", "analytics"},
		{"Data Engineer", "data"},
		{"Product Manager", "management"},
		{"Руководитель отдела продаж", "management"},
		{"Маркетолог", "marketing"},
		{"IT-рекрутер", "hr"},
		{"Специалист поддержки", "support"},
		{"Повар-сушист", ""},
	}
	for _, c := range cases {
		if got := ClassifySpecialization(c.title); got != c.want {
			t.Errorf("ClassifySpecialization(%q) = %q, want %q", c.title, got, c.want)
		}
	}
}

func TestClassifyIndustry(t *testing.T) {
	cases := []struct {
		text string
		want string
	}{
		{"Go-разработчик в Тинькофф Банк", "fintech"},
		{"Backend developer, криптобиржа", "crypto"},
		{"Unity Developer в игровую студию", "gamedev"},
		{"Разработчик маркетплейса", "ecommerce"},
		{"Backend в онлайн-школу, EdTech", "edtech"},
		{"Инженер, телемедицинский сервис", "healthtech"},
		{"Golang в аутсорс-компанию", "it_services"},
		{"Просто вакансия без указания сферы", ""},
	}
	for _, c := range cases {
		if got := ClassifyIndustry(c.text); got != c.want {
			t.Errorf("ClassifyIndustry(%q) = %q, want %q", c.text, got, c.want)
		}
	}
}

func TestDetectRelocation(t *testing.T) {
	cases := []struct {
		text string
		want bool
	}{
		{"Помогаем с релокацией в Ереван", true},
		{"Relocation package included", true},
		{"Визовая поддержка и оплата переезда", true},
		{"Удалённая работа из любой точки", false},
		{"", false},
	}
	for _, c := range cases {
		if got := DetectRelocation(c.text); got != c.want {
			t.Errorf("DetectRelocation(%q) = %v, want %v", c.text, got, c.want)
		}
	}
}

func TestClassifyJobsFillsNewFields(t *testing.T) {
	jobs := []repository.Job{
		{Title: "Senior QA Engineer"},
		{Title: "Разработчик Go в финтех-стартап", Description: "Поможем с релокацией"},
	}
	classifyJobs(jobs)

	if jobs[0].Specialization != "qa" {
		t.Errorf("jobs[0].Specialization = %q, want qa", jobs[0].Specialization)
	}
	if jobs[1].Specialization != "development" {
		t.Errorf("jobs[1].Specialization = %q, want development", jobs[1].Specialization)
	}
	if jobs[1].Industry != "fintech" {
		t.Errorf("jobs[1].Industry = %q, want fintech", jobs[1].Industry)
	}
	if !jobs[1].Relocation {
		t.Error("jobs[1].Relocation = false, want true")
	}
}
