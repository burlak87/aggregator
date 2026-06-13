package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"aggregator/pkg/db"

	"github.com/jackc/pgx/v5"
)

// Job — вакансия в хранилище. Source — имя источника (sources.name),
// ID — uuid строки в таблице vacancies.
type Job struct {
	Source       string            `json:"source"`
	ID           string            `json:"id"`
	Title        string            `json:"title"`
	Company      string            `json:"company"`
	Location     string            `json:"location"`
	URL          string            `json:"url"`
	Description  string            `json:"description"`
	Salary       int               `json:"salary"` // salary_min
	SalaryMax    int               `json:"salary_max"`
	Currency     string            `json:"currency"`
	Published    time.Time         `json:"published"`
	Metadata     map[string]string `json:"metadata"`
	MatchScore   int               `json:"match_score"`
	Rank         int               `json:"rank"`
	IsShadow     bool              `json:"is_shadow"`
	ShadowReason string            `json:"shadow_reason"`
}

type JobRepo struct {
	client db.ClientPostgres
}

func NewJobRepo(client db.ClientPostgres) *JobRepo {
	return &JobRepo{client: client}
}

const jobColumns = `v.id, s.name, v.title, v.company, v.location, v.url, v.description,
	COALESCE(v.salary_min, 0), COALESCE(v.salary_max, 0), v.currency,
	COALESCE(v.published_at, v.created_at), v.metadata,
	v.match_score, v.rank, v.is_shadow, v.shadow_reason`

// ensureSource возвращает id источника по имени, создавая запись при необходимости.
func (r *JobRepo) ensureSource(ctx context.Context, name string) (string, error) {
	if name == "" {
		return "", errors.New("empty source name")
	}

	var id string
	err := r.client.QueryRow(ctx, `
		INSERT INTO sources (name, url)
		VALUES ($1, '')
		ON CONFLICT (name) DO UPDATE SET name = EXCLUDED.name
		RETURNING id`, name).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("ensure source %q: %w", name, err)
	}
	return id, nil
}

const insertJobSQL = `
	INSERT INTO vacancies (id, source_id, title, company, location, url, description,
	                       salary_min, salary_max, currency,
	                       published_at, metadata, match_score, rank, is_shadow, shadow_reason)
	VALUES (COALESCE(NULLIF($1, '')::uuid, gen_random_uuid()), $2, $3, $4, $5,
	        COALESCE(NULLIF($6, ''), 'urn:aggregator:' || gen_random_uuid()::text),
	        $7, NULLIF($8, 0), NULLIF($9, 0), $10, $11, $12, $13, $14, $15, $16)
	ON CONFLICT (url) DO NOTHING`

func (r *JobRepo) insertArgs(j Job, sourceID string) []any {
	if j.Metadata == nil {
		j.Metadata = map[string]string{}
	}
	var published *time.Time
	if !j.Published.IsZero() {
		published = &j.Published
	}
	return []any{
		j.ID, sourceID, j.Title, j.Company, j.Location, j.URL, j.Description,
		j.Salary, j.SalaryMax, j.Currency,
		published, j.Metadata, j.MatchScore, j.Rank, j.IsShadow, j.ShadowReason,
	}
}

func (r *JobRepo) Create(ctx context.Context, j Job) error {
	sourceID, err := r.ensureSource(ctx, j.Source)
	if err != nil {
		return err
	}

	_, err = r.client.Exec(ctx, insertJobSQL, r.insertArgs(j, sourceID)...)
	return err
}

// BatchInsert вставляет вакансии, пропуская дубликаты по url.
func (r *JobRepo) BatchInsert(ctx context.Context, jobs []Job) error {
	for _, j := range jobs {
		if err := r.Create(ctx, j); err != nil {
			return err
		}
	}
	return nil
}

func (r *JobRepo) GetByID(ctx context.Context, source, id string) (*Job, error) {
	rows, err := r.client.Query(ctx, `
		SELECT `+jobColumns+`
		FROM vacancies v
		JOIN sources s ON s.id = v.source_id
		WHERE s.name = $1 AND v.id = $2::uuid`, source, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	jobs, err := scanJobs(rows)
	if err != nil {
		return nil, err
	}
	if len(jobs) == 0 {
		return nil, nil // not found
	}
	return &jobs[0], nil
}

func (r *JobRepo) Update(ctx context.Context, source, id, title, desc string, salary int) error {
	_, err := r.client.Exec(ctx, `
		UPDATE vacancies v
		SET title = $1, description = $2, salary_min = NULLIF($3, 0)
		FROM sources s
		WHERE s.id = v.source_id AND s.name = $4 AND v.id = $5::uuid`,
		title, desc, salary, source, id)
	return err
}

func (r *JobRepo) UpdateRank(ctx context.Context, source, id string, rank, matchScore int, isShadow bool, shadowReason string) error {
	_, err := r.client.Exec(ctx, `
		UPDATE vacancies v
		SET rank = $1, match_score = $2, is_shadow = $3, shadow_reason = $4
		FROM sources s
		WHERE s.id = v.source_id AND s.name = $5 AND v.id = $6::uuid`,
		rank, matchScore, isShadow, shadowReason, source, id)
	return err
}

func (r *JobRepo) Delete(ctx context.Context, source, id string) error {
	_, err := r.client.Exec(ctx, `
		DELETE FROM vacancies v
		USING sources s
		WHERE s.id = v.source_id AND s.name = $1 AND v.id = $2::uuid`, source, id)
	return err
}

func (r *JobRepo) DeleteBySource(ctx context.Context, source string) error {
	_, err := r.client.Exec(ctx, `
		DELETE FROM vacancies v
		USING sources s
		WHERE s.id = v.source_id AND s.name = $1`, source)
	return err
}

func (r *JobRepo) ListBySource(ctx context.Context, source string) ([]Job, error) {
	rows, err := r.client.Query(ctx, `
		SELECT `+jobColumns+`
		FROM vacancies v
		JOIN sources s ON s.id = v.source_id
		WHERE s.name = $1
		ORDER BY COALESCE(v.published_at, v.created_at) DESC
		LIMIT 100`, source)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanJobs(rows)
}

func (r *JobRepo) ReadAll(ctx context.Context) ([]Job, error) {
	rows, err := r.client.Query(ctx, `
		SELECT `+jobColumns+`
		FROM vacancies v
		JOIN sources s ON s.id = v.source_id
		ORDER BY COALESCE(v.published_at, v.created_at) DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanJobs(rows)
}

// UpdateDetails дополняет вакансию данными детальной страницы.
func (r *JobRepo) UpdateDetails(ctx context.Context, url, description, requirements string, skills []string) error {
	if skills == nil {
		skills = []string{}
	}
	_, err := r.client.Exec(ctx, `
		UPDATE vacancies
		SET description = $1, requirements = $2, skills = $3
		WHERE url = $4`, description, requirements, skills, url)
	return err
}

// MarkShadow проставляет признак теневой вакансии и причину по id.
func (r *JobRepo) MarkShadow(ctx context.Context, id string, isShadow bool, reason string) error {
	_, err := r.client.Exec(ctx, `
		UPDATE vacancies SET is_shadow = $1, shadow_reason = $2 WHERE id = $3::uuid`,
		isShadow, reason, id)
	return err
}

// ListVisible возвращает не-теневые вакансии (для выдачи по умолчанию).
func (r *JobRepo) ListVisible(ctx context.Context, limit int) ([]Job, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := r.client.Query(ctx, `
		SELECT `+jobColumns+`
		FROM vacancies v
		JOIN sources s ON s.id = v.source_id
		WHERE v.is_shadow = false
		ORDER BY COALESCE(v.published_at, v.created_at) DESC
		LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanJobs(rows)
}

// ListWithoutDetails возвращает вакансии источника без описания (для дозаполнения).
func (r *JobRepo) ListWithoutDetails(ctx context.Context, source string, limit int) ([]Job, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := r.client.Query(ctx, `
		SELECT `+jobColumns+`
		FROM vacancies v
		JOIN sources s ON s.id = v.source_id
		WHERE s.name = $1 AND v.description = ''
		ORDER BY v.created_at DESC
		LIMIT $2`, source, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanJobs(rows)
}

func (r *JobRepo) ValidateKey(source, id string) error {
	if source == "" || id == "" {
		return fmt.Errorf("invalid key")
	}
	return nil
}

func scanJobs(rows pgx.Rows) ([]Job, error) {
	var jobs []Job
	for rows.Next() {
		var j Job
		err := rows.Scan(&j.ID, &j.Source, &j.Title, &j.Company, &j.Location, &j.URL, &j.Description,
			&j.Salary, &j.SalaryMax, &j.Currency, &j.Published, &j.Metadata,
			&j.MatchScore, &j.Rank, &j.IsShadow, &j.ShadowReason)
		if err != nil {
			return nil, fmt.Errorf("scan vacancy: %w", err)
		}
		jobs = append(jobs, j)
	}
	return jobs, rows.Err()
}
