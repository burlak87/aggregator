package service

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"aggregator/internal/repository"
)

// AutoApplyService — автоотклики: по настройкам пользователя подбирает свежие
// подходящие вакансии и создаёт отклики в трекере (status=sent, auto=true) с
// автозаполненным сопроводительным из анкеты.
//
// Внешняя отправка на площадки (hh.ru и т.п.) сознательно не выполняется:
// для неё нужна авторизация пользователя на каждой площадке (см. TASK-038,
// chromedp-интеграция — отдельный этап). Текущий контур: подбор, квота,
// rate-limit и подготовленная анкета/сопроводительное для отклика.
type AutoApplyService struct {
	repo *repository.AutoApplyRepo
	subs *repository.SubscriptionRepo

	// ApplyInterval — пауза между откликами одного прохода (контроль скорости,
	// по ТЗ не более 5/мин => 12s). В тестах можно занулить.
	ApplyInterval time.Duration
}

func NewAutoApplyService(repo *repository.AutoApplyRepo, subs *repository.SubscriptionRepo) *AutoApplyService {
	return &AutoApplyService{repo: repo, subs: subs, ApplyInterval: 12 * time.Second}
}

// RunAll выполняет проход по всем пользователям с включёнными автооткликами.
// Возвращает общее число созданных откликов.
func (s *AutoApplyService) RunAll(ctx context.Context) (int, error) {
	users, err := s.repo.ListEnabled(ctx)
	if err != nil {
		return 0, err
	}

	total := 0
	for _, settings := range users {
		if ctx.Err() != nil {
			return total, ctx.Err()
		}
		n, err := s.RunUser(ctx, settings)
		if err != nil {
			log.Printf("auto-apply: user=%s err=%v", settings.UserID, err)
			continue
		}
		total += n
	}
	return total, nil
}

// RunUser создаёт автоотклики для одного пользователя в пределах дневной
// квоты. Premium обязателен: Free-аккаунты молча пропускаются (подписка могла
// истечь после включения настройки).
func (s *AutoApplyService) RunUser(ctx context.Context, settings repository.AutoApplySettings) (int, error) {
	if !settings.Enabled {
		return 0, nil
	}
	if s.subs != nil {
		plan, err := s.subs.EffectivePlan(ctx, settings.UserID)
		if err != nil {
			return 0, err
		}
		if plan != "premium" {
			return 0, nil
		}
	}

	quota, err := s.RemainingToday(ctx, settings)
	if err != nil || quota <= 0 {
		return 0, err
	}

	jobs, err := s.repo.Candidates(ctx, settings, quota)
	if err != nil {
		return 0, err
	}

	created := 0
	for i, job := range jobs {
		if ctx.Err() != nil {
			return created, ctx.Err()
		}
		// Пауза между откликами (кроме первого) — контроль скорости.
		if i > 0 && s.ApplyInterval > 0 {
			select {
			case <-ctx.Done():
				return created, ctx.Err()
			case <-time.After(s.ApplyInterval):
			}
		}

		notes := "Автоотклик · " + time.Now().Format("02.01.2006") +
			"\n\n" + RenderCoverLetter(settings.Questionnaire, job.Title, job.Company)
		ok, err := s.repo.CreateAuto(ctx, settings.UserID, job.ID, notes)
		if err != nil {
			log.Printf("auto-apply: create user=%s vacancy=%s err=%v", settings.UserID, job.ID, err)
			continue
		}
		if ok {
			created++
		}
	}
	return created, nil
}

// RemainingToday — остаток дневной квоты (учитывает потолок 200/день).
func (s *AutoApplyService) RemainingToday(ctx context.Context, settings repository.AutoApplySettings) (int, error) {
	limit := settings.DailyLimit
	if limit <= 0 || limit > repository.MaxAutoApplyPerDay {
		limit = repository.MaxAutoApplyPerDay
	}
	used, err := s.repo.CountAutoToday(ctx, settings.UserID)
	if err != nil {
		return 0, err
	}
	return limit - used, nil
}

// defaultCoverTemplate — сопроводительное по умолчанию, если в анкете нет своего.
const defaultCoverTemplate = `Здравствуйте!

Меня заинтересовала вакансия «{title}»{company_phrase}. Мой опыт и навыки хорошо соответствуют требованиям — буду рад(а) обсудить детали.

{about}
С уважением,
{full_name}
{phone}`

// RenderCoverLetter собирает сопроводительное письмо из анкеты автозаполнения.
// Плейсхолдеры: {title}, {company}, {company_phrase}, {full_name}, {phone}, {about}.
func RenderCoverLetter(q map[string]string, title, company string) string {
	tpl := strings.TrimSpace(q["cover_template"])
	if tpl == "" {
		tpl = defaultCoverTemplate
	}

	companyPhrase := ""
	if company != "" {
		companyPhrase = fmt.Sprintf(" в компании «%s»", company)
	}
	about := strings.TrimSpace(q["about"])
	if about != "" {
		about += "\n"
	}

	r := strings.NewReplacer(
		"{title}", title,
		"{company}", company,
		"{company_phrase}", companyPhrase,
		"{full_name}", q["full_name"],
		"{phone}", q["phone"],
		"{about}", about,
	)
	// схлопываем возможные тройные переводы строк от пустых полей
	out := r.Replace(tpl)
	for strings.Contains(out, "\n\n\n") {
		out = strings.ReplaceAll(out, "\n\n\n", "\n\n")
	}
	return strings.TrimSpace(out)
}

// AutofillForm — данные анкеты для отклика на конкретную вакансию
// (эндпоинт «автозаполнение анкеты»).
type AutofillForm struct {
	Fields      map[string]string `json:"fields"`
	CoverLetter string            `json:"cover_letter"`
}

// BuildAutofillForm формирует анкету по настройкам пользователя и вакансии.
func BuildAutofillForm(q map[string]string, email, title, company string) AutofillForm {
	fields := map[string]string{
		"full_name":          q["full_name"],
		"email":              email,
		"phone":              q["phone"],
		"city":               q["city"],
		"salary_expectation": q["salary_expectation"],
		"about":              q["about"],
	}
	return AutofillForm{
		Fields:      fields,
		CoverLetter: RenderCoverLetter(q, title, company),
	}
}
