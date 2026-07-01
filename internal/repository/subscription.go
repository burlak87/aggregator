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
func (r *SubscriptionRepo) SetPlan(ctx context.Context, userID, plan string, expiresAt *time.Time, paymentID string) error {
	_, err := r.client.Exec(ctx, `
		INSERT INTO subscriptions (user_id, plan, expires_at, payment_id)
		VALUES ($1::uuid, $2, $3, $4)
		ON CONFLICT (user_id) DO UPDATE
			SET plan = EXCLUDED.plan, expires_at = EXCLUDED.expires_at, payment_id = EXCLUDED.payment_id`,
		userID, plan, expiresAt, paymentID)
	return err
}
