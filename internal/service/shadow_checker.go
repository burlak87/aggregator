package service

import (
	"regexp"
	"strings"

	"aggregator/internal/models"
	"aggregator/internal/repository"
)

type ShadowChecker struct{}

func NewShadowChecker() *ShadowChecker {
	return &ShadowChecker{}
}

// порог суммы признаков, при котором вакансия считается теневой
const shadowThreshold = 50

// требование большого опыта при отсутствии зарплаты — частый признак фейка
var experienceRe = regexp.MustCompile(`(?i)(от\s*)?[5-9]\+?\s*(лет|года|years)`)

// русскоязычные маркеры теневых/скам-вакансий
var ruScamRe = regexp.MustCompile(`(?i)(лёгк\w*|легк\w*)\s+заработок|гарантированн\w*\s+доход|без\s+опыта\s+от\s+\d`)

const (
	SourceTypeWebsite  = "website"
	SourceTypeTelegram = "telegram"
)

// Check оценивает вакансию (модель в памяти). Тип источника считается website.
func (s *ShadowChecker) Check(v models.Vacancy) models.ShadowCheckResult {
	return evaluateShadow(v.Title, v.Company, v.Description, v.Salary, SourceTypeWebsite)
}

// CheckJob оценивает запись репозитория с учётом типа источника.
func (s *ShadowChecker) CheckJob(j repository.Job) models.ShadowCheckResult {
	return evaluateShadow(j.Title, j.Company, j.Description, j.Salary, j.SourceType)
}

func evaluateShadow(title, company, description string, salary int, sourceType string) models.ShadowCheckResult {
	score := 0
	reasons := make([]string, 0, 5)

	text := strings.ToLower(title + " " + description)
	noSalary := salary <= 0

	if len(strings.TrimSpace(title)) < 4 {
		score += 30
		reasons = append(reasons, "слишком короткий заголовок")
	}
	if len(strings.TrimSpace(description)) < 40 {
		score += 30
		reasons = append(reasons, "слишком короткое описание")
	}
	if strings.TrimSpace(company) == "" {
		score += 25
		reasons = append(reasons, "не указана компания")
	}
	if noSalary {
		score += 10
		reasons = append(reasons, "нет зарплаты")
	}
	if noSalary && experienceRe.MatchString(text) {
		score += 30
		reasons = append(reasons, "нет зарплаты при требовании большого опыта")
	}
	// Упоминание мессенджеров как канала связи подозрительно только для сайтов:
	// для telegram-источников это нормально (вакансии родом из TG-каналов).
	if sourceType != SourceTypeTelegram &&
		(strings.Contains(text, "telegram") || strings.Contains(text, "whatsapp") ||
			strings.Contains(text, "телеграм") || strings.Contains(text, "ватсап")) {
		score += 20
		reasons = append(reasons, "связь только через мессенджер")
	}
	if strings.Contains(text, "easy money") || strings.Contains(text, "100% guaranteed") || ruScamRe.MatchString(text) {
		score += 40
		reasons = append(reasons, "подозрительные формулировки")
	}

	return models.ShadowCheckResult{
		IsShadow: score >= shadowThreshold,
		Score:    score,
		Reason:   strings.Join(reasons, "; "),
	}
}
