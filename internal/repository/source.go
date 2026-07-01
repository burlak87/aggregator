package repository

import (
	"context"
	"fmt"
	"time"

	"aggregator/internal/models"
	"aggregator/pkg/db"

	"github.com/jackc/pgx/v5"
)

type SourceRepo struct {
	client db.ClientPostgres
}

func NewSourceRepo(client db.ClientPostgres) *SourceRepo {
	return &SourceRepo{client: client}
}

const sourceColumns = `id, name, url, type, market, is_active, last_parsed_at`

func (r *SourceRepo) GetAll(ctx context.Context) ([]models.Source, error) {
	rows, err := r.client.Query(ctx, `
		SELECT `+sourceColumns+` FROM sources ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanSources(rows)
}

func (r *SourceRepo) GetActive(ctx context.Context) ([]models.Source, error) {
	rows, err := r.client.Query(ctx, `
		SELECT `+sourceColumns+` FROM sources WHERE is_active = true ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanSources(rows)
}

func (r *SourceRepo) GetByID(ctx context.Context, id string) (*models.Source, error) {
	return r.getOne(ctx, `SELECT `+sourceColumns+` FROM sources WHERE id = $1::uuid`, id)
}

func (r *SourceRepo) GetByName(ctx context.Context, name string) (*models.Source, error) {
	return r.getOne(ctx, `SELECT `+sourceColumns+` FROM sources WHERE name = $1`, name)
}

func (r *SourceRepo) getOne(ctx context.Context, query string, arg any) (*models.Source, error) {
	rows, err := r.client.Query(ctx, query, arg)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	sources, err := scanSources(rows)
	if err != nil {
		return nil, err
	}
	if len(sources) == 0 {
		return nil, nil // not found
	}
	return &sources[0], nil
}

func (r *SourceRepo) Create(ctx context.Context, s models.Source) (string, error) {
	if s.Type == "" {
		s.Type = "website"
	}
	if s.Market == "" {
		s.Market = "cis"
	}

	var id string
	err := r.client.QueryRow(ctx, `
		INSERT INTO sources (name, url, type, market, is_active)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id`,
		s.Name, s.URL, s.Type, s.Market, s.IsActive).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("create source %q: %w", s.Name, err)
	}
	return id, nil
}

// GetActiveByType возвращает активные источники заданного типа (website|telegram).
func (r *SourceRepo) GetActiveByType(ctx context.Context, sourceType string) ([]models.Source, error) {
	rows, err := r.client.Query(ctx, `
		SELECT `+sourceColumns+` FROM sources
		WHERE is_active = true AND type = $1 ORDER BY name`, sourceType)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanSources(rows)
}

// Ensure создаёт источник или возвращает существующий по имени (с обновлением типа/рынка).
func (r *SourceRepo) Ensure(ctx context.Context, name, url, sourceType, market string) (string, error) {
	if sourceType == "" {
		sourceType = "website"
	}
	if market == "" {
		market = "cis"
	}
	var id string
	err := r.client.QueryRow(ctx, `
		INSERT INTO sources (name, url, type, market, is_active)
		VALUES ($1, $2, $3, $4, true)
		ON CONFLICT (name) DO UPDATE SET type = EXCLUDED.type, market = EXCLUDED.market
		RETURNING id`, name, url, sourceType, market).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("ensure source %q: %w", name, err)
	}
	return id, nil
}

func (r *SourceRepo) UpdateLastParsedAt(ctx context.Context, id string, parsedAt time.Time) error {
	_, err := r.client.Exec(ctx, `
		UPDATE sources SET last_parsed_at = $1 WHERE id = $2::uuid`, parsedAt, id)
	return err
}

func scanSources(rows pgx.Rows) ([]models.Source, error) {
	var sources []models.Source
	for rows.Next() {
		var s models.Source
		err := rows.Scan(&s.ID, &s.Name, &s.URL, &s.Type, &s.Market, &s.IsActive, &s.LastParsedAt)
		if err != nil {
			return nil, fmt.Errorf("scan source: %w", err)
		}
		sources = append(sources, s)
	}
	return sources, rows.Err()
}
