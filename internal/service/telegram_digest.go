package service

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"strings"

	"aggregator/internal/repository"
)

// digestLimit — сколько вакансий включать в одно уведомление.
const digestLimit = 5

// TelegramDigest рассылает подписчикам подборку новых вакансий в Telegram.
type TelegramDigest struct {
	users  *repository.UserRepo
	jobs   *repository.JobRepo
	sender Sender
	appURL string
}

func NewTelegramDigest(users *repository.UserRepo, jobs *repository.JobRepo, sender Sender, appURL string) *TelegramDigest {
	if appURL == "" {
		appURL = "http://localhost:5173"
	}
	return &TelegramDigest{users: users, jobs: jobs, sender: sender, appURL: appURL}
}

// Run отправляет подборку всем подписчикам с привязанным telegram_id.
// Возвращает количество отправленных уведомлений.
func (d *TelegramDigest) Run(ctx context.Context) (int, error) {
	subs, err := d.users.ListTelegramSubscribers(ctx)
	if err != nil {
		return 0, err
	}

	jobs, err := d.jobs.ListVisible(ctx, digestLimit)
	if err != nil {
		return 0, err
	}
	if len(jobs) == 0 {
		log.Printf("telegram digest: нет вакансий для рассылки")
		return 0, nil
	}

	briefs := make([]VacancyBrief, 0, len(jobs))
	for _, j := range jobs {
		briefs = append(briefs, VacancyBrief{Title: j.Title, Company: j.Company, URL: j.URL})
	}
	body := renderTelegramDigest(briefs, d.appURL)

	sent := 0
	for _, s := range subs {
		n := Notification{
			Channel: "telegram",
			To:      strconv.FormatInt(s.TelegramID, 10),
			Subject: "🆕 Новые вакансии для вас",
			Body:    body,
		}
		if err := d.sender.Send(n); err != nil {
			log.Printf("telegram digest: send to %d: %v", s.TelegramID, err)
			continue
		}
		sent++
	}
	log.Printf("telegram digest: sent %d notifications", sent)
	return sent, nil
}

// renderTelegramDigest собирает Markdown-сообщение со списком вакансий
// (ссылка «Открыть» на каждой) и ссылкой «Все вакансии» в конце.
func renderTelegramDigest(briefs []VacancyBrief, appURL string) string {
	var b strings.Builder
	for i, v := range briefs {
		company := v.Company
		if company == "" {
			company = "—"
		}
		fmt.Fprintf(&b, "%d. %s · %s\n[Открыть](%s)\n\n", i+1, v.Title, company, v.URL)
	}
	fmt.Fprintf(&b, "[Все вакансии](%s)", appURL)
	return b.String()
}
