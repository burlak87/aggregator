package handler

import (
	"context"
	"net/http"
	"strings"
	"time"

	"aggregator/pkg/config"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type ReadinessHandler struct {
	pool      *pgxpool.Pool
	redis     *redis.Client
	cfg       *config.Config
	jwtSecret string
}

func NewReadinessHandler(pool *pgxpool.Pool, redis *redis.Client, cfg *config.Config, jwtSecret string) *ReadinessHandler {
	return &ReadinessHandler{pool: pool, redis: redis, cfg: cfg, jwtSecret: jwtSecret}
}

func (h *ReadinessHandler) RegisterRoutes(r gin.IRouter) {
	r.GET("/ready", h.ready)
}

type readinessCheck struct {
	Name     string `json:"name"`
	Status   string `json:"status"`
	Severity string `json:"severity"`
	Message  string `json:"message"`
}

func (h *ReadinessHandler) ready(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	checks := []readinessCheck{}
	status := "ok"
	add := func(check readinessCheck) {
		checks = append(checks, check)
		if check.Status == "fail" {
			status = "fail"
		} else if check.Status == "warn" && status == "ok" {
			status = "degraded"
		}
	}

	if err := h.pool.Ping(ctx); err != nil {
		add(readinessCheck{Name: "postgres", Status: "fail", Severity: "critical", Message: "PostgreSQL недоступен"})
	} else {
		add(readinessCheck{Name: "postgres", Status: "ok", Severity: "critical", Message: "PostgreSQL доступен"})
	}

	if h.redis == nil {
		add(readinessCheck{Name: "redis", Status: "fail", Severity: "critical", Message: "Redis-клиент не инициализирован"})
	} else if err := h.redis.Ping(ctx).Err(); err != nil {
		add(readinessCheck{Name: "redis", Status: "fail", Severity: "critical", Message: "Redis недоступен"})
	} else {
		add(readinessCheck{Name: "redis", Status: "ok", Severity: "critical", Message: "Redis доступен"})
	}

	for _, check := range h.configChecks() {
		add(check)
	}

	httpStatus := http.StatusOK
	if status == "fail" {
		httpStatus = http.StatusServiceUnavailable
	}
	c.JSON(httpStatus, gin.H{"status": status, "checks": checks})
}

func (h *ReadinessHandler) configChecks() []readinessCheck {
	if h.cfg == nil {
		return []readinessCheck{{Name: "config", Status: "warn", Severity: "optional", Message: "Конфиг не передан в router"}}
	}

	production := h.cfg.Env == "production"
	checks := []readinessCheck{
		secretCheck("jwt_secret", h.jwtSecret != "" && !strings.Contains(h.jwtSecret, "dev-insecure"), production, "JWT_SECRET задан"),
		secretCheck("ai_provider", h.cfg.GeminiAPIKey != "" || h.cfg.GroqAPIKey != "", false, "Настроен хотя бы один AI-провайдер"),
		secretCheck("telegram_bot", h.cfg.TelegramBotToken != "", false, "TELEGRAM_BOT_TOKEN задан для бота и Mini App"),
		secretCheck("yoomoney", h.cfg.YooMoney.NotificationSecret != "", false, "YOOMONEY_NOTIFICATION_SECRET задан для платежей"),
	}

	smtpReady := h.cfg.SMTP.Host != "" && h.cfg.SMTP.User != "" && h.cfg.SMTP.Password != "" && h.cfg.SMTP.From != ""
	checks = append(checks, secretCheck("smtp", smtpReady, false, "SMTP полностью настроен для email-уведомлений"))

	if production {
		checks = append(checks,
			secretCheck("frontend_url_https", strings.HasPrefix(h.cfg.FrontendURL, "https://"), true, "FRONTEND_URL использует HTTPS"),
			secretCheck("oauth_redirect_https", strings.HasPrefix(h.cfg.OAuthRedirectBase, "https://"), true, "OAUTH_REDIRECT_BASE использует HTTPS"),
		)
	}

	return checks
}

func secretCheck(name string, ok bool, critical bool, okMessage string) readinessCheck {
	if ok {
		return readinessCheck{Name: name, Status: "ok", Severity: severity(critical), Message: okMessage}
	}
	if critical {
		return readinessCheck{Name: name, Status: "fail", Severity: "critical", Message: okMessage + ": не настроено"}
	}
	return readinessCheck{Name: name, Status: "warn", Severity: severity(critical), Message: okMessage + ": не настроено"}
}

func severity(critical bool) string {
	if critical {
		return "critical"
	}
	return "optional"
}
