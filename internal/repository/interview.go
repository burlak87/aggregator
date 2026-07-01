package repository

import (
	"context"

	"aggregator/internal/models"
	"aggregator/pkg/db"

	"github.com/jackc/pgx/v5"
)

type InterviewRepo struct {
	client db.ClientPostgres
}

func NewInterviewRepo(client db.ClientPostgres) *InterviewRepo {
	return &InterviewRepo{client: client}
}

const interviewColumns = `id, company, stack, question_text, question_type, difficulty, asked_count, created_at`

// QuestionFilter — параметры выборки вопросов.
type QuestionFilter struct {
	Stack      string
	Difficulty string
	Limit      int
}

// List возвращает вопросы по стеку/сложности (сложность опциональна).
func (r *InterviewRepo) List(ctx context.Context, f QuestionFilter) ([]models.InterviewQuestion, error) {
	limit := f.Limit
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	rows, err := r.client.Query(ctx, `
		SELECT `+interviewColumns+` FROM interview_questions
		WHERE ($1 = '' OR stack = $1)
		  AND ($2 = '' OR difficulty = $2)
		ORDER BY asked_count DESC, created_at DESC
		LIMIT $3`, f.Stack, f.Difficulty, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanQuestions(rows)
}

// Top возвращает самые частые вопросы по стеку.
func (r *InterviewRepo) Top(ctx context.Context, stack string, limit int) ([]models.InterviewQuestion, error) {
	if limit <= 0 || limit > 100 {
		limit = 10
	}
	rows, err := r.client.Query(ctx, `
		SELECT `+interviewColumns+` FROM interview_questions
		WHERE ($1 = '' OR stack = $1)
		ORDER BY asked_count DESC
		LIMIT $2`, stack, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanQuestions(rows)
}

// GetByID возвращает вопрос по id (nil, если не найден).
func (r *InterviewRepo) GetByID(ctx context.Context, id string) (*models.InterviewQuestion, error) {
	rows, err := r.client.Query(ctx, `
		SELECT `+interviewColumns+` FROM interview_questions WHERE id = $1::uuid`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list, err := scanQuestions(rows)
	if err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, nil
	}
	// Учитываем обращение к вопросу (для топа).
	_, _ = r.client.Exec(ctx, `UPDATE interview_questions SET asked_count = asked_count + 1 WHERE id = $1::uuid`, id)
	return &list[0], nil
}

func scanQuestions(rows pgx.Rows) ([]models.InterviewQuestion, error) {
	var out []models.InterviewQuestion
	for rows.Next() {
		var q models.InterviewQuestion
		if err := rows.Scan(&q.ID, &q.Company, &q.Stack, &q.QuestionText,
			&q.QuestionType, &q.Difficulty, &q.AskedCount, &q.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, q)
	}
	return out, rows.Err()
}
