package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"aggregator/pkg/db"
)

type SavedSearch struct {
	ID         string          `json:"id"`
	UserID     string          `json:"user_id"`
	Email      string          `json:"-"`
	TelegramID *int64          `json:"-"`
	Label      string          `json:"label"`
	URL        string          `json:"url"`
	Query      json.RawMessage `json:"query"`
	EmailOn    bool            `json:"email"`
	Telegram   bool            `json:"telegram"`
	CreatedAt  time.Time       `json:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at"`
}

type SavedSearchRepo struct {
	client db.ClientPostgres
}

func NewSavedSearchRepo(client db.ClientPostgres) *SavedSearchRepo {
	return &SavedSearchRepo{client: client}
}

func (r *SavedSearchRepo) Upsert(ctx context.Context, s SavedSearch) (SavedSearch, error) {
	if len(s.Query) == 0 {
		s.Query = json.RawMessage(`{}`)
	}
	err := r.client.QueryRow(ctx, `
		INSERT INTO saved_searches (user_id, label, url, query, email, telegram)
		VALUES ($1::uuid, $2, $3, $4::jsonb, $5, $6)
		ON CONFLICT (user_id, url) DO UPDATE
			SET label = EXCLUDED.label,
			    query = EXCLUDED.query,
			    email = EXCLUDED.email,
			    telegram = EXCLUDED.telegram,
			    updated_at = now()
		RETURNING id, user_id, label, url, query, email, telegram, created_at, updated_at`,
		s.UserID, s.Label, s.URL, s.Query, s.EmailOn, s.Telegram).
		Scan(&s.ID, &s.UserID, &s.Label, &s.URL, &s.Query, &s.EmailOn, &s.Telegram, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		return SavedSearch{}, fmt.Errorf("upsert saved search: %w", err)
	}
	return s, nil
}

func (r *SavedSearchRepo) ListByUser(ctx context.Context, userID string) ([]SavedSearch, error) {
	rows, err := r.client.Query(ctx, `
		SELECT id, user_id, label, url, query, email, telegram, created_at, updated_at
		FROM saved_searches
		WHERE user_id = $1::uuid
		ORDER BY updated_at DESC
		LIMIT 50`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []SavedSearch
	for rows.Next() {
		var s SavedSearch
		if err := rows.Scan(&s.ID, &s.UserID, &s.Label, &s.URL, &s.Query, &s.EmailOn, &s.Telegram, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *SavedSearchRepo) ListEmailEnabled(ctx context.Context) ([]SavedSearch, error) {
	rows, err := r.client.Query(ctx, `
		SELECT ss.id, ss.user_id, u.email, ss.label, ss.url, ss.query, ss.email, ss.telegram, ss.created_at, ss.updated_at
		FROM saved_searches ss
		JOIN users u ON u.id = ss.user_id
		WHERE ss.email = true AND u.email IS NOT NULL AND u.email <> ''
		ORDER BY ss.updated_at DESC
		LIMIT 1000`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []SavedSearch
	for rows.Next() {
		var s SavedSearch
		if err := rows.Scan(&s.ID, &s.UserID, &s.Email, &s.Label, &s.URL, &s.Query, &s.EmailOn, &s.Telegram, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *SavedSearchRepo) ListTelegramEnabled(ctx context.Context) ([]SavedSearch, error) {
	rows, err := r.client.Query(ctx, `
		SELECT ss.id, ss.user_id, u.telegram_id, ss.label, ss.url, ss.query, ss.email, ss.telegram, ss.created_at, ss.updated_at
		FROM saved_searches ss
		JOIN users u ON u.id = ss.user_id
		WHERE ss.telegram = true AND u.telegram_id IS NOT NULL
		ORDER BY ss.updated_at DESC
		LIMIT 1000`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []SavedSearch
	for rows.Next() {
		var s SavedSearch
		if err := rows.Scan(&s.ID, &s.UserID, &s.TelegramID, &s.Label, &s.URL, &s.Query, &s.EmailOn, &s.Telegram, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *SavedSearchRepo) Delete(ctx context.Context, userID, id string) error {
	_, err := r.client.Exec(ctx, `DELETE FROM saved_searches WHERE id = $1::uuid AND user_id = $2::uuid`, id, userID)
	return err
}
