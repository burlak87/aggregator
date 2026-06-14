package service

import (
	"context"
	"log"

	"aggregator/internal/repository"
)

// WeeklyDigest рассылает еженедельную подборку вакансий подписчикам.
type WeeklyDigest struct {
	users  *repository.UserRepo
	jobs   *repository.JobRepo
	queue  *MailQueue
	appURL string
}

func NewWeeklyDigest(users *repository.UserRepo, jobs *repository.JobRepo, queue *MailQueue, appURL string) *WeeklyDigest {
	if appURL == "" {
		appURL = "http://localhost:5173"
	}
	return &WeeklyDigest{users: users, jobs: jobs, queue: queue, appURL: appURL}
}

// Run ставит письма с подборкой в очередь для всех подписчиков weekly_vacancies.
// Возвращает количество поставленных писем.
func (d *WeeklyDigest) Run(ctx context.Context) (int, error) {
	subs, err := d.users.ListWeeklySubscribers(ctx)
	if err != nil {
		return 0, err
	}

	jobs, err := d.jobs.ListVisible(ctx, 5)
	if err != nil {
		return 0, err
	}
	briefs := make([]VacancyBrief, 0, len(jobs))
	for _, j := range jobs {
		briefs = append(briefs, VacancyBrief{Title: j.Title, Company: j.Company, URL: j.URL})
	}

	subject, body, err := RenderWeeklyVacancies(briefs, d.appURL)
	if err != nil {
		return 0, err
	}

	queued := 0
	for _, s := range subs {
		err := d.queue.Enqueue(ctx, Notification{Channel: "email", To: s.Email, Subject: subject, Body: body})
		if err != nil {
			log.Printf("weekly: enqueue %s: %v", s.Email, err)
			continue
		}
		queued++
	}
	log.Printf("weekly: queued %d digests", queued)
	return queued, nil
}
