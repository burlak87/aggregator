package repository

import (
	"context"
	"fmt"
	"time"

	"aggregator/pkg/db"

	"github.com/gocql/gocql"
)

type Job struct {
	Source      string            `json:"source"`
	ID          gocql.UUID        `json:"id"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Salary      int               `json:"salary"`
	Published   time.Time         `json:"published"`
	Metadata    map[string]string `json:"metadata"` // Для доп. полей
}

// JobRepo — теперь структура объявлена
type JobRepo struct {
	client db.ClientCassandra
}

// NewJobRepo — конструктор для инициализации
func NewJobRepo(client db.ClientCassandra) *JobRepo {
	return &JobRepo{client: client}
}

func (r *JobRepo) Create(ctx context.Context, j Job) error {
	if j.ID.String() == "00000000-0000-0000-0000-000000000000" {
		j.ID = gocql.TimeUUID()
	}
	if j.Published.IsZero() {
		j.Published = time.Now()
	}
	if j.Metadata == nil {
		j.Metadata = make(map[string]string)
	}

	return r.client.Exec(ctx, `
        INSERT INTO aggregator.jobs (source, id, title, description, salary, published, metadata)
        VALUES (?, ?, ?, ?, ?, ?, ?)`,
		j.Source, j.ID, j.Title, j.Description, j.Salary, j.Published, j.Metadata)
}

func (r *JobRepo) GetByID(ctx context.Context, source string, id gocql.UUID) (*Job, error) {
	iter, err := r.client.Query(ctx, `SELECT id, title, description, salary, published
        FROM aggregator.jobs WHERE source = ? AND id = ?`, source, id)
	if err != nil {
		return nil, err
	}
	defer iter.Close()

	var j Job
	j.Source = source
	// Используем Scanner для удобства
	scanner := iter.Scanner()
	if !scanner.Next() {
		return nil, nil // Not found
	}

	if err := scanner.Scan(&j.ID, &j.Title, &j.Description, &j.Salary, &j.Published); err != nil {
		return nil, err
	}
	return &j, scanner.Err()
}

func (r *JobRepo) Update(ctx context.Context, source string, id gocql.UUID, title, desc string, salary int) error {
	return r.client.Exec(ctx, `UPDATE aggregator.jobs
        SET title = ?, description = ?, salary = ?
        WHERE source = ? AND id = ? IF EXISTS`,
		title, desc, salary, source, id)
}

func (r *JobRepo) Delete(ctx context.Context, source string, id gocql.UUID) error {
	return r.client.Exec(ctx, `DELETE FROM aggregator.jobs WHERE source = ? AND id = ? IF EXISTS`, source, id)
}

func (r *JobRepo) BatchInsert(ctx context.Context, jobs []Job) error {
	batch := r.client.NewBatch(ctx, gocql.LoggedBatch)
	stmt := `INSERT INTO aggregator.jobs (source, id, title, description, salary, published) VALUES (?, ?, ?, ?, ?, ?)`

	for _, j := range jobs {
		batch.Query(stmt, j.Source, j.ID, j.Title, j.Description, j.Salary, j.Published)
	}

	return r.client.ExecuteBatch(ctx, batch)
}

// ListBySource — получение вакансий конкретного источника
func (r *JobRepo) ListBySource(ctx context.Context, source string) ([]Job, error) {
	// Добавили metadata в SELECT
	query := `SELECT id, title, description, salary, published, metadata
	          FROM aggregator.jobs WHERE source = ? LIMIT 100`

	iter, err := r.client.Query(ctx, query, source)
	if err != nil {
		return nil, err
	}
	defer iter.Close()

	return r.scanJobs(source, iter)
}

// ReadAll — Метод для получения всех вакансий (ВНИМАНИЕ: в Cassandra это медленно из-за ALLOW FILTERING или полного скана)
func (r *JobRepo) ReadAll(ctx context.Context) ([]Job, error) {
	// В ReadAll мы читаем и source тоже
	query := `SELECT source, id, title, description, salary, published, metadata FROM aggregator.jobs`

	iter, err := r.client.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer iter.Close()

	var jobs []Job
	scanner := iter.Scanner()
	for scanner.Next() {
		var j Job
		err := scanner.Scan(&j.Source, &j.ID, &j.Title, &j.Description, &j.Salary, &j.Published, &j.Metadata)
		if err != nil {
			return nil, err
		}
		jobs = append(jobs, j)
	}
	return jobs, scanner.Err()
}

// Вспомогательный метод для сканирования
func (r *JobRepo) scanJobs(source string, iter *gocql.Iter) ([]Job, error) {
	var jobs []Job
	scanner := iter.Scanner()
	for scanner.Next() {
		var j Job
		// Если source передан пустой (например, в ReadAll),
		// то он должен быть в SELECT и сканироваться в j.Source
		if source != "" {
			j.Source = source
		}

		// Важно: порядок полей должен строго соответствовать SELECT в вызывающем методе
		err := scanner.Scan(&j.ID, &j.Title, &j.Description, &j.Salary, &j.Published, &j.Metadata)
		if err != nil {
			return nil, fmt.Errorf("scan error: %w", err)
		}
		jobs = append(jobs, j)
	}
	return jobs, scanner.Err()
}
