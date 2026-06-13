package handler

import (
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"aggregator/internal/repository"
	"aggregator/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

// OptionalAuth извлекает user_id из Bearer-токена, если он валиден, но не
// прерывает запрос при его отсутствии (для эндпоинтов, доступных анонимно).
func OptionalAuth(auth *service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if token, ok := strings.CutPrefix(header, "Bearer "); ok && token != "" {
			if userID, err := auth.VerifyAccess(token); err == nil {
				c.Set("user_id", userID)
			}
		}
		c.Next()
	}
}

// CheckPremium пропускает только пользователей с активным Premium-планом.
// Требует предварительной аутентификации (RequireAuth).
func CheckPremium(subs *repository.SubscriptionRepo) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetString("user_id")
		if userID == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		plan, err := subs.EffectivePlan(c.Request.Context(), userID)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "failed to check plan"})
			return
		}
		if plan != repository.PlanPremium {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "premium required"})
			return
		}
		c.Next()
	}
}

// CheckDailyLimit ограничивает число запросов в сутки для Free-пользователей
// через Redis-счётчик. Premium и анонимные запросы здесь не ограничиваются.
// Если Redis недоступен — лимит не применяется (fail-open).
func CheckDailyLimit(rdb *redis.Client, subs *repository.SubscriptionRepo, limit int) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetString("user_id")
		if userID == "" || rdb == nil || limit <= 0 {
			c.Next()
			return
		}

		plan, err := subs.EffectivePlan(c.Request.Context(), userID)
		if err == nil && plan == repository.PlanPremium {
			c.Next()
			return
		}

		ctx := c.Request.Context()
		key := "dailyviews:" + userID + ":" + time.Now().UTC().Format("2006-01-02")
		count, err := rdb.Incr(ctx, key).Result()
		if err != nil {
			c.Next() // fail-open
			return
		}
		if count == 1 {
			_ = rdb.Expire(ctx, key, 24*time.Hour).Err()
		}
		if count > int64(limit) {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "daily limit reached"})
			return
		}
		c.Next()
	}
}

// DailyViewLimit читает лимит из ENV DAILY_VIEW_LIMIT (default 15).
func DailyViewLimit() int {
	raw := os.Getenv("DAILY_VIEW_LIMIT")
	if raw == "" {
		return 15
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		return 15
	}
	return n
}
