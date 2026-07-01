package service

import (
	"testing"
	"time"
)

// newTokenOnlyAuth создаёт AuthService без репозитория — для тестов логики токенов,
// которые не обращаются к БД (signToken / parseToken / VerifyAccess).
func newTokenOnlyAuth(secret string) *AuthService {
	return NewAuthService(nil, secret, "")
}

func TestAccessTokenRoundTrip(t *testing.T) {
	s := newTokenOnlyAuth("secret-a")

	token, err := s.signToken("user-123", "access", AccessTokenTTL)
	if err != nil {
		t.Fatalf("signToken: %v", err)
	}

	userID, err := s.VerifyAccess(token)
	if err != nil {
		t.Fatalf("VerifyAccess: %v", err)
	}
	if userID != "user-123" {
		t.Errorf("user id: want user-123, got %s", userID)
	}
}

func TestRefreshTokenNotValidAsAccess(t *testing.T) {
	s := newTokenOnlyAuth("secret-a")

	refresh, err := s.signToken("user-123", "refresh", RefreshTokenTTL)
	if err != nil {
		t.Fatalf("signToken: %v", err)
	}

	if _, err := s.VerifyAccess(refresh); err == nil {
		t.Fatal("refresh token must not be accepted as access token")
	}
}

func TestTokenWrongSecretRejected(t *testing.T) {
	signer := newTokenOnlyAuth("secret-a")
	verifier := newTokenOnlyAuth("secret-b")

	token, err := signer.signToken("user-123", "access", AccessTokenTTL)
	if err != nil {
		t.Fatalf("signToken: %v", err)
	}

	if _, err := verifier.VerifyAccess(token); err == nil {
		t.Fatal("token signed with different secret must be rejected")
	}
}

func TestExpiredTokenRejected(t *testing.T) {
	s := newTokenOnlyAuth("secret-a")

	token, err := s.signToken("user-123", "access", -time.Minute)
	if err != nil {
		t.Fatalf("signToken: %v", err)
	}

	if _, err := s.VerifyAccess(token); err == nil {
		t.Fatal("expired token must be rejected")
	}
}

func TestTokenTTLs(t *testing.T) {
	if AccessTokenTTL != 15*time.Minute {
		t.Errorf("access TTL: want 15m, got %v", AccessTokenTTL)
	}
	if RefreshTokenTTL != 30*24*time.Hour {
		t.Errorf("refresh TTL: want 30d, got %v", RefreshTokenTTL)
	}
	if BcryptCost < 12 {
		t.Errorf("bcrypt cost must be >= 12, got %d", BcryptCost)
	}
}
