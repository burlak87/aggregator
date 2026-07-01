package config

import (
	"testing"
	"time"
)

func TestLoadDefaults(t *testing.T) {
	// окружение чистое (t.Setenv гарантирует восстановление)
	for _, k := range []string{"ENV", "HTTP_PORT", "POSTGRES_DSN", "TELEGRAM_BOT_TOKEN", "PARSE_INTERVAL"} {
		t.Setenv(k, "")
	}

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.HTTPPort != ":8080" {
		t.Errorf("HTTPPort default: %q", cfg.HTTPPort)
	}
	if cfg.PostgresDSN == "" || !contains(cfg.PostgresDSN, "aggregator") {
		t.Errorf("PostgresDSN должен указывать на базу aggregator: %q", cfg.PostgresDSN)
	}
	if cfg.ParseInterval != 6*time.Hour {
		t.Errorf("ParseInterval default: %v", cfg.ParseInterval)
	}
}

func TestLoadFromEnv(t *testing.T) {
	t.Setenv("TELEGRAM_BOT_TOKEN", "test")
	t.Setenv("GEMINI_API_KEY", "gkey")
	t.Setenv("PARSE_INTERVAL", "1m")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.TelegramBotToken != "test" {
		t.Errorf("TelegramBotToken: %q", cfg.TelegramBotToken)
	}
	if cfg.GeminiAPIKey != "gkey" {
		t.Errorf("GeminiAPIKey: %q", cfg.GeminiAPIKey)
	}
	if cfg.ParseInterval != time.Minute {
		t.Errorf("ParseInterval from env: %v", cfg.ParseInterval)
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || indexOf(s, sub) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
