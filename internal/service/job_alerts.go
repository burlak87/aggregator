package service

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"aggregator/internal/repository"

	"github.com/redis/go-redis/v9"
)

const (
	defaultAlertThreshold = 60                  // мин. совпадение по навыкам, %
	alertScanLimit        = 200                 // сколько свежих вакансий просматриваем за прогон
	alertsPerUserPerRun   = 10                  // защита от cold-start флуда
	alertDedupTTL         = 30 * 24 * time.Hour // одна вакансия — один алерт на пользователя
)

// JobAlertService рассылает подписчикам мгновенные алерты о свежих вакансиях,
// которые хорошо совпадают с их резюме. Дедуп — через Redis (SETNX по паре
// пользователь+вакансия), чтобы не слать одно и то же повторно.
type JobAlertService struct {
	users     *repository.UserRepo
	resumes   *repository.ResumeRepo
	jobs      *repository.JobRepo
	queue     *MailQueue
	rdb       *redis.Client
	appURL    string
	threshold float64
}

func NewJobAlertService(users *repository.UserRepo, resumes *repository.ResumeRepo, jobs *repository.JobRepo, queue *MailQueue, rdb *redis.Client, appURL string, threshold int) *JobAlertService {
	th := float64(threshold)
	if threshold <= 0 {
		th = defaultAlertThreshold
	}
	return &JobAlertService{users: users, resumes: resumes, jobs: jobs, queue: queue, rdb: rdb, appURL: appURL, threshold: th}
}

// RunOnce матчит свежие не-теневые вакансии с резюме подписчиков и ставит алерты
// в очередь. Требует Redis (дедуп) и MailQueue — иначе no-op. Возвращает число
// поставленных в очередь писем.
func (s *JobAlertService) RunOnce(ctx context.Context) (int, error) {
	if s.rdb == nil || s.queue == nil {
		return 0, nil
	}

	recent, err := s.jobs.ListVisible(ctx, alertScanLimit)
	if err != nil {
		return 0, err
	}
	if len(recent) == 0 {
		return 0, nil
	}

	subs, err := s.users.ListWeeklySubscribers(ctx)
	if err != nil {
		return 0, err
	}

	sent := 0
	for _, sub := range subs {
		if ctx.Err() != nil {
			break
		}
		resume, err := s.resumes.GetPrimaryByUser(ctx, sub.ID)
		if err != nil || resume == nil || len(resume.ParsedSkills) == 0 {
			continue
		}

		perUser := 0
		for i := range recent {
			if perUser >= alertsPerUserPerRun {
				break
			}
			v := recent[i]
			if len(v.Skills) == 0 {
				continue
			}
			score := MatchSkills(resume.ParsedSkills, v.Skills).Score
			if score < s.threshold {
				continue
			}
			// Дедуп помечаем только когда действительно решили слать алерт.
			isNew, err := s.rdb.SetNX(ctx, alertDedupKey(sub.ID, v.ID), 1, alertDedupTTL).Result()
			if err != nil || !isNew {
				continue
			}
			if err := s.queue.Enqueue(ctx, jobAlertEmail(s.appURL, sub.Email, v, int(score))); err != nil {
				log.Printf("job alert: enqueue to %s: %v", sub.Email, err)
				continue
			}
			perUser++
			sent++
		}
	}

	log.Printf("job alerts: subscribers=%d recent=%d sent=%d", len(subs), len(recent), sent)
	return sent, nil
}

func alertDedupKey(userID, vacancyID string) string {
	return "alerts:sent:" + userID + ":" + vacancyID
}

// jobAlertEmail собирает письмо-алерт о подходящей вакансии (чистая функция — тестируется без БД).
func jobAlertEmail(appURL, to string, v repository.Job, score int) Notification {
	title := strings.TrimSpace(v.Title)
	if title == "" {
		title = "Новая вакансия"
	}
	subject := fmt.Sprintf("Новая подходящая вакансия (%d%%): %s", score, title)

	var b strings.Builder
	b.WriteString("<h2>Нашлась подходящая вакансия</h2>")
	fmt.Fprintf(&b, "<p><b>%s</b>", title)
	if c := strings.TrimSpace(v.Company); c != "" {
		fmt.Fprintf(&b, " — %s", c)
	}
	b.WriteString("</p>")
	fmt.Fprintf(&b, "<p>Совпадение по навыкам: <b>%d%%</b></p>", score)
	if v.Salary > 0 {
		fmt.Fprintf(&b, "<p>Зарплата от: %d %s</p>", v.Salary, strings.TrimSpace(v.Currency))
	}
	link := strings.TrimSpace(v.URL)
	if link == "" || !strings.HasPrefix(link, "http") {
		link = appURL
	}
	if link != "" {
		fmt.Fprintf(&b, `<p><a href="%s">Открыть вакансию</a></p>`, link)
	}

	return Notification{Channel: "email", To: to, Subject: subject, Body: b.String()}
}
