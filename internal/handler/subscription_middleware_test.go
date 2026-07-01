package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"aggregator/internal/repository"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestCheckPremiumMiddleware(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)

	ctx := context.Background()
	var userID string
	if err := pool.QueryRow(ctx, `
		INSERT INTO users (email, name, password_hash) VALUES ($1,'P','x') RETURNING id`,
		"premium-mw-"+time.Now().Format("150405.000")+"@example.com").Scan(&userID); err != nil {
		t.Fatalf("create user: %v", err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(ctx, `DELETE FROM users WHERE id=$1::uuid`, userID) })

	subs := repository.NewSubscriptionRepo(pool)

	// триггер должен был создать free-подписку
	plan, err := subs.EffectivePlan(ctx, userID)
	if err != nil || plan != repository.PlanFree {
		t.Fatalf("новый пользователь должен иметь free-план, got %q err=%v", plan, err)
	}

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/premium",
		func(c *gin.Context) { c.Set("user_id", userID); c.Next() },
		CheckPremium(subs),
		func(c *gin.Context) { c.Status(http.StatusOK) },
	)

	// free -> 403
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/premium", nil))
	if w.Code != http.StatusForbidden {
		t.Errorf("free должен получать 403, got %d", w.Code)
	}

	// premium -> 200
	if err := subs.SetPlan(ctx, userID, repository.PlanPremium, nil, "test"); err != nil {
		t.Fatalf("SetPlan: %v", err)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/premium", nil))
	if w.Code != http.StatusOK {
		t.Errorf("premium должен проходить (200), got %d", w.Code)
	}

	// истёкший premium -> снова free -> 403
	past := time.Now().Add(-time.Hour)
	if err := subs.SetPlan(ctx, userID, repository.PlanPremium, &past, "test"); err != nil {
		t.Fatalf("SetPlan expired: %v", err)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/premium", nil))
	if w.Code != http.StatusForbidden {
		t.Errorf("истёкший premium -> 403, got %d", w.Code)
	}
}
