package service

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strings"
	"testing"

	"aggregator/pkg/config"
)

// makeSign повторяет боевую формулу ЮMoney для формирования подписи в тесте.
func makeSign(secret string, pairs []string) string {
	cp := append([]string(nil), pairs...)
	sort.Slice(cp, func(i, j int) bool { return keyOf(cp[i]) < keyOf(cp[j]) })
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(strings.Join(cp, "&")))
	return hex.EncodeToString(mac.Sum(nil))
}

func TestVerifySign(t *testing.T) {
	const secret = "dummy-notification-secret"
	svc := &PaymentService{cfg: config.YooMoneyConfig{NotificationSecret: secret}}

	// Набор полей как в реальном уведомлении сбора (включая пустые и
	// percent-encoded datetime), но с фиктивным секретом.
	pairs := []string{
		"notification_type=card-incoming",
		"bill_id=1IP3ERSHCPN.260702",
		"amount=4.85",
		"withdraw_amount=5.00",
		"codepro=false",
		"unaccepted=false",
		"label=",
		"email=",
		"datetime=2026-07-02T15%3A55%3A31Z",
		"operation_id=836322931292474084",
		"currency=643",
	}
	body := strings.Join(pairs, "&") + "&sign=" + makeSign(secret, pairs)

	if !svc.verifySign(body) {
		t.Fatal("валидная подпись отклонена")
	}

	// Подделка суммы должна ломать подпись.
	tampered := strings.Replace(body, "amount=4.85", "amount=9999.00", 1)
	if svc.verifySign(tampered) {
		t.Fatal("подделанная подпись принята")
	}

	// Без секрета — всегда отказ.
	empty := &PaymentService{cfg: config.YooMoneyConfig{}}
	if empty.verifySign(body) {
		t.Fatal("подпись принята при пустом секрете")
	}

	// Отсутствие sign — отказ.
	if svc.verifySign(strings.Join(pairs, "&")) {
		t.Fatal("принято уведомление без sign")
	}
}
