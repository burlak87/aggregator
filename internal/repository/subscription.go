package repository

import (
	"context"
	"time"

	"aggregator/pkg/db"
)

const (
	PlanFree    = "free"
	PlanPremium = "premium"
)

type SubscriptionRepo struct {
	client db.ClientPostgres
}

func NewSubscriptionRepo(client db.ClientPostgres) *SubscriptionRepo {
	return &SubscriptionRepo{client: client}
}

// EffectivePlan возвращает действующий план пользователя с учётом срока:
// premium считается активным только если expires_at пуст или ещё не наступил.
func (r *SubscriptionRepo) EffectivePlan(ctx context.Context, userID string) (string, error) {
	var plan string
	var expiresAt *time.Time
	err := r.client.QueryRow(ctx, `
		SELECT plan, expires_at FROM subscriptions WHERE user_id = $1::uuid`, userID).
		Scan(&plan, &expiresAt)
	if err != nil {
		// нет записи — считаем Free
		return PlanFree, nil
	}

	if plan == PlanPremium && expiresAt != nil && expiresAt.Before(time.Now()) {
		return PlanFree, nil
	}
	return plan, nil
}

// SetPlan обновляет план (используется платёжным вебхуком, TASK-037).
// При продлении сбрасывает expiry_notified_at, чтобы уведомление об истечении
// пришло и для нового срока.
func (r *SubscriptionRepo) SetPlan(ctx context.Context, userID, plan string, expiresAt *time.Time, paymentID string) error {
	_, err := r.client.Exec(ctx, `
		INSERT INTO subscriptions (user_id, plan, expires_at, payment_id)
		VALUES ($1::uuid, $2, $3, $4)
		ON CONFLICT (user_id) DO UPDATE
			SET plan = EXCLUDED.plan, expires_at = EXCLUDED.expires_at,
			    payment_id = EXCLUDED.payment_id, expiry_notified_at = NULL`,
		userID, plan, expiresAt, paymentID)
	return err
}

// ExpiringSub — подписка, срок которой скоро истекает (для уведомления).
type ExpiringSub struct {
	UserID    string
	Email     string
	ExpiresAt time.Time
}

// ListExpiring возвращает premium-подписки с expires_at в (now, cutoff], которым
// ещё не отправляли уведомление об истечении.
func (r *SubscriptionRepo) ListExpiring(ctx context.Context, cutoff time.Time) ([]ExpiringSub, error) {
	rows, err := r.client.Query(ctx, `
		SELECT s.user_id, u.email, s.expires_at
		FROM subscriptions s
		JOIN users u ON u.id = s.user_id
		WHERE s.plan = $1 AND s.expires_at IS NOT NULL
		  AND s.expires_at > now() AND s.expires_at <= $2
		  AND s.expiry_notified_at IS NULL
		  AND COALESCE(u.email, '') <> ''`, PlanPremium, cutoff)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []ExpiringSub
	for rows.Next() {
		var e ExpiringSub
		if err := rows.Scan(&e.UserID, &e.Email, &e.ExpiresAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// MarkExpiryNotified помечает, что письмо об истечении уже отправлено.
func (r *SubscriptionRepo) MarkExpiryNotified(ctx context.Context, userID string) error {
	_, err := r.client.Exec(ctx,
		`UPDATE subscriptions SET expiry_notified_at = now() WHERE user_id = $1::uuid`, userID)
	return err
}
