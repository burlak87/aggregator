package handler

import (
	"net/http"

	"aggregator/internal/repository"
	"aggregator/internal/service"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	users *repository.UserRepo
	subs  *repository.SubscriptionRepo
	auth  *service.AuthService
}

func NewUserHandler(users *repository.UserRepo, subs *repository.SubscriptionRepo, auth *service.AuthService) *UserHandler {
	return &UserHandler{users: users, subs: subs, auth: auth}
}

func (h *UserHandler) RegisterRoutes(r gin.IRouter) {
	g := r.Group("/api/users/me", RequireAuth(h.auth))
	g.GET("", h.profile)
	g.GET("/notifications", h.getNotifications)
	g.PATCH("/notifications", h.updateNotifications)
}

// profile возвращает данные текущего пользователя и его план подписки.
func (h *UserHandler) profile(c *gin.Context) {
	userID := c.GetString("user_id")
	user, err := h.users.GetByID(c.Request.Context(), userID)
	if err != nil || user == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load user"})
		return
	}
	plan := "free"
	if h.subs != nil {
		if p, err := h.subs.EffectivePlan(c.Request.Context(), userID); err == nil && p != "" {
			plan = p
		}
	}
	c.JSON(http.StatusOK, gin.H{
		"id":            user.ID,
		"email":         user.Email,
		"name":          user.Name,
		"avatar":        user.Avatar,
		"auth_provider": user.AuthProvider,
		"plan":          plan,
	})
}

func (h *UserHandler) getNotifications(c *gin.Context) {
	settings, err := h.users.GetNotificationSettings(c.Request.Context(), c.GetString("user_id"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load settings"})
		return
	}
	c.JSON(http.StatusOK, settings)
}

func (h *UserHandler) updateNotifications(c *gin.Context) {
	userID := c.GetString("user_id")

	// читаем текущие, затем мёржим присланные поля (частичное обновление)
	settings, err := h.users.GetNotificationSettings(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load settings"})
		return
	}

	var patch struct {
		WeeklyVacancies *bool `json:"weekly_vacancies"`
		StatusChange    *bool `json:"status_change"`
		FollowUp        *bool `json:"follow_up"`
	}
	if err := c.ShouldBindJSON(&patch); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}
	if patch.WeeklyVacancies != nil {
		settings.WeeklyVacancies = *patch.WeeklyVacancies
	}
	if patch.StatusChange != nil {
		settings.StatusChange = *patch.StatusChange
	}
	if patch.FollowUp != nil {
		settings.FollowUp = *patch.FollowUp
	}

	if err := h.users.UpdateNotificationSettings(c.Request.Context(), userID, settings); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save settings"})
		return
	}
	c.JSON(http.StatusOK, settings)
}
