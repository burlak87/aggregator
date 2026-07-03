package handler

import (
	"errors"
	"io"
	"net/http"

	"aggregator/internal/service"

	"github.com/gin-gonic/gin"
)

// YooMoneyHandler — приём HTTP-уведомлений ЮMoney и ручная привязка платежей.
type YooMoneyHandler struct {
	payments   *service.PaymentService
	adminToken string
}

func NewYooMoneyHandler(payments *service.PaymentService, adminToken string) *YooMoneyHandler {
	return &YooMoneyHandler{payments: payments, adminToken: adminToken}
}

func (h *YooMoneyHandler) RegisterRoutes(r gin.IRouter) {
	r.POST("/api/payments/yoomoney/notification", h.notification)
	// Ручная привязка unmatched-платежа к пользователю (защищено X-Admin-Token).
	r.POST("/api/payments/yoomoney/assign", h.assign)
}

func (h *YooMoneyHandler) notification(c *gin.Context) {
	raw, err := io.ReadAll(io.LimitReader(c.Request.Body, 1<<20))
	if err != nil {
		c.String(http.StatusBadRequest, "cannot read body")
		return
	}
	if err := h.payments.HandleNotification(c.Request.Context(), raw); err != nil {
		if errors.Is(err, service.ErrBadSign) {
			// Подпись не сошлась — не подтверждаем (подделка/не ЮMoney).
			c.String(http.StatusForbidden, "bad signature")
			return
		}
		// Внутренняя ошибка — 500, ЮMoney повторит уведомление (сразу/+10м/+1ч).
		c.String(http.StatusInternalServerError, "processing error")
		return
	}
	// ЮMoney считает доставку успешной только при 200 OK.
	c.String(http.StatusOK, "ok")
}

type assignRequest struct {
	OperationID string `json:"operation_id" binding:"required"`
	UserID      string `json:"user_id" binding:"required"`
}

func (h *YooMoneyHandler) assign(c *gin.Context) {
	if h.adminToken == "" || c.GetHeader("X-Admin-Token") != h.adminToken {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	var req assignRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	if err := h.payments.AssignPayment(c.Request.Context(), req.OperationID, req.UserID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
