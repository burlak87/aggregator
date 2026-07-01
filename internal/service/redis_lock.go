package service

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisLock — простой распределённый лок поверх Redis (SET NX PX).
type RedisLock struct {
	client *redis.Client
}

func NewRedisLock(client *redis.Client) *RedisLock {
	return &RedisLock{client: client}
}

// TryLock пытается захватить лок key на ttl. Возвращает acquired и функцию
// release. Если client == nil (Redis недоступен), считаем лок захваченным
// (одиночный инстанс без распределённой блокировки).
func (l *RedisLock) TryLock(ctx context.Context, key string, ttl time.Duration) (bool, func()) {
	noop := func() {}
	if l == nil || l.client == nil {
		return true, noop
	}

	ok, err := l.client.SetNX(ctx, key, "1", ttl).Result()
	if err != nil || !ok {
		return false, noop
	}

	release := func() {
		releaseCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = l.client.Del(releaseCtx, key).Err()
	}
	return true, release
}
