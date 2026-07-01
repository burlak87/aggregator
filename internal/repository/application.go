package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"aggregator/internal/models"
	"aggregator/pkg/db"

	"github.com/jackc/pgx/v5"
)

type ApplicationRepo struct {
	client db.ClientPostgres
}

func NewApplicationRepo(client db.ClientPostgres) *ApplicationRepo {
	return &ApplicationRepo{client: client}
}

func (r *ApplicationRepo) Create(ctx context.Context, userID, vacancyID, notes string) (*models.Application, error) {
	tx, err := r.client.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var a models.Application
	err = tx.QueryRow(ctx, `
		INSERT INTO applications (user_id, vacancy_id, notes)
		VALUES ($1::uuid, $2::uuid, $3)
		RETURNING id, user_id, vacancy_id, status, rank, notes, applied_at, updated_at`,
		userID, vacancyID, notes).
		Scan(&a.ID, &a.UserID, &a.VacancyID, &a.Status, &a.Rank, &a.Notes, &a.AppliedAt, &a.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("create application: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO application_history (application_id, old_status, new_status)
		VALUES ($1::uuid, '', $2)`, a.ID, a.Status); err != nil {
		return nil, fmt.Errorf("record initial history: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *ApplicationRepo) GetByUser(ctx context.Context, userID string) ([]models.Application, error) {
	rows, err := r.client.Query(ctx, `
		SELECT id, user_id, vacancy_id, status, rank, notes, applied_at, updated_at
		FROM applications WHERE user_id = $1::uuid
		ORDER BY applied_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var apps []models.Application
	for rows.Next() {
		var a models.Application
		if err := rows.Scan(&a.ID, &a.UserID, &a.VacancyID, &a.Status, &a.Rank, &a.Notes, &a.AppliedAt, &a.UpdatedAt); err != nil {
			return nil, err
		}
		apps = append(apps, a)
	}
	return apps, rows.Err()
}

// ApplicationView — отклик с краткими данными вакансии (для трекера).
type ApplicationView struct {
	models.Application
	VacancyTitle   string `json:"vacancy_title"`
	VacancyCompany string `json:"vacancy_company"`
	VacancyURL     string `json:"vacancy_url"`
}

// GetByIDWithVacancy возвращает один отклик пользователя с данными вакансии.
func (r *ApplicationRepo) GetByIDWithVacancy(ctx context.Context, userID, id string) (*ApplicationView, error) {
	rows, err := r.client.Query(ctx, `
		SELECT a.id, a.user_id, a.vacancy_id, a.status, a.rank, a.notes, a.applied_at, a.updated_at,
		       v.title, v.company, v.url
		FROM applications a
		JOIN vacancies v ON v.id = a.vacancy_id
		WHERE a.id = $1::uuid AND a.user_id = $2::uuid`, id, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	if !rows.Next() {
		return nil, rows.Err() // not found
	}
	var v ApplicationView
	if err := rows.Scan(&v.ID, &v.UserID, &v.VacancyID, &v.Status, &v.Rank, &v.Notes, &v.AppliedAt, &v.UpdatedAt,
		&v.VacancyTitle, &v.VacancyCompany, &v.VacancyURL); err != nil {
		return nil, err
	}
	return &v, nil
}

// ListByUserWithVacancy возвращает отклики пользователя вместе с названием,
// компанией и ссылкой вакансии (JOIN vacancies).
func (r *ApplicationRepo) ListByUserWithVacancy(ctx context.Context, userID string) ([]ApplicationView, error) {
	rows, err := r.client.Query(ctx, `
		SELECT a.id, a.user_id, a.vacancy_id, a.status, a.rank, a.notes, a.applied_at, a.updated_at, a.interview_at,
		       v.title, v.company, v.url
		FROM applications a
		JOIN vacancies v ON v.id = a.vacancy_id
		WHERE a.user_id = $1::uuid
		ORDER BY a.applied_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var views []ApplicationView
	for rows.Next() {
		var v ApplicationView
		if err := rows.Scan(&v.ID, &v.UserID, &v.VacancyID, &v.Status, &v.Rank, &v.Notes, &v.AppliedAt, &v.UpdatedAt, &v.InterviewAt,
			&v.VacancyTitle, &v.VacancyCompany, &v.VacancyURL); err != nil {
			return nil, err
		}
		views = append(views, v)
	}
	return views, rows.Err()
}

// SetInterviewAt задаёт (или очищает при nil) дату собеседования для отклика
// пользователя. Возвращает false, если отклик не найден или чужой.
func (r *ApplicationRepo) SetInterviewAt(ctx context.Context, userID, id string, at *time.Time) (bool, error) {
	tag, err := r.client.Exec(ctx, `
		UPDATE applications SET interview_at = $1, updated_at = now()
		WHERE id = $2::uuid AND user_id = $3::uuid`, at, id, userID)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

// UpdateStatus меняет статус отклика, принадлежащего пользователю, и пишет
// запись в application_history. Возвращает false, если отклик не найден (или чужой).
func (r *ApplicationRepo) UpdateStatus(ctx context.Context, userID, id, status string) (bool, error) {
	tx, err := r.client.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)

	var oldStatus string
	err = tx.QueryRow(ctx, `
		SELECT status FROM applications WHERE id = $1::uuid AND user_id = $2::uuid FOR UPDATE`,
		id, userID).Scan(&oldStatus)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, err
	}

	if _, err := tx.Exec(ctx, `
		UPDATE applications SET status = $1, updated_at = now()
		WHERE id = $2::uuid`, status, id); err != nil {
		return false, err
	}

	if oldStatus != status {
		if _, err := tx.Exec(ctx, `
			INSERT INTO application_history (application_id, old_status, new_status)
			VALUES ($1::uuid, $2, $3)`, id, oldStatus, status); err != nil {
			return false, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return false, err
	}
	return true, nil
}

// HistoryEntry — запись истории смены статуса отклика.
type HistoryEntry struct {
	OldStatus string `json:"old_status"`
	NewStatus string `json:"new_status"`
}

func (r *ApplicationRepo) GetHistory(ctx context.Context, applicationID string) ([]HistoryEntry, error) {
	rows, err := r.client.Query(ctx, `
		SELECT old_status, new_status FROM application_history
		WHERE application_id = $1::uuid ORDER BY changed_at`, applicationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []HistoryEntry
	for rows.Next() {
		var e HistoryEntry
		if err := rows.Scan(&e.OldStatus, &e.NewStatus); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

func (r *ApplicationRepo) Delete(ctx context.Context, userID, id string) (bool, error) {
	tag, err := r.client.Exec(ctx, `
		DELETE FROM applications WHERE id = $1::uuid AND user_id = $2::uuid`, id, userID)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

// CountActiveByUser возвращает число активных откликов (не rejected).
func (r *ApplicationRepo) CountActiveByUser(ctx context.Context, userID string) (int, error) {
	var n int
	err := r.client.QueryRow(ctx, `
		SELECT COUNT(*) FROM applications
		WHERE user_id = $1::uuid AND status <> 'rejected'`, userID).Scan(&n)
	return n, err
}
