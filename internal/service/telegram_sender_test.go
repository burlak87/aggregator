package service

import (
	"context"
	"testing"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

type mockTGAPI struct {
	lastChatID int64
	lastText   string
	calls      int
}

func (m *mockTGAPI) SendMessage(_ context.Context, params *bot.SendMessageParams) (*models.Message, error) {
	m.calls++
	m.lastChatID = params.ChatID.(int64)
	m.lastText = params.Text
	return &models.Message{}, nil
}

func TestTelegramSender_Send(t *testing.T) {
	mock := &mockTGAPI{}
	s := &TelegramSender{api: mock}

	if err := s.Send(Notification{Channel: "telegram", To: "12345", Subject: "Hi", Body: "body"}); err != nil {
		t.Fatalf("Send: %v", err)
	}
	if mock.calls != 1 || mock.lastChatID != 12345 {
		t.Fatalf("unexpected call: calls=%d chat=%d", mock.calls, mock.lastChatID)
	}
}

func TestTelegramSender_InvalidChatID(t *testing.T) {
	s := &TelegramSender{api: &mockTGAPI{}}
	if err := s.Send(Notification{Channel: "telegram", To: "not-a-number"}); err == nil {
		t.Fatal("expected error for invalid chat id")
	}
}

// SenderService должен делегировать зарегистрированному транспорту.
func TestSenderService_DispatchToTelegram(t *testing.T) {
	mock := &mockTGAPI{}
	svc := NewSenderService()
	svc.Register("telegram", &TelegramSender{api: mock})

	if err := svc.Send(Notification{Channel: "telegram", To: "777", Body: "hello"}); err != nil {
		t.Fatalf("Send: %v", err)
	}
	if mock.calls != 1 {
		t.Fatalf("expected transport called once, got %d", mock.calls)
	}
}
