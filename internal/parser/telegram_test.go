package parser

import "testing"

const tgChannelHTML = `
<html><body>
<div class="tgme_widget_message" data-post="jobs/101">
  <div class="tgme_widget_message_text js-message_text">
    Senior Go Developer в Acme
    Удалёнка, 300-400к. Откликаться: <a href="https://acme.example/jobs/1">тут</a> или <a href="https://t.me/acme_hr">@acme_hr</a>
  </div>
  <div class="tgme_widget_message_footer">
    <a class="tgme_widget_message_date" href="https://t.me/jobs/101">
      <time datetime="2026-06-10T12:00:00+00:00">12:00</time>
    </a>
  </div>
</div>
<div class="tgme_widget_message" data-post="jobs/102">
  <div class="tgme_widget_message_text js-message_text">Backend Engineer (Go)</div>
  <div class="tgme_widget_message_footer">
    <a class="tgme_widget_message_date" href="https://t.me/jobs/102">
      <time datetime="2026-06-11T09:30:00+00:00">09:30</time>
    </a>
  </div>
</div>
<div class="tgme_widget_message" data-post="jobs/103">
  <div class="tgme_widget_message_text js-message_text"></div>
</div>
</body></html>`

func TestParseTelegramChannel(t *testing.T) {
	jobs, err := ParseTelegramChannel(tgChannelHTML, "jobs")
	if err != nil {
		t.Fatalf("ParseTelegramChannel: %v", err)
	}
	// сообщение без текста (103) пропускается
	if len(jobs) != 2 {
		t.Fatalf("ожидали 2 вакансии, got %d", len(jobs))
	}

	j := jobs[0]
	if j.Title != "Senior Go Developer в Acme" {
		t.Errorf("title (первая строка): %q", j.Title)
	}
	if j.URL != "https://t.me/jobs/101" {
		t.Errorf("url (permalink): %q", j.URL)
	}
	if j.Source != "jobs" {
		t.Errorf("source: %q", j.Source)
	}
	if j.Published.IsZero() || j.Published.Year() != 2026 {
		t.Errorf("published_at не распарсился: %v", j.Published)
	}
	if j.Metadata["link"] != "https://acme.example/jobs/1" {
		t.Errorf("внешняя ссылка (не t.me): %q", j.Metadata["link"])
	}

	if jobs[1].Title != "Backend Engineer (Go)" || jobs[1].URL != "https://t.me/jobs/102" {
		t.Errorf("вторая вакансия: %+v", jobs[1])
	}
}
