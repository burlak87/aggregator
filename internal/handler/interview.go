package handler

import (
	"net/http"
	"strconv"

	"aggregator/internal/repository"
	"aggregator/internal/service"

	"github.com/gin-gonic/gin"
)

// InterviewHandler — тренажёр собеседований (Premium): база вопросов и AI-фидбек.
type InterviewHandler struct {
	repo *repository.InterviewRepo
	ai   *service.AIFeatures
	auth *service.AuthService
	subs *repository.SubscriptionRepo
}

func NewInterviewHandler(repo *repository.InterviewRepo, ai *service.AIFeatures, auth *service.AuthService, subs *repository.SubscriptionRepo) *InterviewHandler {
	return &InterviewHandler{repo: repo, ai: ai, auth: auth, subs: subs}
}

func (h *InterviewHandler) RegisterRoutes(r gin.IRouter) {
	g := r.Group("/api/interview", RequireAuth(h.auth), CheckPremium(h.subs))
	g.GET("/questions", h.questions)
	g.GET("/top", h.top)
	g.POST("/answer", h.answer)
}

func (h *InterviewHandler) questions(c *gin.Context) {
	limit, _ := strconv.Atoi(c.Query("limit"))
	list, err := h.repo.List(c.Request.Context(), repository.QuestionFilter{
		Stack:      c.Query("stack"),
		Difficulty: c.Query("difficulty"),
		Limit:      limit,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load questions"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": list})
}

func (h *InterviewHandler) top(c *gin.Context) {
	limit, _ := strconv.Atoi(c.Query("limit"))
	list, err := h.repo.Top(c.Request.Context(), c.Query("stack"), limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load top questions"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": list})
}

type answerRequest struct {
	QuestionID string `json:"question_id" binding:"required"`
	AnswerText string `json:"answer_text" binding:"required"`
}

func (h *InterviewHandler) answer(c *gin.Context) {
	if !h.ai.Configured() {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "ai is not configured"})
		return
	}
	var req answerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}
	if !uuidRe.MatchString(req.QuestionID) {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "invalid question_id"})
		return
	}

	q, err := h.repo.GetByID(c.Request.Context(), req.QuestionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load question"})
		return
	}
	if q == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "question not found"})
		return
	}

	feedback, err := h.ai.InterviewFeedback(c.Request.Context(), q.QuestionText, req.AnswerText)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "ai generation failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"feedback": feedback})
}
