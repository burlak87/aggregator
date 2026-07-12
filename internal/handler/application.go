package handler

import (
	"context"
	"encoding/csv"
	"errors"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"aggregator/internal/models"
	"aggregator/internal/repository"
	"aggregator/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
)

// FreeActiveLimit — максимум активных откликов на Free-плане.
const FreeActiveLimit = 5

type ApplicationHandler struct {
	repo     *repository.ApplicationRepo
	users    *repository.UserRepo
	auth     *service.AuthService
	notifier *service.ApplicationNotifier // опционально: уведомления о смене статуса
	baseURL  string
}

func NewApplicationHandler(repo *repository.ApplicationRepo, users *repository.UserRepo, auth *service.AuthService, notifier *service.ApplicationNotifier, baseURL string) *ApplicationHandler {
	return &ApplicationHandler{repo: repo, users: users, auth: auth, notifier: notifier, baseURL: strings.TrimRight(baseURL, "/")}
}

func (h *ApplicationHandler) RegisterRoutes(r gin.IRouter) {
	g := r.Group("/api/applications", RequireAuth(h.auth))
	g.POST("", h.create)
	g.GET("", h.list)
	g.GET("/export", h.export)
	g.GET("/calendar.ics", h.calendar)
	g.GET("/calendar/feed", h.calendarFeed)
	g.POST("/calendar/feed/reset", h.resetCalendarFeed)
	g.PATCH("/:id", h.updateStatus)
	g.PATCH("/:id/interview", h.setInterview)
	g.DELETE("/:id", h.delete)

	r.GET("/api/calendar/:token/interviews.ics", h.calendarByToken)
}

type setInterviewRequest struct {
	InterviewAt string `json:"interview_at"` // RFC3339; пустая строка очищает дату
}

func (h *ApplicationHandler) setInterview(c *gin.Context) {
	if !uuidRe.MatchString(c.Param("id")) {
		c.JSON(http.StatusNotFound, gin.H{"error": "application not found"})
		return
	}
	var req setInterviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}

	var at *time.Time
	if s := strings.TrimSpace(req.InterviewAt); s != "" {
		t, err := time.Parse(time.RFC3339, s)
		if err != nil {
			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "interview_at must be RFC3339"})
			return
		}
		at = &t
	}

	found, err := h.repo.SetInterviewAt(c.Request.Context(), c.GetString("user_id"), c.Param("id"), at)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to set interview date"})
		return
	}
	if !found {
		c.JSON(http.StatusNotFound, gin.H{"error": "application not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"interview_at": req.InterviewAt})
}

// calendar отдаёт .ics с собеседованиями пользователя (отклики с interview_at).
func (h *ApplicationHandler) calendar(c *gin.Context) {
	body, err := h.calendarICS(c.Request.Context(), c.GetString("user_id"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list applications"})
		return
	}
	c.Header("Content-Disposition", `attachment; filename="interviews.ics"`)
	c.Data(http.StatusOK, "text/calendar; charset=utf-8", []byte(body))
}

func (h *ApplicationHandler) calendarICS(ctx context.Context, userID string) (string, error) {
	apps, err := h.repo.ListByUserWithVacancy(ctx, userID)
	if err != nil {
		return "", err
	}
	events := make([]service.CalendarEvent, 0)
	for _, a := range apps {
		if a.InterviewAt == nil {
			continue
		}
		summary := "Собеседование"
		if a.VacancyCompany != "" {
			summary += ": " + a.VacancyCompany
		}
		if a.VacancyTitle != "" {
			summary += " — " + a.VacancyTitle
		}
		events = append(events, service.CalendarEvent{
			UID:         a.ID + "@job-aggregator",
			Start:       *a.InterviewAt,
			DurationMin: 60,
			Summary:     summary,
			Description: "Отклик в трекере OfferPilot",
			URL:         a.VacancyURL,
		})
	}
	return service.BuildICS(events), nil
}

func (h *ApplicationHandler) calendarFeed(c *gin.Context) {
	token, err := h.users.EnsureCalendarFeedToken(c.Request.Context(), c.GetString("user_id"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create calendar feed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"url": h.calendarFeedURL(c.Request, token),
	})
}

func (h *ApplicationHandler) resetCalendarFeed(c *gin.Context) {
	token, err := h.users.ResetCalendarFeedToken(c.Request.Context(), c.GetString("user_id"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to reset calendar feed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"url": h.calendarFeedURL(c.Request, token),
	})
}

func (h *ApplicationHandler) calendarByToken(c *gin.Context) {
	token := strings.TrimSpace(c.Param("token"))
	if token == "" {
		c.JSON(http.StatusNotFound, gin.H{"error": "calendar not found"})
		return
	}

	userID, err := h.users.GetUserIDByCalendarFeedToken(c.Request.Context(), token)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load calendar"})
		return
	}
	if userID == "" {
		c.JSON(http.StatusNotFound, gin.H{"error": "calendar not found"})
		return
	}

	body, err := h.calendarICS(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to build calendar"})
		return
	}
	c.Header("Cache-Control", "no-store")
	c.Data(http.StatusOK, "text/calendar; charset=utf-8", []byte(body))
}

func (h *ApplicationHandler) calendarFeedURL(r *http.Request, token string) string {
	path := "/api/calendar/" + url.PathEscape(token) + "/interviews.ics"
	if h.baseURL != "" {
		return h.baseURL + path
	}
	scheme := "http"
	if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
		scheme = "https"
	}
	host := r.Host
	if forwardedHost := r.Header.Get("X-Forwarded-Host"); forwardedHost != "" {
		host = forwardedHost
	}
	return scheme + "://" + host + path
}

// export отдаёт трекер откликов пользователя в CSV.
func (h *ApplicationHandler) export(c *gin.Context) {
	apps, err := h.repo.ListByUserWithVacancy(c.Request.Context(), c.GetString("user_id"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list applications"})
		return
	}

	c.Header("Content-Disposition", `attachment; filename="applications.csv"`)
	c.Header("Content-Type", "text/csv; charset=utf-8")
	_, _ = c.Writer.Write([]byte{0xEF, 0xBB, 0xBF}) // BOM для Excel

	w := csv.NewWriter(c.Writer)
	_ = w.Write([]string{"Вакансия", "Компания", "Статус", "Отклик", "Обновлено", "Ссылка"})
	for _, a := range apps {
		_ = w.Write([]string{
			a.VacancyTitle,
			a.VacancyCompany,
			a.Status,
			a.AppliedAt.Format("2006-01-02"),
			a.UpdatedAt.Format("2006-01-02"),
			a.VacancyURL,
		})
	}
	w.Flush()
}

type createApplicationRequest struct {
	VacancyID string `json:"vacancy_id" binding:"required"`
	Notes     string `json:"notes"`
}

func (h *ApplicationHandler) create(c *gin.Context) {
	userID := c.GetString("user_id")

	var req createApplicationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}
	if !uuidRe.MatchString(req.VacancyID) {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "invalid vacancy_id"})
		return
	}

	// Лимит Free-плана: не более 5 активных откликов.
	active, err := h.repo.CountActiveByUser(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to check limit"})
		return
	}
	if active >= FreeActiveLimit {
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "limit reached"})
		return
	}

	app, err := h.repo.Create(c.Request.Context(), userID, req.VacancyID, req.Notes)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			c.JSON(http.StatusConflict, gin.H{"error": "vacancy already in tracker"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create application"})
		return
	}

	c.JSON(http.StatusCreated, app)
}

func (h *ApplicationHandler) list(c *gin.Context) {
	userID := c.GetString("user_id")

	apps, err := h.repo.ListByUserWithVacancy(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list applications"})
		return
	}
	if apps == nil {
		apps = []repository.ApplicationView{}
	}

	active, err := h.repo.CountActiveByUser(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to count applications"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":       apps,
		"active":     active,
		"free_limit": FreeActiveLimit,
		"slots_left": max(0, FreeActiveLimit-active),
	})
}

type updateStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

var validStatuses = map[string]bool{
	models.StatusSent: true, models.StatusViewed: true, models.StatusInterview: true,
	models.StatusOffer: true, models.StatusRejected: true,
}

func (h *ApplicationHandler) updateStatus(c *gin.Context) {
	var req updateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}
	if !validStatuses[req.Status] {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "invalid status"})
		return
	}
	if !uuidRe.MatchString(c.Param("id")) {
		c.JSON(http.StatusNotFound, gin.H{"error": "application not found"})
		return
	}

	found, err := h.repo.UpdateStatus(c.Request.Context(), c.GetString("user_id"), c.Param("id"), req.Status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update status"})
		return
	}
	if !found {
		c.JSON(http.StatusNotFound, gin.H{"error": "application not found"})
		return
	}

	// Best-effort уведомление о смене статуса — вне HTTP-пути, чтобы не задерживать ответ.
	if h.notifier != nil {
		userID, appID, status := c.GetString("user_id"), c.Param("id"), req.Status
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			if err := h.notifier.NotifyStatusChange(ctx, userID, appID, status); err != nil {
				log.Printf("status notify: user=%s app=%s err=%v", userID, appID, err)
			}
		}()
	}

	c.JSON(http.StatusOK, gin.H{"status": req.Status})
}

func (h *ApplicationHandler) delete(c *gin.Context) {
	if !uuidRe.MatchString(c.Param("id")) {
		c.JSON(http.StatusNotFound, gin.H{"error": "application not found"})
		return
	}

	found, err := h.repo.Delete(c.Request.Context(), c.GetString("user_id"), c.Param("id"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete application"})
		return
	}
	if !found {
		c.JSON(http.StatusNotFound, gin.H{"error": "application not found"})
		return
	}
	c.Status(http.StatusNoContent)
}
