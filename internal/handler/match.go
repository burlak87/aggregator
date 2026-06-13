package handler

import (
	"net/http"

	"aggregator/internal/repository"
	"aggregator/internal/service"

	"github.com/gin-gonic/gin"
)

type MatchHandler struct {
	jobs    *repository.JobRepo
	resumes *repository.ResumeRepo
	auth    *service.AuthService
}

func NewMatchHandler(jobs *repository.JobRepo, resumes *repository.ResumeRepo, auth *service.AuthService) *MatchHandler {
	return &MatchHandler{jobs: jobs, resumes: resumes, auth: auth}
}

func (h *MatchHandler) RegisterRoutes(r gin.IRouter) {
	r.GET("/api/vacancies/:id/match", RequireAuth(h.auth), h.match)
}

func (h *MatchHandler) match(c *gin.Context) {
	id := c.Param("id")
	if !uuidRe.MatchString(id) {
		c.JSON(http.StatusNotFound, gin.H{"error": "vacancy not found"})
		return
	}

	resume, err := h.resumes.GetPrimaryByUser(c.Request.Context(), c.GetString("user_id"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load resume"})
		return
	}
	if resume == nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "no resume uploaded"})
		return
	}

	vacancy, err := h.jobs.GetByVacancyID(c.Request.Context(), id, false)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load vacancy"})
		return
	}
	if vacancy == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "vacancy not found"})
		return
	}

	result := service.MatchSkills(resume.ParsedSkills, vacancy.Skills)
	c.JSON(http.StatusOK, result)
}
