package handler

import (
	"net/http"

	"aggregator/internal/repository"
	"aggregator/internal/service"

	"github.com/gin-gonic/gin"
)

type AIHandler struct {
	ai      *service.AIFeatures
	jobs    *repository.JobRepo
	resumes *repository.ResumeRepo
	auth    *service.AuthService
	subs    *repository.SubscriptionRepo
}

func NewAIHandler(ai *service.AIFeatures, jobs *repository.JobRepo, resumes *repository.ResumeRepo, auth *service.AuthService, subs *repository.SubscriptionRepo) *AIHandler {
	return &AIHandler{ai: ai, jobs: jobs, resumes: resumes, auth: auth, subs: subs}
}

func (h *AIHandler) RegisterRoutes(r gin.IRouter) {
	g := r.Group("/api/ai", RequireAuth(h.auth), CheckPremium(h.subs))
	g.POST("/cover-letter", h.coverLetter)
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
