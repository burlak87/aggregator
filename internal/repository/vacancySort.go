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
	Metadata    map[string]string `json:"metadata"`
	MatchScore  int               `json:"match_score"`
	Rank        int               `json:"rank"`
	IsShadow    bool              `json:"is_shadow"`
	ShadowReason string           `json:"shadow_reason"`
}

type JobRepo struct {
	client db.ClientCassandra
}

func NewJobRepo(client db.ClientCassandra) *JobRepo {
	return &JobRepo{client: client}
}

func (r *JobRepo) Delete(ctx context.Context, source string, id gocql.UUID) error {
	return r.client.Exec(ctx, `DELETE FROM aggregator.jobs WHERE source = ? AND id = ?`, source, id)
}

func (r *JobRepo) ListBySource(ctx context.Context, source string) ([]Job, error) {
	query := `SELECT source, id, title, description, salary, published, metadata, match_score, rank, is_shadow, shadow_reason
	          FROM aggregator.jobs WHERE source = ? LIMIT 100`

	iter, err := r.client.Query(ctx, query, source)
	if err != nil {
		return nil, err
	}
	defer iter.Close()

	var jobs []Job
	scanner := iter.Scanner()
	for scanner.Next() {
		var j Job
		err := scanner.Scan(&j.Source, &j.ID, &j.Title, &j.Description, &j.Salary, &j.Published, &j.Metadata, &j.MatchScore, &j.Rank, &j.IsShadow, &j.ShadowReason)
		if err != nil {
			return nil, err
		}
		jobs = append(jobs, j)
	}
	return jobs, scanner.Err()
}

func (r *JobRepo) ReadAll(ctx context.Context) ([]Job, error) {
	query := `SELECT source, id, title, description, salary, published, metadata, match_score, rank, is_shadow, shadow_reason FROM aggregator.jobs`

	iter, err := r.client.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer iter.Close()

	var jobs []Job
	scanner := iter.Scanner()
	for scanner.Next() {
		var j Job
		if err := scanner.Scan(&j.Source, &j.ID, &j.Title, &j.Description, &j.Salary, &j.Published, &j.Metadata, &j.MatchScore, &j.Rank, &j.IsShadow, &j.ShadowReason); err != nil {
			return nil, err
		}
		jobs = append(jobs, j)
	}
	return jobs, scanner.Err()
}

func (r *JobRepo) BatchInsert(ctx context.Context, jobs []Job) error {
	batch := r.client.NewBatch(ctx, gocql.LoggedBatch)
	stmt := `INSERT INTO aggregator.jobs (source, id, title, description, salary, published, metadata, match_score, rank, is_shadow, shadow_reason) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	for _, j := range jobs {
		if j.ID == (gocql.UUID{}) {
			j.ID = gocql.TimeUUID()
		}
		if j.Published.IsZero() {
			j.Published = time.Now()
		}
		if j.Metadata == nil {
			j.Metadata = map[string]string{}
		}
		batch.Query(stmt, j.Source, j.ID, j.Title, j.Description, j.Salary, j.Published, j.Metadata, j.MatchScore, j.Rank, j.IsShadow, j.ShadowReason)
	}

	return r.client.ExecuteBatch(ctx, batch)
}

func (r *JobRepo) UpdateRank(ctx context.Context, source string, id gocql.UUID, rank int, matchScore int, isShadow bool, shadowReason string) error {
	return r.client.Exec(ctx, `
		UPDATE aggregator.jobs
		SET rank = ?, match_score = ?, is_shadow = ?, shadow_reason = ?
		WHERE source = ? AND id = ?`,
		rank, matchScore, isShadow, shadowReason, source, id)
}

func (r *JobRepo) DeleteBySource(ctx context.Context, source string) error {
	return r.client.Exec(ctx, `DELETE FROM aggregator.jobs WHERE source = ?`, source)
}

func (r *JobRepo) ValidateKey(source string, id gocql.UUID) error {
	if source == "" || id.String() == "" {
		return fmt.Errorf("invalid key")
	}
	return nil
}
