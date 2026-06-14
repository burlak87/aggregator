package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

const mailQueueKey = "mail:queue"

// MailQueue — очередь писем в Redis (асинхронная отправка).
type MailQueue struct {
	rdb    *redis.Client
	sender Sender
}

func NewMailQueue(rdb *redis.Client, sender Sender) *MailQueue {
	return &MailQueue{rdb: rdb, sender: sender}
}

// Enqueue кладёт уведомление в очередь. Если Redis недоступен — отправляет
// синхронно (fallback).
func (q *MailQueue) Enqueue(ctx context.Context, n Notification) error {
	if q.rdb == nil {
		return q.sender.Send(n)
	}
	payload, err := json.Marshal(n)
	if err != nil {
		return err
	}
	return q.rdb.LPush(ctx, mailQueueKey, payload).Err()
}

// Worker блокирующе разбирает очередь и отправляет письма до отмены контекста.
func (q *MailQueue) Worker(ctx context.Context) error {
	if q.rdb == nil {
		return fmt.Errorf("mail queue requires redis")
	}
	log.Println("mailer: queue worker started")
	for {
		select {
		case <-ctx.Done():
			return nil
		default:
		}

		// BRPOP с таймаутом, чтобы периодически проверять ctx
		res, err := q.rdb.BRPop(ctx, 5*time.Second, mailQueueKey).Result()
		if err == redis.Nil {
			continue
		}
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			log.Printf("mailer: brpop error: %v", err)
			time.Sleep(time.Second)
			continue
		}
		if len(res) < 2 {
			continue
		}

		var n Notification
		if err := json.Unmarshal([]byte(res[1]), &n); err != nil {
			log.Printf("mailer: bad payload: %v", err)
			continue
		}
		if err := q.sender.Send(n); err != nil {
			log.Printf("mailer: send to %s failed: %v", n.To, err)
		} else {
			log.Printf("mailer: sent to %s (%q)", n.To, n.Subject)
		}
	}
}

// QueueLen возвращает текущую длину очереди (для тестов/диагностики).
func (q *MailQueue) QueueLen(ctx context.Context) (int64, error) {
	if q.rdb == nil {
		return 0, nil
	}
	return q.rdb.LLen(ctx, mailQueueKey).Result()
}
