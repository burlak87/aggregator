package repository

import (
	"context"
	"fmt"

	"aggregator/internal/models"
	"aggregator/pkg/db"
)

type ResumeRepo struct {
	client db.ClientPostgres
}

func NewResumeRepo(client db.ClientPostgres) *ResumeRepo {
	return &ResumeRepo{client: client}
}

// Create сохраняет резюме. Если isPrimary=true, прежнее первичное резюме
// пользователя сбрасывается (в рамках транзакции).
func (r *ResumeRepo) Create(ctx context.Context, res models.ResumeRecord) (string, error) {
	if res.ParsedSkills == nil {
		res.ParsedSkills = []string{}
	}
	exp := jsonOrDefault(res.ParsedExperience, "[]")
	edu := jsonOrDefault(res.ParsedEducation, "[]")

	tx, err := r.client.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)

	if res.IsPrimary {
		if _, err := tx.Exec(ctx, `
			UPDATE resumes SET is_primary = false WHERE user_id = $1::uuid AND is_primary`, res.UserID); err != nil {
			return "", fmt.Errorf("reset primary: %w", err)
		}
	}

	var id string
	err = tx.QueryRow(ctx, `
		INSERT INTO resumes (user_id, file_url, resume_text, parsed_skills, parsed_experience, parsed_education, is_primary)
		VALUES ($1::uuid, $2, $3, $4, $5::jsonb, $6::jsonb, $7)
		RETURNING id`,
		res.UserID, res.FileURL, res.ResumeText, res.ParsedSkills, exp, edu, res.IsPrimary).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("create resume: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return "", err
	}
	return id, nil
}

func (r *ResumeRepo) GetPrimaryByUser(ctx context.Context, userID string) (*models.ResumeRecord, error) {
	rows, err := r.client.Query(ctx, `
		SELECT id, user_id, file_url, COALESCE(resume_text, ''), parsed_skills, parsed_experience::text, parsed_education::text, is_primary, created_at
		FROM resumes WHERE user_id = $1::uuid AND is_primary
		LIMIT 1`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	if !rows.Next() {
		return nil, rows.Err()
	}

	var res models.ResumeRecord
	if err := rows.Scan(&res.ID, &res.UserID, &res.FileURL, &res.ResumeText, &res.ParsedSkills,
		&res.ParsedExperience, &res.ParsedEducation, &res.IsPrimary, &res.CreatedAt); err != nil {
		return nil, err
	}
	return &res, nil
}

// UpdateParsedData обновляет извлечённые из резюме данные.
func (r *ResumeRepo) UpdateParsedData(ctx context.Context, id string, skills []string, experience, education string) error {
	if skills == nil {
		skills = []string{}
	}
	_, err := r.client.Exec(ctx, `
		UPDATE resumes
		SET parsed_skills = $1, parsed_experience = $2::jsonb, parsed_education = $3::jsonb
		WHERE id = $4::uuid`,
		skills, jsonOrDefault(experience, "[]"), jsonOrDefault(education, "[]"), id)
	return err
}

func jsonOrDefault(s, def string) string {
	if s == "" {
		return def
	}
	return s
}
