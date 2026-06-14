package handler

import (
	"math"
	"net/http"
	"time"

	"aggregator/internal/repository"
	"aggregator/internal/service"

	"github.com/gin-gonic/gin"
)

type AIHandler struct {
	ai      *service.AIFeatures
	jobs    *repository.JobRepo
	resumes *repository.ResumeRepo
	apps    *repository.ApplicationRepo
	auth    *service.AuthService
	subs    *repository.SubscriptionRepo
}

func NewAIHandler(ai *service.AIFeatures, jobs *repository.JobRepo, resumes *repository.ResumeRepo, apps *repository.ApplicationRepo, auth *service.AuthService, subs *repository.SubscriptionRepo) *AIHandler {
	return &AIHandler{ai: ai, jobs: jobs, resumes: resumes, apps: apps, auth: auth, subs: subs}
}

func (h *AIHandler) RegisterRoutes(r gin.IRouter) {
	g := r.Group("/api/ai", RequireAuth(h.auth), CheckPremium(h.subs))
	g.POST("/cover-letter", h.coverLetter)
	g.POST("/follow-up", h.followUp)
	g.POST("/auto-reply", h.autoReply)
}

type followUpRequest struct {
	ApplicationID string `json:"application_id" binding:"required"`
}

func (h *AIHandler) followUp(c *gin.Context) {
	if !h.ai.Configured() {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "ai is not configured"})
		return
	}
	var req followUpRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}
	if !uuidRe.MatchString(req.ApplicationID) {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "invalid application_id"})
		return
	}

	app, err := h.apps.GetByIDWithVacancy(c.Request.Context(), c.GetString("user_id"), req.ApplicationID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load application"})
		return
	}
	if app == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "application not found"})
		return
	}

	daysAgo := int(math.Floor(time.Since(app.AppliedAt).Hours() / 24))
	text, err := h.ai.FollowUp(c.Request.Context(), app.VacancyCompany, app.VacancyTitle, daysAgo)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "ai generation failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"follow_up_text": text})
}

type autoReplyRequest struct {
	MessageText string `json:"message_text" binding:"required"`
}

func (h *AIHandler) autoReply(c *gin.Context) {
	if !h.ai.Configured() {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "ai is not configured"})
		return
	}
	var req autoReplyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}

	text, err := h.ai.AutoReply(c.Request.Context(), req.MessageText)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "ai generation failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"reply_text": text})
}

type coverLetterRequest struct {
	VacancyID string `json:"vacancy_id" binding:"required"`
	Style     string `json:"style"`
}

func (h *AIHandler) coverLetter(c *gin.Context) {
	if !h.ai.Configured() {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "ai is not configured"})
		return
	}

	var req coverLetterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}
	if !uuidRe.MatchString(req.VacancyID) {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "invalid vacancy_id"})
		return
	}

	userID := c.GetString("user_id")
	resume, _ := h.resumes.GetPrimaryByUser(c.Request.Context(), userID)

	job, err := h.jobs.GetByVacancyID(c.Request.Context(), req.VacancyID, false)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load vacancy"})
		return
	}
	if job == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "vacancy not found"})
		return
	}

	text, err := h.ai.CoverLetter(c.Request.Context(), resume, job, req.Style)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "ai generation failed"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"cover_letter_text": text})
}
