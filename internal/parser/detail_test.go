package parser

import "testing"

func TestParseHHDetails(t *testing.T) {
	html := `
	<html><body>
	  <div data-qa="vacancy-description"><p>Пишем сервисы на Go.</p><p>Требования: опыт от 3 лет.</p></div>
	  <div><span data-qa="skills-element">Golang</span><span data-qa="skills-element">PostgreSQL</span></div>
	</body></html>`

	d, err := ParseVacancyDetails("https://hh.ru/vacancy/123", html)
	if err != nil {
		t.Fatalf("ParseVacancyDetails: %v", err)
	}
	if d.Description == "" || !contains(d.Skills, "Golang") || !contains(d.Skills, "PostgreSQL") {
		t.Errorf("unexpected details: %+v", d)
	}
	if d.Requirements == "" {
		t.Errorf("requirements must be extracted from 'Требования:' block")
	}
}

func TestParseHabrDetails(t *testing.T) {
	html := `
	<html><body>
	  <div class="vacancy-description__text">Разработка backend на Go.</div>
	  <script>var data = {"skills":[{"title":"Golang","href":"/vacancies/skills/golang"},{"title":"Docker","href":"/vacancies/skills/docker"}]};</script>
	</body></html>`

	d, err := ParseVacancyDetails("https://career.habr.com/vacancies/1000000001", html)
	if err != nil {
		t.Fatalf("ParseVacancyDetails: %v", err)
	}
	if d.Description != "Разработка backend на Go." {
		t.Errorf("description: %q", d.Description)
	}
	if len(d.Skills) != 2 || d.Skills[0] != "Golang" || d.Skills[1] != "Docker" {
		t.Errorf("skills: %v", d.Skills)
	}
}

func TestParseVacancyDetailsUnsupported(t *testing.T) {
	if _, err := ParseVacancyDetails("https://example.com/job/1", "<html></html>"); err == nil {
		t.Fatal("expected error for unsupported source")
	}
}

func TestFetchVacancyDetailsUnavailable(t *testing.T) {
	// несуществующий хост: не должно быть паники, поля пустые, ошибка возвращается
	d, err := FetchVacancyDetails("https://hh.ru.invalid-host.test/vacancy/1")
	if err == nil {
		t.Fatal("expected fetch error")
	}
	if d.Description != "" || len(d.Skills) != 0 {
		t.Errorf("details must be empty on error: %+v", d)
	}
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
