package service

import (
	"strings"
	"testing"
)

func TestRenderCoverLetterDefaultTemplate(t *testing.T) {
	q := map[string]string{
		"full_name": "Иван Петров",
		"phone":     "+7 900 000-00-00",
		"about":     "5 лет пишу на Go.",
	}
	out := RenderCoverLetter(q, "Go Developer", "Acme")

	for _, want := range []string{"Go Developer", "в компании «Acme»", "Иван Петров", "+7 900 000-00-00", "5 лет пишу на Go."} {
		if !strings.Contains(out, want) {
			t.Errorf("в письме нет %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "{") {
		t.Errorf("остались незаменённые плейсхолдеры:\n%s", out)
	}
}

func TestRenderCoverLetterCustomTemplateAndEmptyCompany(t *testing.T) {
	q := map[string]string{"cover_template": "Хочу к вам на «{title}»{company_phrase}!"}
	out := RenderCoverLetter(q, "QA", "")
	if out != "Хочу к вам на «QA»!" {
		t.Errorf("unexpected: %q", out)
	}
}

func TestBuildAutofillForm(t *testing.T) {
	q := map[string]string{
		"full_name":          "Иван",
		"phone":              "+7 900",
		"city":               "Минск",
		"salary_expectation": "3000 USD",
	}
	f := BuildAutofillForm(q, "ivan@example.com", "Go Dev", "Acme")

	if f.Fields["email"] != "ivan@example.com" {
		t.Errorf("email = %q", f.Fields["email"])
	}
	if f.Fields["city"] != "Минск" || f.Fields["salary_expectation"] != "3000 USD" {
		t.Errorf("fields: %+v", f.Fields)
	}
	if !strings.Contains(f.CoverLetter, "Go Dev") {
		t.Errorf("cover letter без названия вакансии: %s", f.CoverLetter)
	}
}
