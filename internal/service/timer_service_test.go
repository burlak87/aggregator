package service

import (
	"testing"

	"aggregator/internal/models"
)

func TestParseSalary(t *testing.T) {
	cases := map[string]int{
		"от 150 000 ₽":          150000,
		"150 000 – 200 000 ₽":   150000,
		"100000":                100000,
		"з/п не указана":        0,
		"до 90 000 руб":         90000,
		"3 500 $":          3500, // неразрывный пробел
	}
	for in, want := range cases {
		if got := parseSalary(in); got != want {
			t.Errorf("parseSalary(%q) = %d, want %d", in, got, want)
		}
	}
}

func TestVacancyMapToJob(t *testing.T) {
	job := vacancyMapToJob("hh.ru", models.VacancyMap{Values: map[string]string{
		"title":       "Go Developer",
		"company":     "Acme",
		"url":         "https://hh.ru/vacancy/1",
		"salary":      "от 200 000 ₽",
		"description": "desc",
	}})

	if job.Source != "hh.ru" || job.Title != "Go Developer" || job.Company != "Acme" {
		t.Errorf("unexpected job: %+v", job)
	}
	if job.URL != "https://hh.ru/vacancy/1" || job.Salary != 200000 {
		t.Errorf("url/salary: %s / %d", job.URL, job.Salary)
	}
}
