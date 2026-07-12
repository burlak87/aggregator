package repository

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"aggregator/pkg/db"

	"github.com/jackc/pgx/v5"
)

// Job — вакансия в хранилище. Source — имя источника (sources.name),
// ID — uuid строки в таблице vacancies.
type Job struct {
	Source         string            `json:"source"`
	SourceType     string            `json:"source_type"` // website | telegram
	ID             string            `json:"id"`
	Title          string            `json:"title"`
	Company        string            `json:"company"`
	Location       string            `json:"location"`
	URL            string            `json:"url"`
	Description    string            `json:"description"`
	Requirements   string            `json:"requirements"`
	Skills         []string          `json:"skills"`
	Salary         int               `json:"salary"` // salary_min
	SalaryMax      int               `json:"salary_max"`
	Currency       string            `json:"currency"`
	Market         string            `json:"market"`
	WorkFormat     string            `json:"work_format"`
	Level          string            `json:"level"`
	Specialization string            `json:"specialization"`
	Industry       string            `json:"industry"`
	Relocation     bool              `json:"relocation"`
	Published      time.Time         `json:"published"`
	Metadata       map[string]string `json:"metadata"`
	MatchScore     int               `json:"match_score"`
	Rank           int               `json:"rank"`
	IsShadow       bool              `json:"is_shadow"`
	ShadowReason   string            `json:"shadow_reason"`
}

type JobRepo struct {
	client db.ClientPostgres
}

func NewJobRepo(client db.ClientPostgres) *JobRepo {
	return &JobRepo{client: client}
}

const jobColumns = `v.id, s.name, s.type, v.title, v.company, v.location, v.url, v.description,
	v.requirements, v.skills,
	COALESCE(v.salary_min, 0), COALESCE(v.salary_max, 0), v.currency,
	v.market, COALESCE(v.work_format, ''), COALESCE(v.level, ''),
	COALESCE(v.specialization, ''), COALESCE(v.industry, ''), COALESCE(v.relocation, false),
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
	INSERT INTO vacancies (id, source_id, title, company, location, url, description, requirements, skills,
	                       salary_min, salary_max, currency, market, work_format, level,
	                       specialization, industry, relocation,
	                       published_at, metadata, match_score, rank, is_shadow, shadow_reason, fingerprint)
	VALUES (COALESCE(NULLIF($1, '')::uuid, gen_random_uuid()), $2, $3, $4, $5,
	        COALESCE(NULLIF($6, ''), 'urn:aggregator:' || gen_random_uuid()::text),
	        $7, $8, $9, NULLIF($10, 0), NULLIF($11, 0), $12,
	        COALESCE((SELECT market FROM sources WHERE id = $2), 'cis'),
	        NULLIF($20, ''), NULLIF($21, ''),
	        $22, $23, $24,
	        $13, $14, $15, $16, $17, $18, $19)
	ON CONFLICT DO NOTHING`

// Fingerprint — стабильный отпечаток вакансии для дедупликации:
// SHA256(lower(url + title + company)). Должен совпадать с формулой бэкфилла
// в миграции 000006.
func Fingerprint(url, title, company string) string {
	sum := sha256.Sum256([]byte(strings.ToLower(url + title + company)))
	return hex.EncodeToString(sum[:])
}

func (r *JobRepo) insertArgs(j Job, sourceID string) []any {
	if j.Metadata == nil {
		j.Metadata = map[string]string{}
	}
	if j.Skills == nil {
		j.Skills = []string{}
	}
	if j.Rank <= 0 {
		j.Rank = CalculateVacancyRank(j)
	}
	var published *time.Time
	if !j.Published.IsZero() {
		published = &j.Published
	}
	return []any{
		j.ID, sourceID, j.Title, j.Company, j.Location, j.URL, j.Description, j.Requirements, j.Skills,
		j.Salary, j.SalaryMax, j.Currency,
		published, j.Metadata, j.MatchScore, j.Rank, j.IsShadow, j.ShadowReason,
		Fingerprint(j.URL, j.Title, j.Company),
		j.WorkFormat, j.Level, // $20, $21
		j.Specialization, j.Industry, j.Relocation, // $22, $23, $24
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
func (r *JobRepo) UpdateDetails(ctx context.Context, url, description, requirements string, skills []string, workFormat, level string) error {
	if skills == nil {
		skills = []string{}
	}
	_, err := r.client.Exec(ctx, `
		UPDATE vacancies
		SET description = $1, requirements = $2, skills = $3,
		    work_format = CASE WHEN $5 <> '' THEN $5 ELSE work_format END,
		    level = CASE WHEN $6 <> '' THEN $6 ELSE level END
		WHERE url = $4`, description, requirements, skills, url, workFormat, level)
	return err
}

// ListParams — параметры выборки вакансий для API.
type ListParams struct {
	Query          string   // текстовый поиск по названию вакансии и компании (ILIKE)
	Company        string   // фильтр по компании (ILIKE)
	Source         string   // фильтр по источнику парсера (sources.name)
	Stacks         []string // совпадение по skills[] или вхождение в title
	Market         string
	WorkFormat     string
	Level          string
	Specialization string // development | qa | devops | design | analytics | ...
	Industry       string // fintech | gamedev | ecommerce | ...
	RelocationOnly bool   // только вакансии с помощью в релокации
	SalaryMin      int
	SalaryMax      int
	RankMin        int
	SortBy         string // published_at | salary | rank
	Page           int
	PerPage        int
}

// escapeLike экранирует спецсимволы шаблона LIKE в пользовательском запросе.
func escapeLike(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return r.Replace(s)
}

var sortColumns = map[string]string{
	"published_at": "COALESCE(v.published_at, v.created_at) DESC",
	"salary":       "COALESCE(v.salary_min, v.salary_max, 0) DESC",
	"rank":         "v.rank DESC",
}

// List возвращает не-теневые вакансии по фильтрам с пагинацией и общее число совпадений.
func (r *JobRepo) List(ctx context.Context, p ListParams) ([]Job, int, error) {
	where := []string{"v.is_shadow = false"}
	args := []any{}

	add := func(cond string, val any) {
		args = append(args, val)
		where = append(where, fmt.Sprintf(cond, len(args)))
	}

	if p.Query != "" {
		// поиск по названию вакансии и компании; спецсимволы LIKE экранируем,
		// чтобы «100%» в запросе не превращалось в маску
		args = append(args, escapeLike(p.Query))
		n := len(args)
		where = append(where, fmt.Sprintf(
			`(v.title ILIKE '%%' || $%d || '%%' OR v.company ILIKE '%%' || $%d || '%%')`, n, n))
	}
	if p.Company != "" {
		args = append(args, escapeLike(p.Company))
		n := len(args)
		where = append(where, fmt.Sprintf(`v.company ILIKE '%%' || $%d || '%%'`, n))
	}
	if p.Source != "" {
		add("s.name = $%d", p.Source)
	}
	if p.Market != "" {
		add("v.market = $%d", p.Market)
	}
	if p.WorkFormat != "" {
		add("v.work_format = $%d", p.WorkFormat)
	}
	if p.Level != "" {
		add("v.level = $%d", p.Level)
	}
	if p.Specialization != "" {
		add("v.specialization = $%d", p.Specialization)
	}
	if p.Industry != "" {
		add("v.industry = $%d", p.Industry)
	}
	if p.RelocationOnly {
		where = append(where, "v.relocation = true")
	}
	if p.SalaryMin > 0 {
		add("v.salary_min >= $%d", p.SalaryMin)
	}
	if p.SalaryMax > 0 {
		add("v.salary_min <= $%d", p.SalaryMax)
	}
	if p.RankMin > 0 {
		add("v.rank >= $%d", p.RankMin)
	}
	if len(p.Stacks) > 0 {
		// каждый стек: есть в skills[] (без учёта регистра) либо встречается в заголовке
		args = append(args, p.Stacks)
		where = append(where, fmt.Sprintf(
			`(EXISTS (SELECT 1 FROM unnest(v.skills) sk JOIN unnest($%d::text[]) q ON lower(sk) = lower(q))
			  OR EXISTS (SELECT 1 FROM unnest($%d::text[]) q WHERE v.title ILIKE '%%' || q || '%%'))`,
			len(args), len(args)))
	}

	whereSQL := strings.Join(where, " AND ")

	var total int
	countSQL := `SELECT COUNT(*) FROM vacancies v JOIN sources s ON s.id = v.source_id WHERE ` + whereSQL
	if err := r.client.QueryRow(ctx, countSQL, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	order := sortColumns[p.SortBy]
	if order == "" {
		order = sortColumns["published_at"]
	}

	perPage := p.PerPage
	if perPage <= 0 {
		perPage = 20
	}
	page := p.Page
	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * perPage

	args = append(args, perPage, offset)
	listSQL := `SELECT ` + jobColumns + `
		FROM vacancies v JOIN sources s ON s.id = v.source_id
		WHERE ` + whereSQL + `
		ORDER BY ` + order + `
		LIMIT $` + strconv.Itoa(len(args)-1) + ` OFFSET $` + strconv.Itoa(len(args))

	rows, err := r.client.Query(ctx, listSQL, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	jobs, err := scanJobs(rows)
	if err != nil {
		return nil, 0, err
	}
	return jobs, total, nil
}

// GetByVacancyID возвращает не-теневую вакансию по её uuid (для детального API).
func (r *JobRepo) GetByVacancyID(ctx context.Context, id string, includeShadow bool) (*Job, error) {
	cond := "v.id = $1::uuid"
	if !includeShadow {
		cond += " AND v.is_shadow = false"
	}
	rows, err := r.client.Query(ctx, `
		SELECT `+jobColumns+`
		FROM vacancies v JOIN sources s ON s.id = v.source_id
		WHERE `+cond, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	jobs, err := scanJobs(rows)
	if err != nil {
		return nil, err
	}
	if len(jobs) == 0 {
		return nil, nil
	}
	return &jobs[0], nil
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

// ListWithoutDetailsAll возвращает вакансии без описания по всем источникам,
// у которых есть настоящая http-ссылка (а не urn-заглушка) — кандидаты на backfill.
func (r *JobRepo) ListWithoutDetailsAll(ctx context.Context, limit int) ([]Job, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := r.client.Query(ctx, `
		SELECT `+jobColumns+`
		FROM vacancies v
		JOIN sources s ON s.id = v.source_id
		WHERE v.description = '' AND v.url LIKE 'http%'
		ORDER BY v.created_at DESC
		LIMIT $1`, limit)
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
		err := rows.Scan(&j.ID, &j.Source, &j.SourceType, &j.Title, &j.Company, &j.Location, &j.URL, &j.Description,
			&j.Requirements, &j.Skills,
			&j.Salary, &j.SalaryMax, &j.Currency, &j.Market, &j.WorkFormat, &j.Level,
			&j.Specialization, &j.Industry, &j.Relocation,
			&j.Published, &j.Metadata,
			&j.MatchScore, &j.Rank, &j.IsShadow, &j.ShadowReason)
		if err != nil {
			return nil, fmt.Errorf("scan vacancy: %w", err)
		}
		jobs = append(jobs, j)
	}
	return jobs, rows.Err()
}

// CalculateVacancyRank считает продуктовый рейтинг вакансии 0..100. Значение
// сохраняется в vacancies.rank и дальше отдается API как данные из БД.
func CalculateVacancyRank(j Job) int {
	rank := 20

	salary := j.Salary
	if j.SalaryMax > salary {
		salary = j.SalaryMax
	}
	switch {
	case salary >= 300000:
		rank += 25
	case salary >= 200000:
		rank += 20
	case salary >= 100000:
		rank += 15
	case salary > 0:
		rank += 10
	}

	if strings.TrimSpace(j.Company) != "" {
		rank += 10
	}

	textLen := len(strings.TrimSpace(j.Description + " " + j.Requirements))
	switch {
	case textLen >= 1000:
		rank += 20
	case textLen >= 300:
		rank += 10
	}

	switch {
	case len(j.Skills) >= 5:
		rank += 15
	case len(j.Skills) > 0:
		rank += 8
	}

	switch j.WorkFormat {
	case "remote":
		rank += 10
	case "hybrid":
		rank += 6
	case "office":
		rank += 3
	}
	if j.Relocation {
		rank += 5
	}

	if !j.Published.IsZero() {
		age := time.Since(j.Published)
		switch {
		case age <= 7*24*time.Hour:
			rank += 10
		case age <= 30*24*time.Hour:
			rank += 5
		}
	}

	if j.IsShadow {
		rank -= 30
	}

	if rank < 0 {
		return 0
	}
	if rank > 100 {
		return 100
	}
	return rank
}
