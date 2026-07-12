package repository

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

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
		INSERT INTO users (email, name, password_hash, auth_provider, referral_code)
		VALUES ($1, $2, $3, 'email', lower(substr(replace(gen_random_uuid()::text, '-', ''), 1, 10)))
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

func (r *UserRepo) GetIDByReferralCode(ctx context.Context, code string) (string, error) {
	code = strings.ToLower(strings.TrimSpace(code))
	if code == "" {
		return "", nil
	}
	var id string
	err := r.client.QueryRow(ctx, `SELECT id FROM users WHERE referral_code = $1`, code).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return id, nil
}

func (r *UserRepo) CreateReferral(ctx context.Context, referrerID, referredID, code string) error {
	if referrerID == "" || referredID == "" || referrerID == referredID {
		return nil
	}
	_, err := r.client.Exec(ctx, `
		INSERT INTO referrals (referrer_id, referred_id, code)
		VALUES ($1::uuid, $2::uuid, $3)
		ON CONFLICT (referred_id) DO NOTHING`, referrerID, referredID, strings.ToLower(strings.TrimSpace(code)))
	return err
}

type ReferralStats struct {
	Code            string `json:"code"`
	RegisteredCount int    `json:"registered_count"`
	PremiumCount    int    `json:"premium_count"`
}

func (r *UserRepo) ReferralStats(ctx context.Context, userID string) (ReferralStats, error) {
	var stats ReferralStats
	err := r.client.QueryRow(ctx, `
		SELECT u.referral_code,
		       COUNT(ref.id)::int,
		       COUNT(ref.id) FILTER (WHERE ref.status = 'premium')::int
		FROM users u
		LEFT JOIN referrals ref ON ref.referrer_id = u.id
		WHERE u.id = $1::uuid
		GROUP BY u.id, u.referral_code`, userID).Scan(&stats.Code, &stats.RegisteredCount, &stats.PremiumCount)
	return stats, err
}

// UpsertOAuthUser создаёт пользователя по OAuth-профилю или связывает с
// существующим по email (объединение аккаунтов). Возвращает id.
func (r *UserRepo) UpsertOAuthUser(ctx context.Context, email, name, avatar, provider string) (string, error) {
	if email == "" {
		return "", fmt.Errorf("oauth profile has no email")
	}
	var id string
	err := r.client.QueryRow(ctx, `
		INSERT INTO users (email, name, avatar, auth_provider)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (email) DO UPDATE
			SET avatar = COALESCE(NULLIF(EXCLUDED.avatar, ''), users.avatar),
			    name   = COALESCE(NULLIF(users.name, ''), EXCLUDED.name)
		RETURNING id`, email, name, avatar, provider).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("upsert oauth user: %w", err)
	}
	return id, nil
}

// NotificationSettings — настройки подписок пользователя на email-уведомления.
type NotificationSettings struct {
	WeeklyVacancies bool `json:"weekly_vacancies"`
	StatusChange    bool `json:"status_change"`
	FollowUp        bool `json:"follow_up"`
}

func (r *UserRepo) GetNotificationSettings(ctx context.Context, userID string) (NotificationSettings, error) {
	var raw []byte
	err := r.client.QueryRow(ctx, `SELECT notification_settings FROM users WHERE id = $1::uuid`, userID).Scan(&raw)
	if err != nil {
		return NotificationSettings{}, err
	}
	s := NotificationSettings{WeeklyVacancies: true, StatusChange: true, FollowUp: true}
	_ = json.Unmarshal(raw, &s)
	return s, nil
}

// WeeklySubscriber — получатель еженедельной рассылки.
type WeeklySubscriber struct {
	ID    string
	Email string
}

// ListWeeklySubscribers возвращает пользователей с email и включённой
// подпиской weekly_vacancies.
func (r *UserRepo) ListWeeklySubscribers(ctx context.Context) ([]WeeklySubscriber, error) {
	rows, err := r.client.Query(ctx, `
		SELECT id, email FROM users
		WHERE email IS NOT NULL AND email <> ''
		  AND COALESCE((notification_settings->>'weekly_vacancies')::boolean, true) = true`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subs []WeeklySubscriber
	for rows.Next() {
		var s WeeklySubscriber
		if err := rows.Scan(&s.ID, &s.Email); err != nil {
			return nil, err
		}
		subs = append(subs, s)
	}
	return subs, rows.Err()
}

// TelegramSubscriber — получатель еженедельной рассылки в Telegram.
type TelegramSubscriber struct {
	ID         string
	TelegramID int64
}

// ListTelegramSubscribers возвращает пользователей с привязанным telegram_id
// и включённой подпиской weekly_vacancies.
func (r *UserRepo) ListTelegramSubscribers(ctx context.Context) ([]TelegramSubscriber, error) {
	rows, err := r.client.Query(ctx, `
		SELECT id, telegram_id FROM users
		WHERE telegram_id IS NOT NULL
		  AND COALESCE((notification_settings->>'weekly_vacancies')::boolean, true) = true`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subs []TelegramSubscriber
	for rows.Next() {
		var s TelegramSubscriber
		if err := rows.Scan(&s.ID, &s.TelegramID); err != nil {
			return nil, err
		}
		subs = append(subs, s)
	}
	return subs, rows.Err()
}

// UpdateNotificationSettings перезаписывает настройки уведомлений.
func (r *UserRepo) UpdateNotificationSettings(ctx context.Context, userID string, s NotificationSettings) error {
	payload, err := json.Marshal(s)
	if err != nil {
		return err
	}
	_, err = r.client.Exec(ctx, `
		UPDATE users SET notification_settings = $1::jsonb WHERE id = $2::uuid`, payload, userID)
	return err
}

func (r *UserRepo) GetByID(ctx context.Context, id string) (*models.User, error) {
	rows, err := r.client.Query(ctx, `SELECT `+userColumns+` FROM users WHERE id = $1::uuid`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanUser(rows)
}

// EnsureCalendarFeedToken возвращает приватный токен iCalendar-фида пользователя,
// создавая его при первом запросе. Такой URL можно подписать в Google Calendar.
func (r *UserRepo) EnsureCalendarFeedToken(ctx context.Context, userID string) (string, error) {
	token, err := newCalendarFeedToken()
	if err != nil {
		return "", err
	}

	var out string
	err = r.client.QueryRow(ctx, `
		UPDATE users
		SET calendar_feed_token = COALESCE(calendar_feed_token, $2)
		WHERE id = $1::uuid
		RETURNING calendar_feed_token`, userID, token).Scan(&out)
	if err != nil {
		return "", fmt.Errorf("ensure calendar feed token: %w", err)
	}
	return out, nil
}

// ResetCalendarFeedToken перевыпускает приватный URL календаря.
func (r *UserRepo) ResetCalendarFeedToken(ctx context.Context, userID string) (string, error) {
	token, err := newCalendarFeedToken()
	if err != nil {
		return "", err
	}

	var out string
	err = r.client.QueryRow(ctx, `
		UPDATE users
		SET calendar_feed_token = $2
		WHERE id = $1::uuid
		RETURNING calendar_feed_token`, userID, token).Scan(&out)
	if err != nil {
		return "", fmt.Errorf("reset calendar feed token: %w", err)
	}
	return out, nil
}

// GetUserIDByCalendarFeedToken находит владельца публичного .ics-фида.
func (r *UserRepo) GetUserIDByCalendarFeedToken(ctx context.Context, token string) (string, error) {
	var userID string
	err := r.client.QueryRow(ctx, `
		SELECT id FROM users WHERE calendar_feed_token = $1`, token).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("get calendar feed user: %w", err)
	}
	return userID, nil
}

func newCalendarFeedToken() (string, error) {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("generate calendar feed token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b[:]), nil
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
