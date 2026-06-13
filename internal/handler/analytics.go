package handler

import (
	"encoding/json"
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
}

func (h *AnalyticsHandler) salaries(c *gin.Context) {
	stack := c.Query("stack")
	market := c.DefaultQuery("market", "cis")
	cacheKey := "analytics:salaries:" + market + ":" + strings.ToLower(stack)

	if h.serveFromCache(c, cacheKey) {
		return
	}

	stats, err := h.repo.Salaries(c.Request.Context(), stack, market)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to aggregate salaries"})
		return
	}
	h.serveAndCache(c, cacheKey, stats)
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
