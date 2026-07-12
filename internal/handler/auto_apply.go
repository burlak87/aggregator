package handler

import (
	"context"
	"net/http"
	"sync"
	"time"

	"aggregator/internal/repository"
	"aggregator/internal/service"

	"github.com/gin-gonic/gin"
)

// AutoApplyHandler — настройки и ручной запуск автооткликов (Premium),
// плюс автозаполнение анкеты под конкретную вакансию.
type AutoApplyHandler struct {
	svc   *service.AutoApplyService
	repo  *repository.AutoApplyRepo
	jobs  *repository.JobRepo
	users *repository.UserRepo
	auth  *service.AuthService
	subs  *repository.SubscriptionRepo

	mu      sync.Mutex
	running map[string]bool // userID -> ручной прогон уже идёт
}

func NewAutoApplyHandler(svc *service.AutoApplyService, repo *repository.AutoApplyRepo, jobs *repository.JobRepo, users *repository.UserRepo, auth *service.AuthService, subs *repository.SubscriptionRepo) *AutoApplyHandler {
	return &AutoApplyHandler{svc: svc, repo: repo, jobs: jobs, users: users, auth: auth, subs: subs, running: map[string]bool{}}
}

func (h *AutoApplyHandler) RegisterRoutes(r gin.IRouter) {
	g := r.Group("/api/auto-apply", RequireAuth(h.auth), CheckPremium(h.subs))
	g.GET("/settings", h.getSettings)
	g.PUT("/settings", h.putSettings)
	g.GET("/status", h.status)
	g.POST("/run", h.run)
	g.GET("/form/:vacancy_id", h.form)
}

func (h *AutoApplyHandler) getSettings(c *gin.Context) {
	userID := c.GetString("user_id")
	s, err := h.repo.Get(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load settings"})
		return
	}
	if s == nil {
		def := repository.DefaultAutoApplySettings(userID)
		s = &def
	}
	c.JSON(http.StatusOK, s)
}

type autoApplySettingsRequest struct {
	Enabled        bool              `json:"enabled"`
	DailyLimit     int               `json:"daily_limit"`
	Stacks         []string          `json:"stacks"`
	Market         string            `json:"market"`
	Specialization string            `json:"specialization"`
	SalaryMin      int               `json:"salary_min"`
	Questionnaire  map[string]string `json:"questionnaire"`
}

func (h *AutoApplyHandler) putSettings(c *gin.Context) {
	var req autoApplySettingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}
	if req.DailyLimit <= 0 || req.DailyLimit > repository.MaxAutoApplyPerDay {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "daily_limit must be 1..200"})
		return
	}

	s := repository.AutoApplySettings{
		UserID:         c.GetString("user_id"),
		Enabled:        req.Enabled,
		DailyLimit:     req.DailyLimit,
		Stacks:         req.Stacks,
		Market:         req.Market,
		Specialization: req.Specialization,
		SalaryMin:      req.SalaryMin,
		Questionnaire:  req.Questionnaire,
	}
	if err := h.repo.Upsert(c.Request.Context(), s); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save settings"})
		return
	}
	c.JSON(http.StatusOK, s)
}

func (h *AutoApplyHandler) status(c *gin.Context) {
	userID := c.GetString("user_id")
	s, err := h.repo.Get(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load settings"})
		return
	}
	if s == nil {
		def := repository.DefaultAutoApplySettings(userID)
		s = &def
	}

	used, err := h.repo.CountAutoToday(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to count applications"})
		return
	}

	h.mu.Lock()
	running := h.running[userID]
	h.mu.Unlock()

	c.JSON(http.StatusOK, gin.H{
		"enabled":     s.Enabled,
		"daily_limit": s.DailyLimit,
		"used_today":  used,
		"running":     running,
	})
}

// run запускает ручной прогон автооткликов в фоне (202 Accepted).
// Прогресс виден через GET /status (used_today растёт по мере создания).
func (h *AutoApplyHandler) run(c *gin.Context) {
	userID := c.GetString("user_id")

	s, err := h.repo.Get(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load settings"})
		return
	}
	if s == nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "configure auto-apply settings first"})
		return
	}

	h.mu.Lock()
	if h.running[userID] {
		h.mu.Unlock()
		c.JSON(http.StatusConflict, gin.H{"error": "auto-apply run already in progress"})
		return
	}
	h.running[userID] = true
	h.mu.Unlock()

	settings := *s
	settings.Enabled = true // ручной запуск работает даже при выключенном авторежиме
	go func() {
		defer func() {
			h.mu.Lock()
			delete(h.running, userID)
			h.mu.Unlock()
		}()
		// Отвязываемся от HTTP-запроса: полный прогон с паузами может идти долго.
		ctx, cancel := context.WithTimeout(context.Background(), time.Hour)
		defer cancel()
		if _, err := h.svc.RunUser(ctx, settings); err != nil {
			// журналирование внутри сервиса; здесь достаточно снять флаг
			return
		}
	}()

	c.JSON(http.StatusAccepted, gin.H{"started": true})
}

// form — автозаполнение анкеты отклика под вакансию: поля из настроек +
// сопроводительное письмо по шаблону.
func (h *AutoApplyHandler) form(c *gin.Context) {
	vacancyID := c.Param("vacancy_id")
	if !uuidRe.MatchString(vacancyID) {
		c.JSON(http.StatusNotFound, gin.H{"error": "vacancy not found"})
		return
	}

	userID := c.GetString("user_id")
	job, err := h.jobs.GetByVacancyID(c.Request.Context(), vacancyID, false)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load vacancy"})
		return
	}
	if job == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "vacancy not found"})
		return
	}

	s, err := h.repo.Get(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load settings"})
		return
	}
	q := map[string]string{}
	if s != nil {
		q = s.Questionnaire
	}

	email := ""
	if u, err := h.users.GetByID(c.Request.Context(), userID); err == nil && u != nil {
		email = u.Email
	}

	c.JSON(http.StatusOK, service.BuildAutofillForm(q, email, job.Title, job.Company))
}
