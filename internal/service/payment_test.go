package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"aggregator/pkg/config"
)

func testYooCfg() config.YooKassaConfig {
	return config.YooKassaConfig{
		ShopID:        "shop",
		SecretKey:     "secret",
		PremiumPrice:  "499.00",
		Currency:      "RUB",
		ReturnURL:     "http://localhost:5173/profile",
		PremiumPeriod: 720 * time.Hour,
	}
}

func TestPaymentCreateSession(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v3/payments" || r.Method != http.MethodPost {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		if user, pass, ok := r.BasicAuth(); !ok || user != "shop" || pass != "secret" {
			t.Errorf("basic auth missing/wrong")
		}
		if r.Header.Get("Idempotence-Key") == "" {
			t.Errorf("Idempotence-Key missing")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"pay-1","status":"pending","confirmation":{"confirmation_url":"https://yoomoney/pay"}}`))
	}))
	defer srv.Close()

	s := NewPaymentService(testYooCfg(), nil)
	s.apiBase = srv.URL

	res, err := s.CreateSession(context.Background(), "user-123")
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	if res.PaymentID != "pay-1" || res.ConfirmationURL != "https://yoomoney/pay" {
		t.Fatalf("unexpected result: %+v", res)
	}
}

func TestPaymentCreateSessionNotConfigured(t *testing.T) {
	s := NewPaymentService(config.YooKassaConfig{}, nil)
	if _, err := s.CreateSession(context.Background(), "u"); err == nil {
		t.Fatal("expected error when not configured")
	}
}

func TestPaymentWebhookIgnoresPending(t *testing.T) {
	s := NewPaymentService(testYooCfg(), nil) // subs не используется на этом пути
	updated, err := s.HandleWebhook(context.Background(), []byte(`{"event":"payment.waiting_for_capture","object":{"status":"pending"}}`))
	if err != nil {
		t.Fatalf("HandleWebhook: %v", err)
	}
	if updated {
		t.Fatal("pending payment must not update plan")
	}
}

func TestPaymentWebhookMissingUserID(t *testing.T) {
	s := NewPaymentService(testYooCfg(), nil)
	_, err := s.HandleWebhook(context.Background(), []byte(`{"event":"payment.succeeded","object":{"status":"succeeded","metadata":{}}}`))
	if err == nil {
		t.Fatal("expected error for missing user_id")
	}
}
