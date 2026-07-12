package handler

import (
	"net/http"

	"aggregator/internal/parser"
	"aggregator/internal/repository"

	"github.com/gin-gonic/gin"
)

type SourceHandler struct {
	sources *repository.SourceRepo
}

func NewSourceHandler(sources *repository.SourceRepo) *SourceHandler {
	return &SourceHandler{sources: sources}
}

func (h *SourceHandler) RegisterRoutes(r gin.IRouter) {
	g := r.Group("/api/sources")
	g.GET("/status", h.status)
}

func (h *SourceHandler) status(c *gin.Context) {
	items, err := h.sources.Status(c.Request.Context(), supportedSourceParsers())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load source status"})
		return
	}
	if items == nil {
		items = []repository.SourceStatus{}
	}
	c.JSON(http.StatusOK, items)
}

func supportedSourceParsers() map[string]bool {
	out := map[string]bool{
		"hh.ru":    true,
		"telegram": true,
		"rss":      true,
	}
	for _, cfg := range parser.CardSources {
		out[cfg.Name] = true
	}
	for _, cfg := range parser.NextDataSources {
		out[cfg.Name] = true
	}
	return out
}
