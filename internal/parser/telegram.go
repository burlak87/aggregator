package parser

import (
	"fmt"
	"strings"
	"time"

	"aggregator/internal/helpers"
	"aggregator/internal/repository"

	"github.com/PuerkitoBio/goquery"
)

// TelegramChannelParser парсит публичную веб-превью страницу канала (t.me/s/<channel>).
type TelegramChannelParser struct {
	BaseURL string
}

func NewTelegramChannelParser() *TelegramChannelParser {
	return &TelegramChannelParser{BaseURL: "https://t.me"}
}

// Parse загружает и разбирает страницу канала.
func (p *TelegramChannelParser) Parse(channel string) ([]repository.Job, error) {
	channel = strings.TrimPrefix(strings.TrimSpace(channel), "@")
	if channel == "" {
		return nil, fmt.Errorf("empty channel")
	}

	html, err := helpers.FetchWithColly(fmt.Sprintf("%s/s/%s", p.BaseURL, channel))
	if err != nil {
		return nil, fmt.Errorf("fetch telegram channel %s: %w", channel, err)
	}
	return ParseTelegramChannel(html, channel)
}

// ParseTelegramChannel извлекает сообщения-вакансии из HTML страницы канала.
func ParseTelegramChannel(html, channel string) ([]repository.Job, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil, err
	}

	var jobs []repository.Job
	doc.Find(".tgme_widget_message").Each(func(_ int, msg *goquery.Selection) {
		text := strings.TrimSpace(msg.Find(".tgme_widget_message_text").First().Text())
		if text == "" {
			return // сервисные сообщения без текста пропускаем
		}

		title := firstLine(text)
		if title == "" {
			return
		}

		// постоянная ссылка на сообщение: data-post="channel/N"
		url := messagePermalink(msg, channel)
		if url == "" {
			return
		}

		job := repository.Job{
			Source:    channel,
			Title:     truncate(title, 250),
			URL:       url,
			Published: messageDate(msg),
		}
		// первая внешняя ссылка из текста — кладём в метаданные (ссылка на отклик)
		if link := firstExternalLink(msg); link != "" {
			job.Metadata = map[string]string{"link": link}
		}
		jobs = append(jobs, job)
	})

	return jobs, nil
}

func firstLine(text string) string {
	for _, line := range strings.Split(text, "\n") {
		if l := strings.TrimSpace(line); l != "" {
			return l
		}
	}
	return ""
}

func messagePermalink(msg *goquery.Selection, channel string) string {
	post, ok := msg.Attr("data-post")
	if !ok || post == "" {
		return ""
	}
	return "https://t.me/" + post
}

func messageDate(msg *goquery.Selection) time.Time {
	dt, ok := msg.Find("time[datetime]").First().Attr("datetime")
	if !ok {
		return time.Time{}
	}
	t, err := time.Parse(time.RFC3339, dt)
	if err != nil {
		return time.Time{}
	}
	return t
}

func firstExternalLink(msg *goquery.Selection) string {
	var link string
	msg.Find(".tgme_widget_message_text a[href]").EachWithBreak(func(_ int, a *goquery.Selection) bool {
		href, _ := a.Attr("href")
		if href != "" && !strings.Contains(href, "t.me/") && strings.HasPrefix(href, "http") {
			link = href
			return false
		}
		return true
	})
	return link
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}
