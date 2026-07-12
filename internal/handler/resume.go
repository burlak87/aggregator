package handler

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"aggregator/internal/models"
	"aggregator/internal/repository"
	"aggregator/internal/service"

	"github.com/gin-gonic/gin"
)

const maxResumeSize = 10 << 20 // 10 MB

type ResumeHandler struct {
	repo        *repository.ResumeRepo
	auth        *service.AuthService
	storagePath string
}

func NewResumeHandler(repo *repository.ResumeRepo, auth *service.AuthService, storagePath string) *ResumeHandler {
	if storagePath == "" {
		storagePath = "./storage/resumes"
	}
	_ = os.MkdirAll(storagePath, 0o755)
	return &ResumeHandler{repo: repo, auth: auth, storagePath: storagePath}
}

func (h *ResumeHandler) RegisterRoutes(r gin.IRouter) {
	g := r.Group("/api/resume", RequireAuth(h.auth))
	g.GET("", h.current)
	g.POST("/upload", h.upload)
	g.PATCH("/skills", h.updateSkills)
}

// current возвращает первичное резюме пользователя (или 404, если не загружено).
func (h *ResumeHandler) current(c *gin.Context) {
	resume, err := h.repo.GetPrimaryByUser(c.Request.Context(), c.GetString("user_id"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load resume"})
		return
	}
	if resume == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "no resume uploaded"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"resume_id":     resume.ID,
		"parsed_skills": resume.ParsedSkills,
		"created_at":    resume.CreatedAt,
	})
}

// updateSkills заменяет список навыков первичного резюме (ручная правка пользователем).
func (h *ResumeHandler) updateSkills(c *gin.Context) {
	var req struct {
		Skills []string `json:"skills"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}

	resume, err := h.repo.GetPrimaryByUser(c.Request.Context(), c.GetString("user_id"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load resume"})
		return
	}
	if resume == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "no resume uploaded"})
		return
	}

	if err := h.repo.UpdateParsedData(c.Request.Context(), resume.ID, req.Skills, resume.ParsedExperience, resume.ParsedEducation); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update skills"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"parsed_skills": req.Skills})
}

func (h *ResumeHandler) upload(c *gin.Context) {
	userID := c.GetString("user_id")

	fileHeader, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "file is required"})
		return
	}
	if fileHeader.Size > maxResumeSize {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "file too large"})
		return
	}

	f, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "cannot read file"})
		return
	}
	defer f.Close()

	data, err := io.ReadAll(io.LimitReader(f, maxResumeSize))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "cannot read file"})
		return
	}

	text, err := service.ExtractResumeText(fileHeader.Filename, data)
	if err != nil {
		if errors.Is(err, service.ErrUnsupportedResume) {
			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "unsupported format: only PDF, DOCX, TXT"})
			return
		}
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "cannot parse resume"})
		return
	}

	skills := service.ExtractSkills(text)

	fileURL, err := h.saveFile(fileHeader.Filename, data)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "cannot store file"})
		return
	}

	id, err := h.repo.Create(c.Request.Context(), models.ResumeRecord{
		UserID:       userID,
		FileURL:      fileURL,
		ResumeText:   text,
		ParsedSkills: skills,
		IsPrimary:    true, // последнее загруженное резюме становится первичным
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "cannot save resume"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"resume_id":     id,
		"parsed_skills": skills,
	})
}

// saveFile сохраняет файл под именем sha256(содержимое)+расширение.
func (h *ResumeHandler) saveFile(filename string, data []byte) (string, error) {
	sum := sha256.Sum256(data)
	ext := strings.ToLower(filepath.Ext(filename))
	name := hex.EncodeToString(sum[:16]) + ext
	path := filepath.Join(h.storagePath, name)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return "", err
	}
	return path, nil
}
