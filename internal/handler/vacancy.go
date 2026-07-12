package handler

import (
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"aggregator/internal/repository"
	"aggregator/internal/service"

	"github.com/gin-gonic/gin"
)

type VacancyHandler struct {
	rest *service.RestService
}

func NewVacancyHandler(rest *service.RestService) *VacancyHandler {
	return &VacancyHandler{rest: rest}
}

// RegisterRoutes регистрирует маршруты вакансий. listMiddleware применяется к
// списочному эндпоинту (например, OptionalAuth + дневной лимит для Free).
func (h *VacancyHandler) RegisterRoutes(r gin.IRouter, listMiddleware ...gin.HandlerFunc) {
	g := r.Group("/api/vacancies")
	g.GET("", append(append([]gin.HandlerFunc{}, listMiddleware...), h.list)...)
	g.GET("/:id", h.getByID)
}

// допустимые значения сортировки
var allowedSort = map[string]bool{"published_at": true, "salary": true, "rank": true}

func (h *VacancyHandler) list(c *gin.Context) {
	page := atoiDefault(c.Query("page"), 1)
	perPage := atoiDefault(c.Query("per_page"), 20)
	if perPage > 100 {
		perPage = 100
	}

	sortBy := c.DefaultQuery("sort_by", "published_at")
	if !allowedSort[sortBy] {
		sortBy = "published_at"
	}

	params := repository.ListParams{
		Query:          strings.TrimSpace(c.Query("q")),
		Company:        strings.TrimSpace(c.Query("company")),
		Source:         strings.TrimSpace(c.Query("source")),
		Stacks:         c.QueryArray("stack[]"),
		Market:         c.DefaultQuery("market", "cis"),
		WorkFormat:     c.Query("work_format"),
		Level:          c.Query("level"),
		Specialization: c.Query("specialization"),
		Industry:       c.Query("industry"),
		RelocationOnly: c.Query("relocation") == "true" || c.Query("relocation") == "1",
		SalaryMin:      atoiDefault(c.Query("salary_min"), 0),
		SalaryMax:      atoiDefault(c.Query("salary_max"), 0),
		RankMin:        atoiDefault(c.Query("rank_min"), 0),
		SortBy:         sortBy,
		Page:           page,
		PerPage:        perPage,
	}
	// поддержка обоих вариантов имени параметра: stack[] и stack
	if len(params.Stacks) == 0 {
		params.Stacks = c.QueryArray("stack")
	}

	jobs, total, err := h.rest.ListVacancies(c.Request.Context(), params)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list vacancies"})
		return
	}
	if jobs == nil {
		jobs = []repository.Job{}
	}

	c.JSON(http.StatusOK, gin.H{
		"data":     jobs,
		"total":    total,
		"page":     page,
		"per_page": perPage,
	})
}

var uuidRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

func (h *VacancyHandler) getByID(c *gin.Context) {
	id := c.Param("id")
	if !uuidRe.MatchString(id) {
		c.JSON(http.StatusNotFound, gin.H{"error": "vacancy not found"})
		return
	}

	job, err := h.rest.GetVacancy(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get vacancy"})
		return
	}
	if job == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "vacancy not found"})
		return
	}
	c.JSON(http.StatusOK, job)
}

func atoiDefault(s string, def int) int {
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return n
}
