package repository

import (
	"context"
	"errors"
	"fmt"

	"aggregator/internal/models"
	"aggregator/pkg/db"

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

func (r *UserRepo) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	rows, err := r.client.Query(ctx, `
		SELECT id, email, name, COALESCE(password_hash, ''), auth_provider, created_at
		FROM users WHERE email = $1`, email)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	if !rows.Next() {
		return nil, rows.Err() // not found -> nil, nil
	}

	var u models.User
	if err := rows.Scan(&u.ID, &u.Email, &u.Name, &u.PasswordHash, &u.AuthProvider, &u.CreatedAt); err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepo) GetByID(ctx context.Context, id string) (*models.User, error) {
	rows, err := r.client.Query(ctx, `
		SELECT id, email, name, COALESCE(password_hash, ''), auth_provider, created_at
		FROM users WHERE id = $1::uuid`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	if !rows.Next() {
		return nil, rows.Err()
	}

	var u models.User
	if err := rows.Scan(&u.ID, &u.Email, &u.Name, &u.PasswordHash, &u.AuthProvider, &u.CreatedAt); err != nil {
		return nil, err
	}
	return &u, nil
}
