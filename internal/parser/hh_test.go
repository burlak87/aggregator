package parser

import "testing"

func TestParseHHSalary(t *testing.T) {
	cases := []struct {
		text     string
		min, max int
		currency string
	}{
		{"150 000 – 200 000 ₽ за месяц", 150000, 200000, "RUR"},
		{"от 150 000 ₽", 150000, 0, "RUR"},
		{"до 90 000 ₽ на руки", 0, 90000, "RUR"},
		{"от 3 500 до 5 000 $", 3500, 5000, "USD"},
		{"до 2 000 €", 0, 2000, "EUR"},
		{"зарплата не указана", 0, 0, ""},
		{"150 000 – 200 000 ₽", 150000, 200000, "RUR"},
	}

	for _, c := range cases {
		min, max, cur := ParseHHSalary(c.text)
		if min != c.min || max != c.max || cur != c.currency {
			t.Errorf("ParseHHSalary(%q) = (%d, %d, %q), want (%d, %d, %q)",
				c.text, min, max, cur, c.min, c.max, c.currency)
		}
	}
}

const hhPageHTML = `
<html><body>
<div data-qa="vacancy-serp__vacancy">
  <a data-qa="serp-item__title" href="/vacancy/111?from=search"><span data-qa="serp-item__title-text">Go Developer</span></a>
  <span>150 000 – 200 000 ₽</span>
  <div data-qa="vacancy-serp__vacancy-employer">Acme</div>
  <div data-qa="vacancy-serp__vacancy-address">Москва</div>
</div>
<div data-qa="vacancy-serp__vacancy vacancy-serp-item_clickme">
  <a data-qa="serp-item__title" href="https://hh.ru/vacancy/222?utm=x">Backend Engineer (Go)</a>
  <span>от 250 000 ₽</span>
  <div data-qa="vacancy-serp__vacancy-employer">Globex</div>
  <div data-qa="vacancy-serp__vacancy-address">Санкт-Петербург</div>
</div>
<div data-qa="vacancy-serp__vacancy">
  <a data-qa="serp-item__title" href="/vacancy/333">No Salary Job</a>
  <div data-qa="vacancy-serp__vacancy-employer">NoPay Inc</div>
</div>
</body></html>`

func TestParseHHSearchPage(t *testing.T) {
	jobs, err := ParseHHSearchPage(hhPageHTML, "https://hh.ru")
	if err != nil {
		t.Fatalf("ParseHHSearchPage: %v", err)
	}
	if len(jobs) != 3 {
		t.Fatalf("expected 3 jobs, got %d", len(jobs))
	}

	j := jobs[0]
	if j.Title != "Go Developer" || j.Company != "Acme" || j.Location != "Москва" {
		t.Errorf("job 0: %+v", j)
	}
	if j.URL != "https://hh.ru/vacancy/111" {
		t.Errorf("job 0 url: %s", j.URL)
	}
	if j.Salary != 150000 || j.SalaryMax != 200000 || j.Currency != "RUR" {
		t.Errorf("job 0 salary: %d-%d %s", j.Salary, j.SalaryMax, j.Currency)
	}

	if jobs[1].URL != "https://hh.ru/vacancy/222" || jobs[1].Salary != 250000 {
		t.Errorf("job 1: %+v", jobs[1])
	}

	if jobs[2].Salary != 0 || jobs[2].SalaryMax != 0 || jobs[2].Currency != "" {
		t.Errorf("job 2 must have no salary: %+v", jobs[2])
	}
}

func TestRandomUserAgentRotation(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 200; i++ {
		seen[RandomUserAgent()] = true
	}
	if len(seen) < 5 {
		t.Errorf("expected rotation across UA pool, got %d unique", len(seen))
	}
}
