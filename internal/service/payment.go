package service

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"aggregator/internal/repository"
	"aggregator/pkg/config"
)

// PaymentService — интеграция с ЮKassa: создание платёжной сессии и обработка
// webhook-уведомлений об успешной оплате (обновление плана на premium).
type PaymentService struct {
	cfg     config.YooKassaConfig
	subs    *repository.SubscriptionRepo
	apiBase string
	client  *http.Client
}

func NewPaymentService(cfg config.YooKassaConfig, subs *repository.SubscriptionRepo) *PaymentService {
	return &PaymentService{
		cfg:     cfg,
		subs:    subs,
		apiBase: "https://api.yookassa.ru",
		client:  &http.Client{Timeout: 20 * time.Second},
	}
}

func (s *PaymentService) Configured() bool { return s.cfg.Configured() }

// CreateSessionResult — результат создания платёжной сессии.
type CreateSessionResult struct {
	PaymentID       string `json:"payment_id"`
	ConfirmationURL string `json:"confirmation_url"`
	Status          string `json:"status"`
}

// ЮKassa payment object (нужные поля).
type yooPayment struct {
	ID           string `json:"id"`
	Status       string `json:"status"`
	Confirmation struct {
		ConfirmationURL string `json:"confirmation_url"`
	} `json:"confirmation"`
	Metadata map[string]string `json:"metadata"`
}

// CreateSession создаёт платёж в ЮKassa и возвращает ссылку на оплату.
func (s *PaymentService) CreateSession(ctx context.Context, userID string) (*CreateSessionResult, error) {
	if !s.Configured() {
		return nil, fmt.Errorf("payments: yookassa is not configured")
	}

	body := map[string]any{
		"amount":       map[string]string{"value": s.cfg.PremiumPrice, "currency": s.cfg.Currency},
		"capture":      true,
		"confirmation": map[string]string{"type": "redirect", "return_url": s.cfg.ReturnURL},
		"description":  "Premium-подписка Job Aggregator",
		"metadata":     map[string]string{"user_id": userID, "plan": repository.PlanPremium},
	}
	payload, _ := json.Marshal(body)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.apiBase+"/v3/payments", bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotence-Key", randomKey())
	req.SetBasicAuth(s.cfg.ShopID, s.cfg.SecretKey)

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("payments: create: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("payments: yookassa status %d: %s", resp.StatusCode, string(b))
	}

	var p yooPayment
	if err := json.NewDecoder(resp.Body).Decode(&p); err != nil {
		return nil, fmt.Errorf("payments: decode: %w", err)
	}
	return &CreateSessionResult{
		PaymentID:       p.ID,
		ConfirmationURL: p.Confirmation.ConfirmationURL,
		Status:          p.Status,
	}, nil
}

// webhookNotification — тело уведомления ЮKassa.
type webhookNotification struct {
	Event  string     `json:"event"`
	Object yooPayment `json:"object"`
}

// HandleWebhook разбирает уведомление и при успешной оплате выдаёт premium.
// Возвращает true, если план был обновлён.
func (s *PaymentService) HandleWebhook(ctx context.Context, raw []byte) (bool, error) {
	var n webhookNotification
	if err := json.Unmarshal(raw, &n); err != nil {
		return false, fmt.Errorf("payments: webhook decode: %w", err)
	}

	// Реагируем только на успешную оплату.
	if n.Event != "payment.succeeded" || n.Object.Status != "succeeded" {
		return false, nil
	}
	userID := n.Object.Metadata["user_id"]
	if userID == "" {
		return false, fmt.Errorf("payments: webhook without user_id")
	}

	expires := time.Now().Add(s.cfg.PremiumPeriod)
	if err := s.subs.SetPlan(ctx, userID, repository.PlanPremium, &expires, n.Object.ID); err != nil {
		return false, fmt.Errorf("payments: set plan: %w", err)
	}
	return true, nil
}

func randomKey() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
