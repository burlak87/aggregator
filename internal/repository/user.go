package repository

import (
	"context"
	"errors"
	"fmt"

	"aggregator/internal/models"
	"aggregator/pkg/db"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var ErrEmailTaken = errors.New("email already registered")

type UserRepo struct {
	client db.ClientPostgres
}

func NewUserRepo(client db.ClientPostgres) *UserRepo {
	return &UserRepo{client: client}
}

func (r *UserRepo) Create(ctx context.Context, email, name, passwordHash string) (string, error) {
	var id string
	err := r.client.QueryRow(ctx, `
		INSERT INTO users (email, name, password_hash, auth_provider)
		VALUES ($1, $2, $3, 'email')
		RETURNING id`, email, name, passwordHash).Scan(&id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" { // unique_violation
			return "", ErrEmailTaken
		}
		return "", fmt.Errorf("create user: %w", err)
	}
	return id, nil
}

const userColumns = `id, COALESCE(email, ''), name, COALESCE(avatar, ''),
	COALESCE(password_hash, ''), auth_provider, telegram_id, created_at`

func scanUser(rows pgx.Rows) (*models.User, error) {
	if !rows.Next() {
		return nil, rows.Err() // not found -> nil, nil
	}
	var u models.User
	if err := rows.Scan(&u.ID, &u.Email, &u.Name, &u.Avatar,
		&u.PasswordHash, &u.AuthProvider, &u.TelegramID, &u.CreatedAt); err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepo) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	rows, err := r.client.Query(ctx, `SELECT `+userColumns+` FROM users WHERE email = $1`, email)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanUser(rows)
}

func (r *UserRepo) GetByID(ctx context.Context, id string) (*models.User, error) {
	rows, err := r.client.Query(ctx, `SELECT `+userColumns+` FROM users WHERE id = $1::uuid`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanUser(rows)
}

func (r *UserRepo) GetByTelegramID(ctx context.Context, telegramID int64) (*models.User, error) {
	rows, err := r.client.Query(ctx, `SELECT `+userColumns+` FROM users WHERE telegram_id = $1`, telegramID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanUser(rows)
}

// CreateTelegramUser создаёт аккаунт по данным Telegram Login Widget.
func (r *UserRepo) CreateTelegramUser(ctx context.Context, telegramID int64, name, avatar string) (string, error) {
	var id string
	err := r.client.QueryRow(ctx, `
		INSERT INTO users (name, avatar, auth_provider, telegram_id)
		VALUES ($1, $2, 'telegram', $3)
		RETURNING id`, name, avatar, telegramID).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("create telegram user: %w", err)
	}
	return id, nil
}
