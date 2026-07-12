package repository

import (
	"context"
	"strconv"

	"aggregator/pkg/db"
)

type AnalyticsRepo struct {
	client db.ClientPostgres
}

func NewAnalyticsRepo(client db.ClientPostgres) *AnalyticsRepo {
	return &AnalyticsRepo{client: client}
}

type SalaryStats struct {
	AvgSalary   int `json:"avg_salary"`
	MinSalary   int `json:"min_salary"`
	MaxSalary   int `json:"max_salary"`
	SampleCount int `json:"sample_count"`
}

// SalaryFilter задаёт срез рынка для зарплатной аналитики.
type SalaryFilter struct {
	Stack    string
	Market   string
	Country  string
	Level    string
	Position string
}

// Salaries агрегирует зарплаты по стеку, рынку, стране и позиции.
func (r *AnalyticsRepo) Salaries(ctx context.Context, filter SalaryFilter) (SalaryStats, error) {
	var s SalaryStats
	err := r.client.QueryRow(ctx, `
		SELECT COALESCE(AVG(salary_min), 0)::int,
		       COALESCE(MIN(salary_min), 0),
		       COALESCE(MAX(GREATEST(salary_min, COALESCE(salary_max, 0))), 0),
		       COUNT(*)
		FROM vacancies v
		WHERE v.is_shadow = false AND v.salary_min IS NOT NULL AND v.salary_min > 0
		  AND ($1 = '' OR v.market = $1)
		  AND ($2 = '' OR v.title ILIKE '%' || $2 || '%'
		       OR EXISTS (SELECT 1 FROM unnest(v.skills) sk WHERE lower(sk) = lower($2)))
		  AND ($3 = '' OR v.location ILIKE '%' || $3 || '%')
		  AND ($4 = '' OR COALESCE(v.level, '') = $4)
		  AND ($5 = '' OR v.title ILIKE '%' || $5 || '%'
		       OR COALESCE(v.specialization, '') = $5)`,
		filter.Market, filter.Stack, filter.Country, filter.Level, filter.Position).Scan(&s.AvgSalary, &s.MinSalary, &s.MaxSalary, &s.SampleCount)
	return s, err
}

type SkillTrend struct {
	Skill string `json:"skill"`
	Count int    `json:"count"`
	Trend string `json:"trend"` // up | down | flat
}

// Trends возвращает топ навыков за период (в днях) с направлением тренда
// (сравнение свежей половины периода со старшей).
func (r *AnalyticsRepo) Trends(ctx context.Context, days int) ([]SkillTrend, error) {
	if days <= 0 {
		days = 30
	}
	period := strconv.Itoa(days) + " days"
	halfPeriod := strconv.Itoa(days/2) + " days"

	rows, err := r.client.Query(ctx, `
		SELECT lower(skill) AS sk,
		       COUNT(*) AS total,
		       COUNT(*) FILTER (WHERE v.created_at > now() - $2::interval) AS recent_half
		FROM vacancies v, unnest(v.skills) AS skill
		WHERE v.is_shadow = false AND v.created_at > now() - $1::interval
		GROUP BY sk
		ORDER BY total DESC
		LIMIT 20`, period, halfPeriod)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var trends []SkillTrend
	for rows.Next() {
		var t SkillTrend
		var total, recentHalf int
		if err := rows.Scan(&t.Skill, &total, &recentHalf); err != nil {
			return nil, err
		}
		t.Count = total
		olderHalf := total - recentHalf
		switch {
		case recentHalf > olderHalf:
			t.Trend = "up"
		case recentHalf < olderHalf:
			t.Trend = "down"
		default:
			t.Trend = "flat"
		}
		trends = append(trends, t)
	}
	return trends, rows.Err()
}
