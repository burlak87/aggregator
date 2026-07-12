package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"aggregator/pkg/db"

	"github.com/jackc/pgx/v5"
)

// MaxAutoApplyPerDay — жёсткий потолок автооткликов в сутки (продуктовый лимит).
const MaxAutoApplyPerDay = 200

// AutoApplySettings — настройки автооткликов пользователя.
type AutoApplySettings struct {
	UserID         string            `json:"-"`
	Enabled        bool              `json:"enabled"`
	DailyLimit     int               `json:"daily_limit"`
	Stacks         []string          `json:"stacks"`
	Market         string            `json:"market"`
	Specialization string            `json:"specialization"`
	SalaryMin      int               `json:"salary_min"`
	Questionnaire  map[string]string `json:"questionnaire"`
	UpdatedAt      time.Time         `json:"updated_at"`
}

// DefaultAutoApplySettings — значения по умолчанию до первого сохранения.
func DefaultAutoApplySettings(userID string) AutoApplySettings {
	return AutoApplySettings{
		UserID:        userID,
		DailyLimit:    50,
		Stacks:        []string{},
		Questionnaire: map[string]string{},
	}
}

type AutoApplyRepo struct {
	client db.ClientPostgres
}

func NewAutoApplyRepo(client db.ClientPostgres) *AutoApplyRepo {
	return &AutoApplyRepo{client: client}
}

const autoApplyColumns = `user_id, enabled, daily_limit, stacks, market, specialization, salary_min, questionnaire, updated_at`

// Get возвращает настройки пользователя или nil, если их ещё нет.
func (r *AutoApplyRepo) Get(ctx context.Context, userID string) (*AutoApplySettings, error) {
	rows, err := r.client.Query(ctx, `
		SELECT `+autoApplyColumns+` FROM auto_apply_settings WHERE user_id = $1::uuid`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	if !rows.Next() {
		return nil, rows.Err()
	}
	s, err := scanAutoApply(rows.Scan)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

// Upsert сохраняет настройки; daily_limit валидируется на уровне БД (CHECK ≤ 200).
func (r *AutoApplyRepo) Upsert(ctx context.Context, s AutoApplySettings) error {
	if s.Stacks == nil {
		s.Stacks = []string{}
	}
	if s.Questionnaire == nil {
		s.Questionnaire = map[string]string{}
	}
	_, err := r.client.Exec(ctx, `
		INSERT INTO auto_apply_settings (user_id, enabled, daily_limit, stacks, market, specialization, salary_min, questionnaire, updated_at)
		VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8, now())
		ON CONFLICT (user_id) DO UPDATE SET
			enabled = EXCLUDED.enabled,
			daily_limit = EXCLUDED.daily_limit,
			stacks = EXCLUDED.stacks,
			market = EXCLUDED.market,
			specialization = EXCLUDED.specialization,
			salary_min = EXCLUDED.salary_min,
			questionnaire = EXCLUDED.questionnaire,
			updated_at = now()`,
		s.UserID, s.Enabled, s.DailyLimit, s.Stacks, s.Market, s.Specialization, s.SalaryMin, s.Questionnaire)
	return err
}

// ListEnabled возвращает всех пользователей с включёнными автооткликами.
func (r *AutoApplyRepo) ListEnabled(ctx context.Context) ([]AutoApplySettings, error) {
	rows, err := r.client.Query(ctx, `
		SELECT `+autoApplyColumns+` FROM auto_apply_settings WHERE enabled ORDER BY user_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []AutoApplySettings
	for rows.Next() {
		s, err := scanAutoApply(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// CountAutoToday — сколько автооткликов уже создано пользователю сегодня (UTC-сутки БД).
func (r *AutoApplyRepo) CountAutoToday(ctx context.Context, userID string) (int, error) {
	var n int
	err := r.client.QueryRow(ctx, `
		SELECT COUNT(*) FROM applications
		WHERE user_id = $1::uuid AND auto AND applied_at >= date_trunc('day', now())`, userID).Scan(&n)
	return n, err
}

// Candidates возвращает не-теневые вакансии под фильтры настроек, на которые
// пользователь ещё не откликался. Свежие — первыми.
func (r *AutoApplyRepo) Candidates(ctx context.Context, s AutoApplySettings, limit int) ([]Job, error) {
	if limit <= 0 {
		return nil, nil
	}

	where := []string{
		"v.is_shadow = false",
		"NOT EXISTS (SELECT 1 FROM applications a WHERE a.user_id = $1::uuid AND a.vacancy_id = v.id)",
	}
	args := []any{s.UserID}

	add := func(cond string, val any) {
		args = append(args, val)
		where = append(where, fmt.Sprintf(cond, len(args)))
	}

	if s.Market != "" {
		add("v.market = $%d", s.Market)
	}
	if s.Specialization != "" {
		add("v.specialization = $%d", s.Specialization)
	}
	if s.SalaryMin > 0 {
		add("v.salary_min >= $%d", s.SalaryMin)
	}
	if len(s.Stacks) > 0 {
		args = append(args, s.Stacks)
		where = append(where, fmt.Sprintf(
			`(EXISTS (SELECT 1 FROM unnest(v.skills) sk JOIN unnest($%d::text[]) q ON lower(sk) = lower(q))
			  OR EXISTS (SELECT 1 FROM unnest($%d::text[]) q WHERE v.title ILIKE '%%' || q || '%%'))`,
			len(args), len(args)))
	}

	args = append(args, limit)
	rows, err := r.client.Query(ctx, `
		SELECT `+jobColumns+`
		FROM vacancies v JOIN sources s ON s.id = v.source_id
		WHERE `+strings.Join(where, " AND ")+`
		ORDER BY COALESCE(v.published_at, v.created_at) DESC
		LIMIT $`+fmt.Sprint(len(args)), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanJobs(rows)
}

// CreateAuto создаёт автоотклик (auto=true) с записью в историю. Возвращает
// false без ошибки, если отклик на эту вакансию уже есть.
func (r *AutoApplyRepo) CreateAuto(ctx context.Context, userID, vacancyID, notes string) (bool, error) {
	tx, err := r.client.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)

	var id string
	err = tx.QueryRow(ctx, `
		INSERT INTO applications (user_id, vacancy_id, notes, auto)
		VALUES ($1::uuid, $2::uuid, $3, true)
		ON CONFLICT (user_id, vacancy_id) DO NOTHING
		RETURNING id`, userID, vacancyID, notes).Scan(&id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil // уже есть отклик — не дубль, просто пропуск
		}
		return false, fmt.Errorf("create auto application: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO application_history (application_id, old_status, new_status)
		VALUES ($1::uuid, '', 'sent')`, id); err != nil {
		return false, fmt.Errorf("record initial history: %w", err)
	}

	return true, tx.Commit(ctx)
}

func scanAutoApply(scan func(...any) error) (AutoApplySettings, error) {
	var s AutoApplySettings
	err := scan(&s.UserID, &s.Enabled, &s.DailyLimit, &s.Stacks, &s.Market,
		&s.Specialization, &s.SalaryMin, &s.Questionnaire, &s.UpdatedAt)
	if err != nil {
		return s, fmt.Errorf("scan auto_apply_settings: %w", err)
	}
	if s.Questionnaire == nil {
		s.Questionnaire = map[string]string{}
	}
	if s.Stacks == nil {
		s.Stacks = []string{}
	}
	return s, nil
}
