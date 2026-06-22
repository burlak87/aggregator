package handler

import (
	"io"
	"net/http"

	"aggregator/internal/service"

	"github.com/gin-gonic/gin"
)

// PaymentHandler — создание платёжной сессии и приём webhook ЮKassa.
type PaymentHandler struct {
	payments *service.PaymentService
	auth     *service.AuthService
}

func NewPaymentHandler(payments *service.PaymentService, auth *service.AuthService) *PaymentHandler {
	return &PaymentHandler{payments: payments, auth: auth}
}

func (h *PaymentHandler) RegisterRoutes(r gin.IRouter) {
	r.POST("/api/payments/create-session", RequireAuth(h.auth), h.createSession)
	// Webhook вызывается сервером ЮKassa — без пользовательской авторизации.
	r.POST("/api/payments/webhook", h.webhook)
}

func (h *PaymentHandler) createSession(c *gin.Context) {
	if !h.payments.Configured() {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "payments are not configured"})
		return
	}
	res, err := h.payments.CreateSession(c.Request.Context(), c.GetString("user_id"))
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to create payment session"})
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *PaymentHandler) webhook(c *gin.Context) {
	raw, err := io.ReadAll(io.LimitReader(c.Request.Body, 1<<20))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "cannot read body"})
		return
	}
	if _, err := h.payments.HandleWebhook(c.Request.Context(), raw); err != nil {
		// Логику не раскрываем; ЮKassa повторит при не-2xx.
		c.JSON(http.StatusBadRequest, gin.H{"error": "webhook processing failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
