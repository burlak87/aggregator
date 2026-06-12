package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/gocql/gocql"
)

// Job, JobRepo и NewJobRepo объявлены в vacancySort.go (расширенная версия
// с полями match_score, rank, is_shadow, shadow_reason).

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
