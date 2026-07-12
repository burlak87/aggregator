package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"log"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"aggregator/internal/repository"
	"aggregator/pkg/config"
)

// PaymentService — приём платежей ЮMoney через «Сборы».
//
// У сборов нет попер-юзер label (проверено на реальном платеже: label приходит
// пустым), поэтому пользователь опознаётся по email плательщика, а тариф — по
// bill_id (billNumber → месяцы). Неопознанные платежи сохраняются со статусом
// unmatched и привязываются вручную через AssignPayment.
type PaymentService struct {
	cfg   config.YooMoneyConfig
	users *repository.UserRepo
	subs  *repository.SubscriptionRepo
	pays  *repository.PaymentRepo
}

func NewPaymentService(
	cfg config.YooMoneyConfig,
	users *repository.UserRepo,
	subs *repository.SubscriptionRepo,
	pays *repository.PaymentRepo,
) *PaymentService {
	return &PaymentService{cfg: cfg, users: users, subs: subs, pays: pays}
}

func (s *PaymentService) Configured() bool { return s.cfg.Configured() }

// ErrBadSign — подпись уведомления не сошлась (не от ЮMoney / подделка).
var ErrBadSign = errors.New("payments: invalid signature")

// HandleNotification проверяет подпись ЮMoney и при успешной оплате выдаёт Premium.
func (s *PaymentService) HandleNotification(ctx context.Context, rawBody []byte) error {
	if !s.verifySign(string(rawBody)) {
		return ErrBadSign
	}

	form, err := url.ParseQuery(string(rawBody))
	if err != nil {
		return err
	}

	// Тестовое уведомление (кнопка «Протестировать») — план не выдаём.
	if form.Get("test_notification") == "true" {
		log.Println("yoomoney: test notification received (signature ok)")
		return nil
	}
	// Платёж на удержании — ждём подтверждения.
	if form.Get("unaccepted") == "true" {
		return nil
	}

	operationID := form.Get("operation_id")
	if operationID == "" {
		return errors.New("payments: notification without operation_id")
	}
	// Идемпотентность: ЮMoney повторяет уведомление до получения 200.
	if exists, err := s.pays.Exists(ctx, operationID); err != nil {
		return err
	} else if exists {
		return nil
	}

	billID := form.Get("bill_id")
	email := strings.ToLower(strings.TrimSpace(form.Get("email")))

	// Определяем пользователя и срок двумя путями:
	//  - Quickpay-форма: label="<user_id>:<months>" -> прямая привязка (надёжно,
	//    Quickpay пробрасывает label в уведомление);
	//  - Сборы: срок по bill_id (billNumber->месяцы), пользователь по email.
	var userID string
	months := 0
	if uid, m, ok := splitUserLabel(form.Get("label")); ok {
		if user, err := s.users.GetByID(ctx, uid); err == nil && user != nil {
			userID, months = user.ID, m
		}
	}
	if userID == "" {
		months = s.cfg.Tiers[billID]
		if email != "" {
			if user, err := s.users.GetByEmail(ctx, email); err == nil && user != nil {
				userID = user.ID
			}
		}
	}

	p := repository.Payment{
		OperationID: operationID,
		UserID:      userID,
		Email:       email,
		BillID:      billID,
		Amount:      form.Get("withdraw_amount"),
		Months:      months,
		Status:      "unmatched",
	}
	if userID != "" && months > 0 {
		p.Status = "completed"
	}

	if err := s.pays.Create(ctx, p); err != nil {
		return err
	}

	if p.Status == "completed" && p.Months > 0 {
		if err := s.grant(ctx, p.UserID, p.Months, operationID); err != nil {
			return err
		}
		log.Printf("yoomoney: premium granted user=%s months=%d op=%s", p.UserID, p.Months, operationID)
		return nil
	}

	log.Printf("yoomoney: payment UNMATCHED op=%s email=%q bill=%s months=%d — требуется ручная привязка",
		operationID, email, billID, p.Months)
	return nil
}

// AssignPayment вручную привязывает unmatched-платёж к пользователю и выдаёт Premium.
func (s *PaymentService) AssignPayment(ctx context.Context, operationID, userID string) error {
	p, err := s.pays.Get(ctx, operationID)
	if err != nil {
		return err
	}
	months := p.Months
	if months == 0 {
		months = s.cfg.Tiers[p.BillID]
	}
	if months == 0 {
		return errors.New("payments: unknown tier for bill_id " + p.BillID)
	}
	if err := s.pays.MarkCompleted(ctx, operationID, userID); err != nil {
		return err
	}
	return s.grant(ctx, userID, months, operationID)
}

func (s *PaymentService) grant(ctx context.Context, userID string, months int, operationID string) error {
	expires := time.Now().AddDate(0, months, 0)
	return s.subs.SetPlan(ctx, userID, repository.PlanPremium, &expires, operationID)
}

// verifySign проверяет подпись ЮMoney: sign = HMAC-SHA256(secret, msg), где
// msg = все параметры кроме sign, отсортированные по имени, склеенные "key=value"
// через "&", значения — в том url-encoded виде, как пришли в теле запроса.
func (s *PaymentService) verifySign(rawBody string) bool {
	pairs := make([]string, 0, 16)
	var got string
	for _, kv := range strings.Split(rawBody, "&") {
		if strings.HasPrefix(kv, "sign=") {
			got = strings.TrimPrefix(kv, "sign=")
			continue
		}
		pairs = append(pairs, kv)
	}
	if got == "" || s.cfg.NotificationSecret == "" {
		return false
	}
	sort.Slice(pairs, func(i, j int) bool { return keyOf(pairs[i]) < keyOf(pairs[j]) })

	mac := hmac.New(sha256.New, []byte(s.cfg.NotificationSecret))
	mac.Write([]byte(strings.Join(pairs, "&")))
	want := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(want), []byte(got))
}

func keyOf(pair string) string {
	if i := strings.IndexByte(pair, '='); i >= 0 {
		return pair[:i]
	}
	return pair
}

// splitUserLabel разбирает label вида "<user_id>:<months>" из Quickpay-формы.
// UUID не содержит ':', поэтому режем по последнему двоеточию.
func splitUserLabel(label string) (userID string, months int, ok bool) {
	i := strings.LastIndex(label, ":")
	if i <= 0 {
		return "", 0, false
	}
	m, err := strconv.Atoi(label[i+1:])
	if err != nil || m <= 0 {
		return "", 0, false
	}
	return label[:i], m, true
}
