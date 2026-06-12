package helpers

import (
	"testing"

	"aggregator/internal/models"
)

const listHTML = `
<html><body>
  <div class="vacancy-card">
    <h2 class="title">Go Developer</h2>
    <span class="company">Acme</span>
    <a class="link" href="https://example.com/jobs/1">open</a>
  </div>
  <div class="vacancy-card">
    <h2 class="title">Backend Engineer</h2>
    <span class="company">Globex</span>
    <a class="link" href="https://example.com/jobs/2">open</a>
  </div>
</body></html>`

var listFields = []models.FieldConfig{
	{Name: "title", Selectors: []string{".title"}, Required: true},
	{Name: "company", Selectors: []string{".company"}},
	{Name: "url", Selectors: []string{".link"}, Attr: "href"},
}

func TestExtractListWithGoqueryTwoCards(t *testing.T) {
	vacancies, err := ExtractListWithGoquery(listHTML, ".vacancy-card", listFields)
	if err != nil {
		t.Fatalf("ExtractListWithGoquery: %v", err)
	}
	if len(vacancies) != 2 {
		t.Fatalf("expected 2 vacancies, got %d", len(vacancies))
	}

	want := []map[string]string{
		{"title": "Go Developer", "company": "Acme", "url": "https://example.com/jobs/1"},
		{"title": "Backend Engineer", "company": "Globex", "url": "https://example.com/jobs/2"},
	}
	for i, w := range want {
		for k, v := range w {
			if got := vacancies[i].Values[k]; got != v {
				t.Errorf("vacancy %d, field %s: want %q, got %q", i, k, v, got)
			}
		}
	}
}

func TestExtractWithGoquerySingleResult(t *testing.T) {
	detailHTML := `
	<html><body>
	  <h1 class="title">Go Developer</h1>
	  <div class="description">Пишем сервисы на Go</div>
	</body></html>`

	fields := []models.FieldConfig{
		{Name: "title", Selectors: []string{".title"}, Required: true},
		{Name: "description", Selectors: []string{".description"}},
	}

	vacancies, err := ExtractWithGoquery(detailHTML, fields)
	if err != nil {
		t.Fatalf("ExtractWithGoquery: %v", err)
	}
	if len(vacancies) != 1 {
		t.Fatalf("expected exactly 1 vacancy, got %d", len(vacancies))
	}

	v := vacancies[0].Values
	if v["title"] != "Go Developer" || v["description"] != "Пишем сервисы на Go" {
		t.Errorf("unexpected values: %+v", v)
	}
}

func TestExtractWithGoqueryRequiredMissing(t *testing.T) {
	_, err := ExtractWithGoquery(`<html><body></body></html>`, []models.FieldConfig{
		{Name: "title", Selectors: []string{".title"}, Required: true},
	})
	if err == nil {
		t.Fatal("expected error for missing required field")
	}
}

func TestExtractListSkipsInvalidCards(t *testing.T) {
	html := `
	<div class="card"><h2 class="title">Valid</h2></div>
	<div class="card"><span class="other">no title</span></div>`

	vacancies, err := ExtractListWithGoquery(html, ".card", []models.FieldConfig{
		{Name: "title", Selectors: []string{".title"}, Required: true},
	})
	if err != nil {
		t.Fatalf("ExtractListWithGoquery: %v", err)
	}
	if len(vacancies) != 1 || vacancies[0].Values["title"] != "Valid" {
		t.Fatalf("expected 1 valid vacancy, got %+v", vacancies)
	}
}
