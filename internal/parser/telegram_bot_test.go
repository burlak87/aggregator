package parser

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"aggregator/internal/models"

	tgmodels "github.com/go-telegram/bot/models"
)

func TestExtractTelegramBotVacancies(t *testing.T) {
	updates := []*tgmodels.Update{
		{ChannelPost: &tgmodels.Message{
			ID:   42,
			Date: 1718000000,
			Text: "Golang Developer\nУдалёнка, от 250к",
			Chat: tgmodels.Chat{Username: "golangjobs"},
		}},
		// без текста — пропускается
		{ChannelPost: &tgmodels.Message{ID: 43, Chat: tgmodels.Chat{Username: "golangjobs"}}},
		// приватный канал без username — ссылку не построить, пропуск
		{ChannelPost: &tgmodels.Message{ID: 44, Text: "Job", Chat: tgmodels.Chat{}}},
	}

	out := ExtractTelegramBotVacancies(updates)
	if len(out) != 1 {
		t.Fatalf("expected 1 vacancy, got %d", len(out))
	}
	v := out[0].Values
	if v["title"] != "Golang Developer" {
		t.Errorf("title: %q", v["title"])
	}
	if v["url"] != "https://t.me/golangjobs/42" {
		t.Errorf("url: %q", v["url"])
	}
	if v["published_at"] == "" {
		t.Errorf("published_at empty")
	}
}

func TestTelegramBotParser_ParseHTTP(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"result":[
			{"update_id":1,"channel_post":{"message_id":7,"date":1718000000,"text":"Backend Engineer","chat":{"username":"jobs"}}}
		]}`))
	}))
	defer srv.Close()

	p := &TelegramBotParser{token: "test", apiBase: srv.URL, client: srv.Client()}
	out, err := p.Parse(models.SourceConfig{Name: "tg", BotToken: "test"})
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(out) != 1 || out[0].Values["url"] != "https://t.me/jobs/7" {
		t.Fatalf("unexpected result: %+v", out)
	}
}

func TestTelegramBotParser_NoToken(t *testing.T) {
	p := NewTelegramBotParser(models.SourceConfig{})
	if _, err := p.Parse(models.SourceConfig{Name: "x"}); err == nil {
		t.Fatal("expected error without token")
	}
}
