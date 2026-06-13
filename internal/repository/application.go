package repository

import (
	"context"
	"fmt"

	"aggregator/internal/models"
	"aggregator/pkg/db"
)

type ApplicationRepo struct {
	client db.ClientPostgres
}

func NewApplicationRepo(client db.ClientPostgres) *ApplicationRepo {
	return &ApplicationRepo{client: client}
}

func (r *ApplicationRepo) Create(ctx context.Context, userID, vacancyID, notes string) (*models.Application, error) {
	var a models.Application
	err := r.client.QueryRow(ctx, `
		INSERT INTO applications (user_id, vacancy_id, notes)
		VALUES ($1::uuid, $2::uuid, $3)
		RETURNING id, user_id, vacancy_id, status, rank, notes, applied_at, updated_at`,
		userID, vacancyID, notes).
		Scan(&a.ID, &a.UserID, &a.VacancyID, &a.Status, &a.Rank, &a.Notes, &a.AppliedAt, &a.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("create application: %w", err)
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

// UpdateStatus меняет статус отклика, принадлежащего пользователю.
// Возвращает false, если отклик не найден (или чужой).
func (r *ApplicationRepo) UpdateStatus(ctx context.Context, userID, id, status string) (bool, error) {
	tag, err := r.client.Exec(ctx, `
		UPDATE applications SET status = $1, updated_at = now()
		WHERE id = $2::uuid AND user_id = $3::uuid`, status, id, userID)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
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
