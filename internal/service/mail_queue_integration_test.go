package service

import (
	"context"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

type fakeSender struct {
	mu   sync.Mutex
	sent []Notification
}

func (f *fakeSender) Send(n Notification) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sent = append(f.sent, n)
	return nil
}

func (f *fakeSender) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.sent)
}

func TestMailQueueEnqueueAndWorker(t *testing.T) {
	if os.Getenv("TEST_DATABASE_URL") == "" {
		t.Skip("integration env not set")
	}
	addr := os.Getenv("TEST_REDIS_ADDR")
	if addr == "" {
		addr = "localhost:6379"
	}
	rdb := redis.NewClient(&redis.Options{Addr: addr})
	ctx := context.Background()
	if err := rdb.Ping(ctx).Err(); err != nil {
		t.Skipf("redis недоступен: %v", err)
	}
	t.Cleanup(func() { _ = rdb.Del(context.Background(), mailQueueKey); _ = rdb.Close() })
	_ = rdb.Del(ctx, mailQueueKey)

	sender := &fakeSender{}
	q := NewMailQueue(rdb, sender)

	for i := 0; i < 3; i++ {
		if err := q.Enqueue(ctx, Notification{Channel: "email", To: "u@example.com", Subject: "s", Body: "b"}); err != nil {
			t.Fatalf("Enqueue: %v", err)
		}
	}
	if n, _ := q.QueueLen(ctx); n != 3 {
		t.Fatalf("ожидали 3 в очереди, got %d", n)
	}

	workerCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() { _ = q.Worker(workerCtx); close(done) }()

	// ждём обработки всех писем
	deadline := time.After(10 * time.Second)
	for sender.count() < 3 {
		select {
		case <-deadline:
			cancel()
			t.Fatalf("воркер обработал только %d из 3", sender.count())
		case <-time.After(50 * time.Millisecond):
		}
	}
	cancel()
	<-done

	if n, _ := q.QueueLen(ctx); n != 0 {
		t.Errorf("очередь должна быть пуста, осталось %d", n)
	}
}
