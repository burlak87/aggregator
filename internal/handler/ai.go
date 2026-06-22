package handler

import (
	"crypto/sha256"
	"encoding/hex"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"time"

	"aggregator/internal/repository"
	"aggregator/internal/service"

	"github.com/gin-gonic/gin"
)

type AIHandler struct {
	ai          *service.AIFeatures
	jobs        *repository.JobRepo
	resumes     *repository.ResumeRepo
	apps        *repository.ApplicationRepo
	auth        *service.AuthService
	subs        *repository.SubscriptionRepo
	storagePath string
}

func NewAIHandler(ai *service.AIFeatures, jobs *repository.JobRepo, resumes *repository.ResumeRepo, apps *repository.ApplicationRepo, auth *service.AuthService, subs *repository.SubscriptionRepo, storagePath string) *AIHandler {
	if storagePath == "" {
		storagePath = "./storage/resumes"
	}
	adapted := filepath.Join(storagePath, "adapted")
	_ = os.MkdirAll(adapted, 0o755)
	return &AIHandler{ai: ai, jobs: jobs, resumes: resumes, apps: apps, auth: auth, subs: subs, storagePath: adapted}
}

func (h *AIHandler) RegisterRoutes(r gin.IRouter) {
	g := r.Group("/api/ai", RequireAuth(h.auth), CheckPremium(h.subs))
	g.POST("/cover-letter", h.coverLetter)
	g.POST("/follow-up", h.followUp)
	g.POST("/auto-reply", h.autoReply)
	g.POST("/resume/adapt", h.adaptResume)
	g.GET("/resume/adapted/:name", h.downloadAdapted)
}

type adaptResumeRequest struct {
	VacancyID string `json:"vacancy_id" binding:"required"`
}

func (h *AIHandler) adaptResume(c *gin.Context) {
	if !h.ai.Configured() {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "ai is not configured"})
		return
	}
	var req adaptResumeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}
	if !uuidRe.MatchString(req.VacancyID) {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "invalid vacancy_id"})
		return
	}

	userID := c.GetString("user_id")
	resume, err := h.resumes.GetPrimaryByUser(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load resume"})
		return
	}
	if resume == nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "no resume uploaded"})
		return
	}

	job, err := h.jobs.GetByVacancyID(c.Request.Context(), req.VacancyID, false)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load vacancy"})
		return
	}
	if job == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "vacancy not found"})
		return
	}

	adapted, err := h.ai.AdaptResume(c.Request.Context(), resume, job)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "ai generation failed"})
		return
	}

	// PDF-версия (имя — непредсказуемый хэш)
	sum := sha256.Sum256([]byte(userID + req.VacancyID + strconv.FormatInt(time.Now().UnixNano(), 10)))
	name := hex.EncodeToString(sum[:16]) + ".pdf"
	downloadURL := ""
	if err := service.GenerateTextPDF(adapted, "Адаптированное резюме", filepath.Join(h.storagePath, name)); err != nil {
		// PDF не критичен — возвращаем хотя бы текст
		c.JSON(http.StatusOK, gin.H{"adapted_text": adapted, "download_url": "", "pdf_error": err.Error()})
		return
	}
	downloadURL = "/api/ai/resume/adapted/" + name

	c.JSON(http.StatusOK, gin.H{"adapted_text": adapted, "download_url": downloadURL})
}

var pdfNameRe = regexp.MustCompile(`^[0-9a-f]{32}\.pdf$`)

func (h *AIHandler) downloadAdapted(c *gin.Context) {
	name := c.Param("name")
	if !pdfNameRe.MatchString(name) {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	path := filepath.Join(h.storagePath, name)
	if _, err := os.Stat(path); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.FileAttachment(path, "resume.pdf")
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
