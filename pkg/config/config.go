package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Env         string
	HTTPPort    string
	PostgresDSN string
	Redis       RedisConfig

	// Telegram-бот
	TelegramBotToken string

	// AI-провайдеры и прокси
	GeminiAPIKey string
	GroqAPIKey   string
	ProxyURL     string

	// SMTP для email-уведомлений
	SMTP SMTPConfig

	// OAuth
	GoogleClientID     string
	GoogleClientSecret string
	GitHubClientID     string
	GitHubClientSecret string
	OAuthRedirectBase  string // базовый URL для callback (http://localhost:8081)
	FrontendURL        string // куда редиректить с токенами после OAuth

	// Интервал фонового парсинга
	ParseInterval time.Duration

	// Платежи ЮMoney (Сборы)
	YooMoney YooMoneyConfig

	// post-MVP: Kafka, файловое хранилище сегментов, gRPC/SSE — удалены как
	// артефакты предыдущего проекта (см. TASK-042). Cassandra заменена на
	// PostgreSQL (TASK-041).
}

// YooMoneyConfig — приём платежей ЮMoney через «Сборы» (fundraise).
// У сборов нет попер-юзер label, поэтому платёж привязывается к пользователю
// по email плательщика, а тариф — по bill_id (billNumber сбора → месяцы).
type YooMoneyConfig struct {
	NotificationSecret string         // секрет для проверки подписи sign (HMAC-SHA256)
	AdminToken         string         // токен для ручной привязки unmatched-платежей
	Tiers              map[string]int // billNumber -> срок подписки в месяцах
}

func (c YooMoneyConfig) Configured() bool {
	return c.NotificationSecret != ""
}

// defaultYooMoneyTiers — текущие сборы (обновить при пересоздании сборов или
// задать через YOOMONEY_TIERS="bill:months,...").
// Цены сборов: 1IN883RJUF6=1499₽ (3 мес), 1IN87NPE0I5=2999₽ (6 мес) — сопоставление
// billNumber->месяцы синхронизировано с кнопками в ProfileView.vue.
const defaultYooMoneyTiers = "1IP3ERSHCPN.260702:1,1IN883RJUF6.260629:3,1IN87NPE0I5.260629:6,1IN8GGKFEHJ.260629:12"

// parseTiers разбирает "bill:months,bill:months" в map[billNumber]months.
func parseTiers(s string) map[string]int {
	m := map[string]int{}
	for _, part := range strings.Split(s, ",") {
		kv := strings.SplitN(strings.TrimSpace(part), ":", 2)
		if len(kv) != 2 {
			continue
		}
		months, err := strconv.Atoi(strings.TrimSpace(kv[1]))
		if err != nil || months <= 0 {
			continue
		}
		m[strings.TrimSpace(kv[0])] = months
	}
	return m
}

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

type SMTPConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	From     string
}

func Load() (*Config, error) {
	cfg := &Config{
		Env:              getEnv("ENV", "development"),
		HTTPPort:         getEnv("HTTP_PORT", ":8080"),
		PostgresDSN:      getEnv("POSTGRES_DSN", "postgres://postgres:postgres@localhost:5432/aggregator?sslmode=disable"),
		TelegramBotToken: getEnv("TELEGRAM_BOT_TOKEN", ""),
		GeminiAPIKey:     getEnv("GEMINI_API_KEY", ""),
		GroqAPIKey:       getEnv("GROQ_API_KEY", ""),
		ProxyURL:         getEnv("PROXY_URL", ""),
		ParseInterval:    parseDuration(getEnv("PARSE_INTERVAL", "6h"), 6*time.Hour),
		SMTP: SMTPConfig{
			Host:     getEnv("SMTP_HOST", ""),
			Port:     getEnv("SMTP_PORT", "587"),
			User:     getEnv("SMTP_USER", ""),
			Password: getEnv("SMTP_PASSWORD", ""),
			From:     getEnv("SMTP_FROM", ""),
		},
		GoogleClientID:     getEnv("GOOGLE_CLIENT_ID", ""),
		GoogleClientSecret: getEnv("GOOGLE_CLIENT_SECRET", ""),
		GitHubClientID:     getEnv("GITHUB_CLIENT_ID", ""),
		GitHubClientSecret: getEnv("GITHUB_CLIENT_SECRET", ""),
		OAuthRedirectBase:  getEnv("OAUTH_REDIRECT_BASE", "http://localhost:8081"),
		FrontendURL:        getEnv("FRONTEND_URL", "http://localhost:5173"),
		YooMoney: YooMoneyConfig{
			NotificationSecret: getEnv("YOOMONEY_NOTIFICATION_SECRET", ""),
			AdminToken:         getEnv("YOOMONEY_ADMIN_TOKEN", ""),
			Tiers:              parseTiers(getEnv("YOOMONEY_TIERS", defaultYooMoneyTiers)),
		},
	}

	cfg.Redis.Addr = getEnv("REDIS_ADDR", "localhost:6379")
	cfg.Redis.Password = getEnv("REDIS_PASSWORD", "")
	cfg.Redis.DB, _ = strconv.Atoi(getEnv("REDIS_DB", "0"))

	return cfg, nil
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

func parseDuration(s string, fallback time.Duration) time.Duration {
	d, err := time.ParseDuration(s)
	if err != nil {
		return fallback
	}
	return d
}
