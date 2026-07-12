package handler

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"aggregator/internal/repository"
	"aggregator/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

const analyticsCacheTTL = 24 * time.Hour

type AnalyticsHandler struct {
	repo *repository.AnalyticsRepo
	rdb  *redis.Client
	auth *service.AuthService
	subs *repository.SubscriptionRepo
}

func NewAnalyticsHandler(repo *repository.AnalyticsRepo, rdb *redis.Client, auth *service.AuthService, subs *repository.SubscriptionRepo) *AnalyticsHandler {
	return &AnalyticsHandler{repo: repo, rdb: rdb, auth: auth, subs: subs}
}

func (h *AnalyticsHandler) RegisterRoutes(r gin.IRouter) {
	g := r.Group("/api/analytics", RequireAuth(h.auth), CheckPremium(h.subs))
	g.GET("/salaries", h.salaries)
	g.GET("/trends", h.trends)
	g.GET("/export", h.export)
}

// export отдаёт сводный отчёт (зарплаты + тренды) в CSV или PDF.
func (h *AnalyticsHandler) export(c *gin.Context) {
	format := strings.ToLower(c.DefaultQuery("format", "csv"))
	if format != "csv" && format != "pdf" {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "format must be csv or pdf"})
		return
	}

	stack := c.Query("stack")
	market := c.DefaultQuery("market", "cis")
	filter := repository.SalaryFilter{
		Stack:    stack,
		Market:   market,
		Country:  c.Query("country"),
		Level:    c.Query("level"),
		Position: c.Query("position"),
	}
	days := parsePeriodDays(c.DefaultQuery("period", "30d"))

	stats, err := h.repo.Salaries(c.Request.Context(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to aggregate salaries"})
		return
	}
	trends, err := h.repo.Trends(c.Request.Context(), days)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to aggregate trends"})
		return
	}

	stackLabel := stack
	if stackLabel == "" {
		stackLabel = "все"
	}

	if format == "pdf" {
		h.exportPDF(c, stackLabel, filter, days, stats, trends)
		return
	}
	h.exportCSV(c, stackLabel, filter, stats, trends)
}

func (h *AnalyticsHandler) exportCSV(c *gin.Context, stackLabel string, filter repository.SalaryFilter, stats repository.SalaryStats, trends []repository.SkillTrend) {
	c.Header("Content-Disposition", `attachment; filename="analytics.csv"`)
	c.Header("Content-Type", "text/csv; charset=utf-8")
	_, _ = c.Writer.Write([]byte{0xEF, 0xBB, 0xBF}) // BOM — чтобы Excel распознал UTF-8

	w := csv.NewWriter(c.Writer)
	_ = w.Write([]string{"Метрика", "Значение"})
	_ = w.Write([]string{"Стек", stackLabel})
	_ = w.Write([]string{"Рынок", filter.Market})
	_ = w.Write([]string{"Страна/локация", emptyLabel(filter.Country)})
	_ = w.Write([]string{"Уровень", emptyLabel(filter.Level)})
	_ = w.Write([]string{"Позиция", emptyLabel(filter.Position)})
	_ = w.Write([]string{"Средняя ЗП", strconv.Itoa(stats.AvgSalary)})
	_ = w.Write([]string{"Мин ЗП", strconv.Itoa(stats.MinSalary)})
	_ = w.Write([]string{"Макс ЗП", strconv.Itoa(stats.MaxSalary)})
	_ = w.Write([]string{"Размер выборки", strconv.Itoa(stats.SampleCount)})
	_ = w.Write([]string{})
	_ = w.Write([]string{"Навык", "Упоминаний", "Тренд"})
	for _, t := range trends {
		_ = w.Write([]string{t.Skill, strconv.Itoa(t.Count), t.Trend})
	}
	w.Flush()
}

func (h *AnalyticsHandler) exportPDF(c *gin.Context, stackLabel string, filter repository.SalaryFilter, days int, stats repository.SalaryStats, trends []repository.SkillTrend) {
	var b strings.Builder
	fmt.Fprintf(&b, "Стек: %s\nРынок: %s\nСтрана/локация: %s\nУровень: %s\nПозиция: %s\nПериод трендов: %d дней\n\n",
		stackLabel, filter.Market, emptyLabel(filter.Country), emptyLabel(filter.Level), emptyLabel(filter.Position), days)
	fmt.Fprintf(&b, "Зарплаты:\n  Средняя: %d\n  Минимум: %d\n  Максимум: %d\n  Выборка: %d\n\n",
		stats.AvgSalary, stats.MinSalary, stats.MaxSalary, stats.SampleCount)
	b.WriteString("Тренды навыков:\n")
	for _, t := range trends {
		fmt.Fprintf(&b, "  %s — %d (%s)\n", t.Skill, t.Count, t.Trend)
	}

	data, err := service.RenderTextPDF(b.String(), "Аналитика рынка труда")
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "pdf generation unavailable: " + err.Error()})
		return
	}
	c.Header("Content-Disposition", `attachment; filename="analytics.pdf"`)
	c.Data(http.StatusOK, "application/pdf", data)
}

func (h *AnalyticsHandler) salaries(c *gin.Context) {
	filter := repository.SalaryFilter{
		Stack:    c.Query("stack"),
		Market:   c.DefaultQuery("market", "cis"),
		Country:  c.Query("country"),
		Level:    c.Query("level"),
		Position: c.Query("position"),
	}
	cacheKey := "analytics:salaries:" + strings.Join([]string{
		filter.Market,
		strings.ToLower(filter.Stack),
		strings.ToLower(filter.Country),
		strings.ToLower(filter.Level),
		strings.ToLower(filter.Position),
	}, ":")

	if h.serveFromCache(c, cacheKey) {
		return
	}

	stats, err := h.repo.Salaries(c.Request.Context(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to aggregate salaries"})
		return
	}
	h.serveAndCache(c, cacheKey, stats)
}

func emptyLabel(s string) string {
	if strings.TrimSpace(s) == "" {
		return "все"
	}
	return s
}

func (h *AnalyticsHandler) trends(c *gin.Context) {
	days := parsePeriodDays(c.DefaultQuery("period", "30d"))
	cacheKey := "analytics:trends:" + strconv.Itoa(days)

	if h.serveFromCache(c, cacheKey) {
		return
	}

	trends, err := h.repo.Trends(c.Request.Context(), days)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to aggregate trends"})
		return
	}
	if trends == nil {
		trends = []repository.SkillTrend{}
	}
	h.serveAndCache(c, cacheKey, trends)
}

// serveFromCache отдаёт значение из Redis, если оно есть (X-Cache: HIT).
func (h *AnalyticsHandler) serveFromCache(c *gin.Context, key string) bool {
	if h.rdb == nil {
		return false
	}
	cached, err := h.rdb.Get(c.Request.Context(), key).Bytes()
	if err != nil || len(cached) == 0 {
		return false
	}
	c.Header("X-Cache", "HIT")
	c.Data(http.StatusOK, "application/json; charset=utf-8", cached)
	return true
}

// serveAndCache отдаёт значение и кладёт его в кэш (X-Cache: MISS).
func (h *AnalyticsHandler) serveAndCache(c *gin.Context, key string, value any) {
	payload, err := json.Marshal(value)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to encode result"})
		return
	}
	if h.rdb != nil {
		_ = h.rdb.Set(c.Request.Context(), key, payload, analyticsCacheTTL).Err()
	}
	c.Header("X-Cache", "MISS")
	c.Data(http.StatusOK, "application/json; charset=utf-8", payload)
}

// parsePeriodDays разбирает «7d», «30d», «90d» → число дней (default 30).
func parsePeriodDays(period string) int {
	period = strings.TrimSpace(strings.ToLower(period))
	period = strings.TrimSuffix(period, "d")
	n, err := strconv.Atoi(period)
	if err != nil || n <= 0 {
		return 30
	}
	return n
}
