package service

import (
	"context"
	"log"
	"math"
	"time"

	"aggregator/internal/repository"
)

// ExpiryNotifier рассылает письма о скором истечении Premium-подписки
// (критерий #4 TASK-037). Автопродления нет — оплата сбора разовая, поэтому
// пользователю напоминаем продлить вручную.
type ExpiryNotifier struct {
	subs   *repository.SubscriptionRepo
	queue  *MailQueue
	appURL string
	before time.Duration // за сколько до истечения слать письмо
}

func NewExpiryNotifier(subs *repository.SubscriptionRepo, queue *MailQueue, appURL string, before time.Duration) *ExpiryNotifier {
	return &ExpiryNotifier{subs: subs, queue: queue, appURL: appURL, before: before}
}

// Run находит подписки, истекающие в ближайшие before, ставит письма в очередь
// и помечает их, чтобы не слать повторно. Возвращает число отправленных.
func (n *ExpiryNotifier) Run(ctx context.Context) (int, error) {
	cutoff := time.Now().Add(n.before)
	subs, err := n.subs.ListExpiring(ctx, cutoff)
	if err != nil {
		return 0, err
	}

	sent := 0
	for _, s := range subs {
		daysLeft := int(math.Ceil(time.Until(s.ExpiresAt).Hours() / 24))
		if daysLeft < 1 {
			daysLeft = 1
		}
		subject, body, err := RenderPremiumExpiry(daysLeft, n.appURL)
		if err != nil {
			log.Printf("expiry notice: render user=%s err=%v", s.UserID, err)
			continue
		}
		if err := n.queue.Enqueue(ctx, Notification{
			Channel: "email", To: s.Email, Subject: subject, Body: body,
		}); err != nil {
			log.Printf("expiry notice: enqueue user=%s err=%v", s.UserID, err)
			continue
		}
		if err := n.subs.MarkExpiryNotified(ctx, s.UserID); err != nil {
			log.Printf("expiry notice: mark user=%s err=%v", s.UserID, err)
			continue
		}
		sent++
	}
	return sent, nil
}
