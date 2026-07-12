package service

import (
	"context"
	"encoding/json"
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
	searches  *repository.SavedSearchRepo
	queue     *MailQueue
	telegram  Sender
	rdb       *redis.Client
	appURL    string
	threshold float64
}

func NewJobAlertService(users *repository.UserRepo, resumes *repository.ResumeRepo, jobs *repository.JobRepo, searches *repository.SavedSearchRepo, queue *MailQueue, telegram Sender, rdb *redis.Client, appURL string, threshold int) *JobAlertService {
	th := float64(threshold)
	if threshold <= 0 {
		th = defaultAlertThreshold
	}
	return &JobAlertService{users: users, resumes: resumes, jobs: jobs, searches: searches, queue: queue, telegram: telegram, rdb: rdb, appURL: appURL, threshold: th}
}

// RunOnce матчит свежие не-теневые вакансии с резюме подписчиков и ставит алерты
// в очередь. Требует Redis (дедуп) и MailQueue — иначе no-op. Возвращает число
// поставленных в очередь писем.
func (s *JobAlertService) RunOnce(ctx context.Context) (int, error) {
	if s.rdb == nil || (s.queue == nil && s.telegram == nil) {
		return 0, nil
	}

	if s.searches != nil {
		sent, err := s.runSavedSearchAlerts(ctx)
		if err != nil {
			return 0, err
		}
		if sent > 0 {
			return sent, nil
		}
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
			isNew, err := s.rdb.SetNX(ctx, alertDedupKey(sub.ID, "", v.ID), 1, alertDedupTTL).Result()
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

func (s *JobAlertService) runSavedSearchAlerts(ctx context.Context) (int, error) {
	searches, err := s.searches.ListEmailEnabled(ctx)
	if err != nil {
		return 0, err
	}

	sent := 0
	if s.queue != nil {
		perUser := map[string]int{}
		for _, search := range searches {
			if ctx.Err() != nil {
				break
			}
			if perUser[search.UserID] >= alertsPerUserPerRun {
				continue
			}
			params := savedSearchListParams(search.Query)
			jobs, _, err := s.jobs.List(ctx, params)
			if err != nil {
				log.Printf("job alert: saved search=%s query failed: %v", search.ID, err)
				continue
			}
			for _, v := range jobs {
				if perUser[search.UserID] >= alertsPerUserPerRun {
					break
				}
				isNew, err := s.rdb.SetNX(ctx, alertDedupKey(search.UserID, search.ID, v.ID), 1, alertDedupTTL).Result()
				if err != nil || !isNew {
					continue
				}
				if err := s.queue.Enqueue(ctx, jobAlertSavedSearchEmail(s.appURL, search.Email, search.Label, search.URL, v)); err != nil {
					log.Printf("job alert: enqueue saved search to %s: %v", search.Email, err)
					continue
				}
				perUser[search.UserID]++
				sent++
			}
		}
	}

	log.Printf("job alerts: saved_searches=%d sent=%d", len(searches), sent)
	if s.telegram != nil {
		tgSent, err := s.runSavedSearchTelegramAlerts(ctx)
		if err != nil {
			return sent, err
		}
		sent += tgSent
	}
	return sent, nil
}

func (s *JobAlertService) runSavedSearchTelegramAlerts(ctx context.Context) (int, error) {
	searches, err := s.searches.ListTelegramEnabled(ctx)
	if err != nil {
		return 0, err
	}

	sent := 0
	perUser := map[string]int{}
	for _, search := range searches {
		if ctx.Err() != nil {
			break
		}
		if search.TelegramID == nil || perUser[search.UserID] >= alertsPerUserPerRun {
			continue
		}
		params := savedSearchListParams(search.Query)
		jobs, _, err := s.jobs.List(ctx, params)
		if err != nil {
			log.Printf("telegram alert: saved search=%s query failed: %v", search.ID, err)
			continue
		}
		for _, v := range jobs {
			if perUser[search.UserID] >= alertsPerUserPerRun {
				break
			}
			isNew, err := s.rdb.SetNX(ctx, alertDedupKey(search.UserID, "tg:"+search.ID, v.ID), 1, alertDedupTTL).Result()
			if err != nil || !isNew {
				continue
			}
			n := jobAlertSavedSearchTelegram(s.appURL, *search.TelegramID, search.Label, search.URL, v)
			if err := s.telegram.Send(n); err != nil {
				log.Printf("telegram alert: send to %d: %v", *search.TelegramID, err)
				continue
			}
			perUser[search.UserID]++
			sent++
		}
	}
	log.Printf("job alerts: telegram_saved_searches=%d sent=%d", len(searches), sent)
	return sent, nil
}

func savedSearchListParams(raw json.RawMessage) repository.ListParams {
	var q struct {
		Query          string   `json:"q"`
		Company        string   `json:"company"`
		Source         string   `json:"source"`
		Stack          []string `json:"stack"`
		Stacks         []string `json:"stacks"`
		Market         string   `json:"market"`
		WorkFormat     string   `json:"work_format"`
		Level          string   `json:"level"`
		Specialization string   `json:"specialization"`
		Industry       string   `json:"industry"`
		Relocation     bool     `json:"relocation"`
		SalaryMin      int      `json:"salary_min"`
		RankMin        int      `json:"rank_min"`
		SortBy         string   `json:"sort_by"`
	}
	_ = json.Unmarshal(raw, &q)
	stacks := q.Stack
	if len(stacks) == 0 {
		stacks = q.Stacks
	}
	if q.SortBy == "" {
		q.SortBy = "published_at"
	}
	return repository.ListParams{
		Query:          q.Query,
		Company:        q.Company,
		Source:         q.Source,
		Stacks:         stacks,
		Market:         q.Market,
		WorkFormat:     q.WorkFormat,
		Level:          q.Level,
		Specialization: q.Specialization,
		Industry:       q.Industry,
		RelocationOnly: q.Relocation,
		SalaryMin:      q.SalaryMin,
		RankMin:        q.RankMin,
		SortBy:         q.SortBy,
		Page:           1,
		PerPage:        20,
	}
}

func alertDedupKey(userID, scopeID, vacancyID string) string {
	if scopeID == "" {
		scopeID = "resume"
	}
	return "alerts:sent:" + userID + ":" + scopeID + ":" + vacancyID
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

func jobAlertSavedSearchEmail(appURL, to, label, searchURL string, v repository.Job) Notification {
	title := strings.TrimSpace(v.Title)
	if title == "" {
		title = "Новая вакансия"
	}
	if strings.TrimSpace(label) == "" {
		label = "сохранённый поиск"
	}
	subject := fmt.Sprintf("Новая вакансия по фильтру «%s»: %s", label, title)

	var b strings.Builder
	fmt.Fprintf(&b, "<h2>Новая вакансия по фильтру «%s»</h2>", label)
	fmt.Fprintf(&b, "<p><b>%s</b>", title)
	if c := strings.TrimSpace(v.Company); c != "" {
		fmt.Fprintf(&b, " — %s", c)
	}
	b.WriteString("</p>")
	if v.Salary > 0 {
		fmt.Fprintf(&b, "<p>Зарплата от: %d %s</p>", v.Salary, strings.TrimSpace(v.Currency))
	}
	link := strings.TrimSpace(v.URL)
	if link == "" || !strings.HasPrefix(link, "http") {
		link = strings.TrimRight(appURL, "/") + "/vacancies/" + v.ID
	}
	fmt.Fprintf(&b, `<p><a href="%s">Открыть вакансию</a></p>`, link)
	if searchURL != "" {
		fmt.Fprintf(&b, `<p><a href="%s%s">Открыть сохранённый фильтр</a></p>`, strings.TrimRight(appURL, "/"), searchURL)
	}

	return Notification{Channel: "email", To: to, Subject: subject, Body: b.String()}
}

func jobAlertSavedSearchTelegram(appURL string, chatID int64, label, searchURL string, v repository.Job) Notification {
	title := strings.TrimSpace(v.Title)
	if title == "" {
		title = "Новая вакансия"
	}
	if strings.TrimSpace(label) == "" {
		label = "сохранённый поиск"
	}
	link := strings.TrimSpace(v.URL)
	if link == "" || !strings.HasPrefix(link, "http") {
		link = strings.TrimRight(appURL, "/") + "/vacancies/" + v.ID
	}

	var b strings.Builder
	fmt.Fprintf(&b, "*%s*", title)
	if c := strings.TrimSpace(v.Company); c != "" {
		fmt.Fprintf(&b, "\n%s", c)
	}
	if v.Salary > 0 {
		fmt.Fprintf(&b, "\nЗарплата от: %d %s", v.Salary, strings.TrimSpace(v.Currency))
	}
	fmt.Fprintf(&b, "\n\nФильтр: %s", label)
	fmt.Fprintf(&b, "\n%s", link)
	if searchURL != "" {
		fmt.Fprintf(&b, "\n\nВсе вакансии фильтра: %s%s", strings.TrimRight(appURL, "/"), searchURL)
	}

	return Notification{
		Channel: "telegram",
		To:      fmt.Sprintf("%d", chatID),
		Subject: "Новая вакансия",
		Body:    b.String(),
	}
}
