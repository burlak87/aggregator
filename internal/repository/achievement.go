package repository

import (
	"context"
	"fmt"
	"time"

	"aggregator/pkg/db"
)

type Achievement struct {
	Code        string     `json:"code"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Points      int        `json:"points"`
	UnlockedAt  *time.Time `json:"unlocked_at,omitempty"`
	Progress    int        `json:"progress"`
	Target      int        `json:"target"`
}

type AchievementRepo struct {
	client db.ClientPostgres
}

func NewAchievementRepo(client db.ClientPostgres) *AchievementRepo {
	return &AchievementRepo{client: client}
}

type achievementDef struct {
	Code        string
	Title       string
	Description string
	Points      int
	Target      int
}

var achievementDefs = []achievementDef{
	{"resume_uploaded", "Резюме загружено", "CV готово к матчингу и ATS-рерайту", 10, 1},
	{"skills_parsed", "Навыки распознаны", "Добавьте минимум 5 навыков в профиль", 15, 5},
	{"saved_search", "Первый алерт", "Сохраните фильтр вакансий", 10, 1},
	{"premium_candidate", "Premium-кандидат", "Активируйте Premium", 25, 1},
	{"referrer", "Пригласил кандидата", "Получите первую регистрацию по реферальной ссылке", 20, 1},
}

func (r *AchievementRepo) Sync(ctx context.Context, userID string) ([]Achievement, error) {
	progress, err := r.progress(ctx, userID)
	if err != nil {
		return nil, err
	}
	for _, def := range achievementDefs {
		p := progress[def.Code]
		if p > def.Target {
			p = def.Target
		}
		_, err := r.client.Exec(ctx, `
			INSERT INTO user_achievements (user_id, code, title, description, points, progress, target, unlocked_at)
			VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, CASE WHEN $6 >= $7 THEN now() ELSE NULL END)
			ON CONFLICT (user_id, code) DO UPDATE
				SET title = EXCLUDED.title,
				    description = EXCLUDED.description,
				    points = EXCLUDED.points,
				    progress = EXCLUDED.progress,
				    target = EXCLUDED.target,
				    unlocked_at = CASE
				      WHEN user_achievements.unlocked_at IS NOT NULL THEN user_achievements.unlocked_at
				      WHEN EXCLUDED.progress >= EXCLUDED.target THEN now()
				      ELSE NULL
				    END,
				    updated_at = now()`,
			userID, def.Code, def.Title, def.Description, def.Points, p, def.Target)
		if err != nil {
			return nil, fmt.Errorf("sync achievement %s: %w", def.Code, err)
		}
	}
	return r.List(ctx, userID)
}

func (r *AchievementRepo) progress(ctx context.Context, userID string) (map[string]int, error) {
	out := map[string]int{}
	var resumeCount, maxSkills, savedCount, referralCount int
	if err := r.client.QueryRow(ctx, `
		SELECT COUNT(*)::int, COALESCE(MAX(cardinality(parsed_skills)), 0)::int
		FROM resumes WHERE user_id = $1::uuid`, userID).Scan(&resumeCount, &maxSkills); err != nil {
		return nil, err
	}
	if err := r.client.QueryRow(ctx, `SELECT COUNT(*)::int FROM saved_searches WHERE user_id = $1::uuid`, userID).Scan(&savedCount); err != nil {
		return nil, err
	}
	if err := r.client.QueryRow(ctx, `SELECT COUNT(*)::int FROM referrals WHERE referrer_id = $1::uuid`, userID).Scan(&referralCount); err != nil {
		return nil, err
	}
	plan := PlanFree
	_ = r.client.QueryRow(ctx, `SELECT plan FROM subscriptions WHERE user_id = $1::uuid`, userID).Scan(&plan)

	out["resume_uploaded"] = resumeCount
	out["skills_parsed"] = maxSkills
	out["saved_search"] = savedCount
	if plan == PlanPremium {
		out["premium_candidate"] = 1
	}
	out["referrer"] = referralCount
	return out, nil
}

func (r *AchievementRepo) List(ctx context.Context, userID string) ([]Achievement, error) {
	rows, err := r.client.Query(ctx, `
		SELECT code, title, description, points, unlocked_at, progress, target
		FROM user_achievements
		WHERE user_id = $1::uuid
		ORDER BY unlocked_at NULLS LAST, code`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Achievement
	for rows.Next() {
		var a Achievement
		if err := rows.Scan(&a.Code, &a.Title, &a.Description, &a.Points, &a.UnlockedAt, &a.Progress, &a.Target); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}
