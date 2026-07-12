package repository

import (
	"context"
	"time"

	"aggregator/pkg/db"
)

// PaymentRepo — хранилище платежей ЮMoney (таблица payments).
type PaymentRepo struct {
	client db.ClientPostgres
}

func NewPaymentRepo(client db.ClientPostgres) *PaymentRepo {
	return &PaymentRepo{client: client}
}

// Payment — одна операция оплаты.
type Payment struct {
	OperationID string
	UserID      string // пусто, если платёж не привязан (unmatched)
	Email       string
	BillID      string
	Amount      string
	Months      int
	Status      string // completed | unmatched | pending
	CreatedAt   time.Time
}

// Exists сообщает, обрабатывался ли уже платёж с таким operation_id (идемпотентность).
func (r *PaymentRepo) Exists(ctx context.Context, operationID string) (bool, error) {
	var exists bool
	err := r.client.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM payments WHERE operation_id = $1)`, operationID).Scan(&exists)
	return exists, err
}

// Create сохраняет платёж. Повторный operation_id игнорируется.
func (r *PaymentRepo) Create(ctx context.Context, p Payment) error {
	var userID any
	if p.UserID != "" {
		userID = p.UserID
	}
	_, err := r.client.Exec(ctx, `
		INSERT INTO payments (operation_id, user_id, email, bill_id, amount, months, status)
		VALUES ($1, $2::uuid, $3, $4, $5::numeric, $6, $7)
		ON CONFLICT (operation_id) DO NOTHING`,
		p.OperationID, userID, p.Email, p.BillID, p.Amount, p.Months, p.Status)
	return err
}

// Get возвращает платёж по operation_id (для ручной привязки).
func (r *PaymentRepo) Get(ctx context.Context, operationID string) (*Payment, error) {
	var p Payment
	var userID *string
	err := r.client.QueryRow(ctx, `
		SELECT operation_id, user_id, email, bill_id, amount::text, months, status
		FROM payments WHERE operation_id = $1`, operationID).
		Scan(&p.OperationID, &userID, &p.Email, &p.BillID, &p.Amount, &p.Months, &p.Status)
	if err != nil {
		return nil, err
	}
	if userID != nil {
		p.UserID = *userID
	}
	return &p, nil
}

// MarkCompleted привязывает платёж к пользователю и помечает completed.
func (r *PaymentRepo) MarkCompleted(ctx context.Context, operationID, userID string) error {
	_, err := r.client.Exec(ctx, `
		UPDATE payments SET user_id = $2::uuid, status = 'completed' WHERE operation_id = $1`,
		operationID, userID)
	return err
}
