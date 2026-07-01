package parser

import "testing"

const habrFixture = `
<html><body>
<div class="vacancy-card">
  <div class="vacancy-card__title"><a class="vacancy-card__title-link" href="/vacancies/1000100">Golang-разработчик</a></div>
  <div class="vacancy-card__salary">от 250 000 ₽</div>
  <div class="vacancy-card__company"><a href="/companies/acme">Acme</a></div>
</div>
<div class="vacancy-card">
  <div class="vacancy-card__title"><a class="vacancy-card__title-link" href="/vacancies/1000200?from=search">Backend Go Engineer</a></div>
  <div class="vacancy-card__company"><a href="/companies/globex">Globex</a></div>
</div>
<div class="vacancy-card"><div class="other">без заголовка</div></div>
</body></html>`

func TestParseCardsHabr(t *testing.T) {
	jobs, err := ParseCards(habrFixture, CardSources["habr"])
	if err != nil {
		t.Fatalf("ParseCards: %v", err)
	}
	if len(jobs) != 2 {
		t.Fatalf("ожидали 2 вакансии (3-я без заголовка пропущена), got %d", len(jobs))
	}

	j := jobs[0]
	if j.Title != "Golang-разработчик" || j.Company != "Acme" {
		t.Errorf("job0: %+v", j)
	}
	if j.URL != "https://career.habr.com/vacancies/1000100" {
		t.Errorf("url0 (абсолютный): %s", j.URL)
	}
	if j.Salary != 250000 || j.Currency != "RUR" {
		t.Errorf("salary0: %d %s", j.Salary, j.Currency)
	}
	if j.Source != "career.habr.com" {
		t.Errorf("source: %s", j.Source)
	}
	// у второй карточки query-параметры срезаны
	if jobs[1].URL != "https://career.habr.com/vacancies/1000200" {
		t.Errorf("url1: %s", jobs[1].URL)
	}
}

const geekjobFixture = `
<html><body>
<li class="collection-item avatar">
  <a href="/vacancy/aaa111"><img class="vacancy-list-logo"></a>
  <p class="truncate"><strong><a href="/vacancy/aaa111" class="title truncate">Senior Go Developer (remote)</a></strong></p>
  <p class="truncate company-name"><a href="/vacancy/aaa111">NEWHR</a></p>
</li>
<li class="collection-item avatar"><a href="https://article.example">статья без вакансии</a></li>
</body></html>`

func TestParseCardsGeekjob(t *testing.T) {
	jobs, err := ParseCards(geekjobFixture, CardSources["geekjob"])
	if err != nil {
		t.Fatalf("ParseCards: %v", err)
	}
	if len(jobs) != 1 {
		t.Fatalf("ожидали 1 вакансию (статья пропущена), got %d", len(jobs))
	}
	if jobs[0].Title != "Senior Go Developer (remote)" || jobs[0].Company != "NEWHR" {
		t.Errorf("geekjob job: %+v", jobs[0])
	}
	if jobs[0].URL != "https://geekjob.ru/vacancy/aaa111" {
		t.Errorf("geekjob url: %s", jobs[0].URL)
	}
}

func TestNewCardParserUnknown(t *testing.T) {
	if _, err := NewCardParser("unknown"); err == nil {
		t.Fatal("ожидали ошибку для неизвестного источника")
	}
}
