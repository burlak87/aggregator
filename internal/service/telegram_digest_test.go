package service

import (
	"strings"
	"testing"
)

func TestRenderTelegramDigest(t *testing.T) {
	briefs := []VacancyBrief{
		{Title: "Go Developer", Company: "Acme", URL: "https://example.com/1"},
		{Title: "Backend", Company: "", URL: "https://example.com/2"},
	}
	out := renderTelegramDigest(briefs, "https://app.test")

	if !strings.Contains(out, "Go Developer · Acme") {
		t.Errorf("missing first vacancy: %q", out)
	}
	if !strings.Contains(out, "[Открыть](https://example.com/1)") {
		t.Errorf("missing Открыть link: %q", out)
	}
	if !strings.Contains(out, "Backend · —") {
		t.Errorf("empty company should render dash: %q", out)
	}
	if !strings.Contains(out, "[Все вакансии](https://app.test)") {
		t.Errorf("missing Все вакансии link: %q", out)
	}
}
