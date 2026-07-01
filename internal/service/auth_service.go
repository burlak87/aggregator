package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"aggregator/internal/models"
	"aggregator/internal/repository"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

const (
	BcryptCost      = 12
	AccessTokenTTL  = 15 * time.Minute
	RefreshTokenTTL = 30 * 24 * time.Hour
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrInvalidToken       = errors.New("invalid token")
	ErrInvalidTelegram    = errors.New("invalid telegram auth data")
	ErrTelegramNotEnabled = errors.New("telegram login not configured")
)

// TelegramAuthData — поля из Telegram Login Widget.
type TelegramAuthData struct {
	ID        string `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Username  string `json:"username"`
	PhotoURL  string `json:"photo_url"`
	AuthDate  string `json:"auth_date"`
	Hash      string `json:"hash"`
}

type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type AuthService struct {
	users    *repository.UserRepo
	secret   []byte
	botToken string
}

func NewAuthService(users *repository.UserRepo, secret, botToken string) *AuthService {
	return &AuthService{users: users, secret: []byte(secret), botToken: botToken}
}

func (s *AuthService) Register(ctx context.Context, email, password, name string) (*TokenPair, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), BcryptCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	id, err := s.users.Create(ctx, email, name, string(hash))
	if err != nil {
		return nil, err
	}

	return s.issueTokens(id)
}

func (s *AuthService) Login(ctx context.Context, email, password string) (*TokenPair, error) {
	user, err := s.users.GetByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	if user == nil || user.PasswordHash == "" {
		return nil, ErrInvalidCredentials
	}

	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		return nil, ErrInvalidCredentials
	}

	return s.issueTokens(user.ID)
}

// OAuthProfile — профиль пользователя, полученный от OAuth-провайдера.
type OAuthProfile struct {
	Email    string
	Name     string
	Avatar   string
	Provider string // google | github
}

// LoginOAuth создаёт/связывает аккаунт по OAuth-профилю и выдаёт токены.
func (s *AuthService) LoginOAuth(ctx context.Context, p OAuthProfile) (*TokenPair, error) {
	if p.Email == "" {
		return nil, fmt.Errorf("oauth: empty email")
	}
	id, err := s.users.UpsertOAuthUser(ctx, p.Email, p.Name, p.Avatar, p.Provider)
	if err != nil {
		return nil, err
	}
	return s.issueTokens(id)
}

// LoginTelegram верифицирует подпись данных Telegram Login Widget и
// создаёт/привязывает аккаунт по telegram_id, возвращая пару токенов.
func (s *AuthService) LoginTelegram(ctx context.Context, data TelegramAuthData) (*TokenPair, error) {
	if s.botToken == "" {
		return nil, ErrTelegramNotEnabled
	}
	if !VerifyTelegramAuth(data, s.botToken) {
		return nil, ErrInvalidTelegram
	}

	tgID, err := strconv.ParseInt(data.ID, 10, 64)
	if err != nil || tgID == 0 {
		return nil, ErrInvalidTelegram
	}

	user, err := s.users.GetByTelegramID(ctx, tgID)
	if err != nil {
		return nil, err
	}

	var userID string
	if user != nil {
		userID = user.ID
	} else {
		name := strings.TrimSpace(data.FirstName + " " + data.LastName)
		if name == "" {
			name = data.Username
		}
		userID, err = s.users.CreateTelegramUser(ctx, tgID, name, data.PhotoURL)
		if err != nil {
			return nil, err
		}
	}

	return s.issueTokens(userID)
}

// VerifyTelegramAuth проверяет HMAC-SHA256 подпись данных Telegram Login Widget.
// secret_key = SHA256(bot_token); data_check_string — отсортированные «key=value»
// (кроме hash), соединённые \n.
func VerifyTelegramAuth(data TelegramAuthData, botToken string) bool {
	if data.Hash == "" {
		return false
	}

	fields := map[string]string{
		"id":         data.ID,
		"first_name": data.FirstName,
		"last_name":  data.LastName,
		"username":   data.Username,
		"photo_url":  data.PhotoURL,
		"auth_date":  data.AuthDate,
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
	dataCheckString := strings.Join(parts, "\n")

	secret := sha256.Sum256([]byte(botToken))
	mac := hmac.New(sha256.New, secret[:])
	mac.Write([]byte(dataCheckString))
	expected := hex.EncodeToString(mac.Sum(nil))

	return hmac.Equal([]byte(expected), []byte(data.Hash))
}

// Refresh выпускает новый access token по действующему refresh token.
func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (string, error) {
	userID, err := s.parseToken(refreshToken, "refresh")
	if err != nil {
		return "", err
	}

	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return "", err
	}
	if user == nil {
		return "", ErrInvalidToken
	}

	return s.signToken(userID, "access", AccessTokenTTL)
}

// VerifyAccess проверяет access token и возвращает id пользователя.
func (s *AuthService) VerifyAccess(token string) (string, error) {
	return s.parseToken(token, "access")
}

func (s *AuthService) GetUser(ctx context.Context, id string) (*models.User, error) {
	return s.users.GetByID(ctx, id)
}

func (s *AuthService) issueTokens(userID string) (*TokenPair, error) {
	access, err := s.signToken(userID, "access", AccessTokenTTL)
	if err != nil {
		return nil, err
	}
	refresh, err := s.signToken(userID, "refresh", RefreshTokenTTL)
	if err != nil {
		return nil, err
	}
	return &TokenPair{AccessToken: access, RefreshToken: refresh}, nil
}

func (s *AuthService) signToken(userID, typ string, ttl time.Duration) (string, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"sub": userID,
		"typ": typ,
		"iat": now.Unix(),
		"exp": now.Add(ttl).Unix(),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.secret)
}

func (s *AuthService) parseToken(token, wantType string) (string, error) {
	parsed, err := jwt.Parse(token, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return s.secret, nil
	})
	if err != nil || !parsed.Valid {
		return "", ErrInvalidToken
	}

	claims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok {
		return "", ErrInvalidToken
	}
	if typ, _ := claims["typ"].(string); typ != wantType {
		return "", ErrInvalidToken
	}

	sub, _ := claims["sub"].(string)
	if sub == "" {
		return "", ErrInvalidToken
	}
	return sub, nil
}
