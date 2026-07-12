package handler

import (
	"errors"
	"net/http"
	"strings"
	"sync"
	"time"

	"aggregator/internal/repository"
	"aggregator/internal/service"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	auth *service.AuthService
}

func NewAuthHandler(auth *service.AuthService) *AuthHandler {
	return &AuthHandler{auth: auth}
}

// RegisterRoutes подключает auth-маршруты под /api/auth.
func (h *AuthHandler) RegisterRoutes(r gin.IRouter) {
	g := r.Group("/api/auth")
	g.POST("/register", h.register)
	g.POST("/login", RateLimitPerIP(5, time.Minute), h.login)
	g.POST("/refresh", h.refresh)
	g.POST("/telegram", h.telegram)
	g.POST("/telegram-miniapp", h.telegramMiniApp)
}

type registerRequest struct {
	Email        string `json:"email" binding:"required,email"`
	Password     string `json:"password" binding:"required,min=8"`
	Name         string `json:"name" binding:"required"`
	ReferralCode string `json:"referral_code"`
}

func (h *AuthHandler) register(c *gin.Context) {
	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}

	tokens, err := h.auth.Register(c.Request.Context(), strings.ToLower(req.Email), req.Password, req.Name, req.ReferralCode)
	if err != nil {
		if errors.Is(err, repository.ErrEmailTaken) {
			c.JSON(http.StatusConflict, gin.H{"error": "email already registered"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "registration failed"})
		return
	}

	c.JSON(http.StatusCreated, tokens)
}

type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func (h *AuthHandler) login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}

	tokens, err := h.auth.Login(c.Request.Context(), strings.ToLower(req.Email), req.Password)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "login failed"})
		return
	}

	c.JSON(http.StatusOK, tokens)
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

func (h *AuthHandler) telegram(c *gin.Context) {
	var data service.TelegramAuthData
	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}

	tokens, err := h.auth.LoginTelegram(c.Request.Context(), data)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidTelegram):
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid telegram auth data"})
		case errors.Is(err, service.ErrTelegramNotEnabled):
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "telegram login not configured"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "telegram login failed"})
		}
		return
	}

	c.JSON(http.StatusOK, tokens)
}

type telegramMiniAppRequest struct {
	InitData string `json:"init_data" binding:"required"`
}

func (h *AuthHandler) telegramMiniApp(c *gin.Context) {
	var req telegramMiniAppRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}

	tokens, err := h.auth.LoginTelegramMiniApp(c.Request.Context(), req.InitData)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidTelegram):
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid telegram mini app data"})
		case errors.Is(err, service.ErrTelegramNotEnabled):
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "telegram login not configured"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "telegram mini app login failed"})
		}
		return
	}

	c.JSON(http.StatusOK, tokens)
}

func (h *AuthHandler) refresh(c *gin.Context) {
	var req refreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}

	access, err := h.auth.Refresh(c.Request.Context(), req.RefreshToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid refresh token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"access_token": access})
}

// RateLimitPerIP — скользящее окно: не более limit запросов за window с одного IP.
func RateLimitPerIP(limit int, window time.Duration) gin.HandlerFunc {
	var mu sync.Mutex
	hits := map[string][]time.Time{}

	return func(c *gin.Context) {
		ip := c.ClientIP()
		now := time.Now()

		mu.Lock()
		recent := hits[ip][:0]
		for _, t := range hits[ip] {
			if now.Sub(t) < window {
				recent = append(recent, t)
			}
		}
		if len(recent) >= limit {
			hits[ip] = recent
			mu.Unlock()
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "too many requests"})
			return
		}
		hits[ip] = append(recent, now)
		mu.Unlock()

		c.Next()
	}
}

// RequireAuth — middleware аутентификации по Bearer access token.
// Кладёт id пользователя в контекст под ключом "user_id".
func RequireAuth(auth *service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		token, ok := strings.CutPrefix(header, "Bearer ")
		if !ok || token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing bearer token"})
			return
		}

		userID, err := auth.VerifyAccess(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			return
		}

		c.Set("user_id", userID)
		c.Next()
	}
}
