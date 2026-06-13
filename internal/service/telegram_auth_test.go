package service

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strings"
	"testing"
)

// signTelegram вычисляет корректный hash для данных Telegram Login Widget.
func signTelegram(data TelegramAuthData, botToken string) string {
	fields := map[string]string{
		"id": data.ID, "first_name": data.FirstName, "last_name": data.LastName,
		"username": data.Username, "photo_url": data.PhotoURL, "auth_date": data.AuthDate,
	}
	keys := make([]string, 0, len(fields))
	for k, v := range fields {
		if v != "" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+"="+fields[k])
	}
	secret := sha256.Sum256([]byte(botToken))
	mac := hmac.New(sha256.New, secret[:])
	mac.Write([]byte(strings.Join(parts, "\n")))
	return hex.EncodeToString(mac.Sum(nil))
}

func TestVerifyTelegramAuthValid(t *testing.T) {
	const token = "123456:test-bot-token"
	data := TelegramAuthData{ID: "777", FirstName: "Ivan", Username: "ivan", AuthDate: "1700000000"}
	data.Hash = signTelegram(data, token)

	if !VerifyTelegramAuth(data, token) {
		t.Error("валидная подпись должна приниматься")
	}
}

func TestVerifyTelegramAuthForged(t *testing.T) {
	const token = "123456:test-bot-token"
	data := TelegramAuthData{ID: "777", FirstName: "Ivan", AuthDate: "1700000000"}
	data.Hash = signTelegram(data, token)

	// подделка поля после подписи -> подпись не сходится
	data.FirstName = "Mallory"
	if VerifyTelegramAuth(data, token) {
		t.Error("подделанные данные не должны проходить проверку")
	}

	// неверный hash
	bad := TelegramAuthData{ID: "777", FirstName: "Ivan", AuthDate: "1700000000", Hash: "deadbeef"}
	if VerifyTelegramAuth(bad, token) {
		t.Error("неверный hash не должен проходить")
	}

	// пустой hash
	if VerifyTelegramAuth(TelegramAuthData{ID: "777"}, token) {
		t.Error("пустой hash не должен проходить")
	}

	// другой bot token
	if VerifyTelegramAuth(data, "another-token") {
		t.Error("подпись с другим токеном не должна проходить")
	}
}
