package repository

import (
	"context"
	"fmt"
	"time"

	"aggregator/pkg/db"
)

type ResumeAdaptation struct {
	ID             string    `json:"id"`
	UserID         string    `json:"user_id"`
	ResumeID       string    `json:"resume_id"`
	VacancyID      string    `json:"vacancy_id,omitempty"`
	VacancyTitle   string    `json:"vacancy_title,omitempty"`
	VacancyCompany string    `json:"vacancy_company,omitempty"`
	ProfileLabel   string    `json:"profile_label"`
	Target         string    `json:"target"`
	Content        string    `json:"content"`
	DownloadURL    string    `json:"download_url"`
	IsActive       bool      `json:"is_active"`
	CreatedAt      time.Time `json:"created_at"`
}

type ResumeAdaptationRepo struct {
	client db.ClientPostgres
}

func NewResumeAdaptationRepo(client db.ClientPostgres) *ResumeAdaptationRepo {
	return &ResumeAdaptationRepo{client: client}
}

func (r *ResumeAdaptationRepo) Create(ctx context.Context, a ResumeAdaptation) (ResumeAdaptation, error) {
	if a.ProfileLabel == "" {
		a.ProfileLabel = "A"
	}
	if a.Target == "" {
		a.Target = "ats"
	}

	tx, err := r.client.Begin(ctx)
	if err != nil {
		return ResumeAdaptation{}, err
	}
	defer tx.Rollback(ctx)

	if a.IsActive {
		if _, err := tx.Exec(ctx, `
			UPDATE resume_adaptations
			SET is_active = false
			WHERE user_id = $1::uuid AND profile_label = $2 AND archived_at IS NULL`,
			a.UserID, a.ProfileLabel); err != nil {
			return ResumeAdaptation{}, fmt.Errorf("reset active adaptation: %w", err)
		}
	}

	var vacancy any
	if a.VacancyID != "" {
		vacancy = a.VacancyID
	}
	err = tx.QueryRow(ctx, `
		INSERT INTO resume_adaptations
			(user_id, resume_id, vacancy_id, profile_label, target, content, download_url, is_active)
		VALUES ($1::uuid, $2::uuid, NULLIF($3::text, '')::uuid, $4, $5, $6, $7, $8)
		RETURNING id, created_at`,
		a.UserID, a.ResumeID, vacancy, a.ProfileLabel, a.Target, a.Content, a.DownloadURL, a.IsActive).
		Scan(&a.ID, &a.CreatedAt)
	if err != nil {
		return ResumeAdaptation{}, fmt.Errorf("create adaptation: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return ResumeAdaptation{}, err
	}
	return a, nil
}

func (r *ResumeAdaptationRepo) ListByUser(ctx context.Context, userID string) ([]ResumeAdaptation, error) {
	rows, err := r.client.Query(ctx, `
		SELECT a.id, a.user_id, a.resume_id, COALESCE(a.vacancy_id::text, ''),
		       COALESCE(v.title, ''), COALESCE(v.company, ''),
		       a.profile_label, a.target, a.content, a.download_url, a.is_active, a.created_at
		FROM resume_adaptations a
		LEFT JOIN vacancies v ON v.id = a.vacancy_id
		WHERE a.user_id = $1::uuid AND a.archived_at IS NULL
		ORDER BY a.created_at DESC
		LIMIT 50`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []ResumeAdaptation
	for rows.Next() {
		var a ResumeAdaptation
		if err := rows.Scan(&a.ID, &a.UserID, &a.ResumeID, &a.VacancyID, &a.VacancyTitle, &a.VacancyCompany,
			&a.ProfileLabel, &a.Target, &a.Content, &a.DownloadURL, &a.IsActive, &a.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (r *ResumeAdaptationRepo) Activate(ctx context.Context, userID, id string) error {
	tx, err := r.client.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var profile string
	err = tx.QueryRow(ctx, `
		SELECT profile_label
		FROM resume_adaptations
		WHERE id = $1::uuid AND user_id = $2::uuid AND archived_at IS NULL`, id, userID).Scan(&profile)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE resume_adaptations
		SET is_active = false
		WHERE user_id = $1::uuid AND profile_label = $2 AND archived_at IS NULL`, userID, profile); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE resume_adaptations
		SET is_active = true
		WHERE id = $1::uuid AND user_id = $2::uuid`, id, userID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *ResumeAdaptationRepo) Archive(ctx context.Context, userID, id string) error {
	_, err := r.client.Exec(ctx, `
		UPDATE resume_adaptations
		SET archived_at = now(), is_active = false
		WHERE id = $1::uuid AND user_id = $2::uuid`, id, userID)
	return err
}
