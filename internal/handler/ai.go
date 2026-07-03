package handler

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"aggregator/internal/models"
	"aggregator/internal/repository"
	"aggregator/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

type AIHandler struct {
	ai          *service.AIFeatures
	jobs        *repository.JobRepo
	resumes     *repository.ResumeRepo
	apps        *repository.ApplicationRepo
	auth        *service.AuthService
	subs        *repository.SubscriptionRepo
	rdb         *redis.Client // опционально: кэш AI-анализа вакансий
	storagePath string
}

func NewAIHandler(ai *service.AIFeatures, jobs *repository.JobRepo, resumes *repository.ResumeRepo, apps *repository.ApplicationRepo, auth *service.AuthService, subs *repository.SubscriptionRepo, rdb *redis.Client, storagePath string) *AIHandler {
	if storagePath == "" {
		storagePath = "./storage/resumes"
	}
	adapted := filepath.Join(storagePath, "adapted")
	_ = os.MkdirAll(adapted, 0o755)
	return &AIHandler{ai: ai, jobs: jobs, resumes: resumes, apps: apps, auth: auth, subs: subs, rdb: rdb, storagePath: adapted}
}

func (h *AIHandler) RegisterRoutes(r gin.IRouter) {
	g := r.Group("/api/ai", RequireAuth(h.auth), CheckPremium(h.subs))
	g.POST("/cover-letter", h.coverLetter)
	g.POST("/follow-up", h.followUp)
	g.POST("/auto-reply", h.autoReply)
	g.POST("/resume/adapt", h.adaptResume)
	g.GET("/resume/adapted/:name", h.downloadAdapted)
	g.POST("/resume/roast", h.roastResume)
	g.POST("/vacancy/:id/analyze", h.analyzeVacancy)
}

// roastCacheTTL — как долго держим «прожарку» резюме в Redis (инвалидация — по
// смене файла резюме, ключ содержит хэш содержимого).
const roastCacheTTL = 24 * time.Hour

// roastResume — AI-«прожарка» резюме: честный разбор сильных/слабых мест и
// ATS-проблем. Отдельная страница фронтенда /cv-roast.
func (h *AIHandler) roastResume(c *gin.Context) {
	if !h.ai.Configured() {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "ai is not configured"})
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

	// Текст резюме извлекаем из сохранённого файла; если файла нет —
	// прожариваем хотя бы по распознанным навыкам.
	resumeText := ""
	cacheSuffix := resumeFingerprint(resume)
	if data, err := os.ReadFile(resume.FileURL); err == nil {
		if text, err := service.ExtractResumeText(resume.FileURL, data); err == nil {
			resumeText = text
			sum := sha256.Sum256(data)
			cacheSuffix = hex.EncodeToString(sum[:8])
		}
	}
	if resumeText == "" && len(resume.ParsedSkills) == 0 {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "resume file is not readable"})
		return
	}

	cacheKey := "ai:roast:" + userID + ":" + cacheSuffix
	if h.rdb != nil {
		if raw, err := h.rdb.Get(c.Request.Context(), cacheKey).Bytes(); err == nil {
			var cached service.ResumeRoast
			if json.Unmarshal(raw, &cached) == nil {
				c.JSON(http.StatusOK, cached)
				return
			}
		}
	}

	roast, err := h.ai.RoastResume(c.Request.Context(), resumeText, resume.ParsedSkills)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "ai generation failed"})
		return
	}

	if h.rdb != nil {
		if raw, err := json.Marshal(roast); err == nil {
			_ = h.rdb.Set(c.Request.Context(), cacheKey, raw, roastCacheTTL).Err()
		}
	}
	c.JSON(http.StatusOK, roast)
}

// analyzeCacheTTL — как долго держим AI-разбор вакансии в Redis.
const analyzeCacheTTL = 24 * time.Hour

func (h *AIHandler) analyzeVacancy(c *gin.Context) {
	if !h.ai.Configured() {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "ai is not configured"})
		return
	}
	id := c.Param("id")
	if !uuidRe.MatchString(id) {
		c.JSON(http.StatusNotFound, gin.H{"error": "vacancy not found"})
		return
	}

	userID := c.GetString("user_id")
	resume, _ := h.resumes.GetPrimaryByUser(c.Request.Context(), userID)

	// Ключ кэша зависит от вакансии и от навыков резюме (смена резюме инвалидирует).
	cacheKey := "ai:analysis:" + id + ":" + resumeFingerprint(resume)
	if cached, ok := h.getCachedAnalysis(c.Request.Context(), cacheKey); ok {
		c.JSON(http.StatusOK, cached)
		return
	}

	job, err := h.jobs.GetByVacancyID(c.Request.Context(), id, false)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load vacancy"})
		return
	}
	if job == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "vacancy not found"})
		return
	}

	analysis, err := h.ai.AnalyzeVacancy(c.Request.Context(), resume, job)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "ai generation failed"})
		return
	}

	h.cacheAnalysis(c.Request.Context(), cacheKey, analysis)
	c.JSON(http.StatusOK, analysis)
}

// resumeFingerprint — стабильный отпечаток навыков резюме для ключа кэша.
func resumeFingerprint(resume *models.ResumeRecord) string {
	if resume == nil || len(resume.ParsedSkills) == 0 {
		return "noresume"
	}
	sum := sha256.Sum256([]byte(strings.ToLower(strings.Join(resume.ParsedSkills, ","))))
	return hex.EncodeToString(sum[:8])
}

func (h *AIHandler) getCachedAnalysis(ctx context.Context, key string) (service.VacancyAnalysis, bool) {
	if h.rdb == nil {
		return service.VacancyAnalysis{}, false
	}
	raw, err := h.rdb.Get(ctx, key).Bytes()
	if err != nil {
		return service.VacancyAnalysis{}, false
	}
	var a service.VacancyAnalysis
	if json.Unmarshal(raw, &a) != nil {
		return service.VacancyAnalysis{}, false
	}
	return a, true
}

func (h *AIHandler) cacheAnalysis(ctx context.Context, key string, a service.VacancyAnalysis) {
	if h.rdb == nil {
		return
	}
	if raw, err := json.Marshal(a); err == nil {
		_ = h.rdb.Set(ctx, key, raw, analyzeCacheTTL).Err()
	}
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
