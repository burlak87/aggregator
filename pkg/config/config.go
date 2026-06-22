package config

import (
	"os"
	"strconv"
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

	// Платежи (ЮKassa / ЮMoney)
	YooKassa YooKassaConfig

	// post-MVP: Kafka, файловое хранилище сегментов, gRPC/SSE — удалены как
	// артефакты предыдущего проекта (см. TASK-042). Cassandra заменена на
	// PostgreSQL (TASK-041).
}

// YooKassaConfig — реквизиты магазина ЮKassa и параметры подписки.
type YooKassaConfig struct {
	ShopID        string
	SecretKey     string
	PremiumPrice  string // сумма за месяц Premium, например "499.00"
	Currency      string // RUB
	ReturnURL     string // куда вернуть пользователя после оплаты
	PremiumPeriod time.Duration
}

func (c YooKassaConfig) Configured() bool {
	return c.ShopID != "" && c.SecretKey != ""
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
		YooKassa: YooKassaConfig{
			ShopID:        getEnv("YOOKASSA_SHOP_ID", ""),
			SecretKey:     getEnv("YOOKASSA_SECRET_KEY", ""),
			PremiumPrice:  getEnv("YOOKASSA_PREMIUM_PRICE", "499.00"),
			Currency:      getEnv("YOOKASSA_CURRENCY", "RUB"),
			ReturnURL:     getEnv("YOOKASSA_RETURN_URL", getEnv("FRONTEND_URL", "http://localhost:5173")+"/profile"),
			PremiumPeriod: parseDuration(getEnv("YOOKASSA_PREMIUM_PERIOD", "720h"), 720*time.Hour),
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
