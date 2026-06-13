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

// Check оценивает вакансию (модель в памяти).
func (s *ShadowChecker) Check(v models.Vacancy) models.ShadowCheckResult {
	return evaluateShadow(v.Title, v.Company, v.Description, v.Salary)
}

// CheckJob оценивает запись репозитория (используется фоновым воркером).
func (s *ShadowChecker) CheckJob(j repository.Job) models.ShadowCheckResult {
	return evaluateShadow(j.Title, j.Company, j.Description, j.Salary)
}

func evaluateShadow(title, company, description string, salary int) models.ShadowCheckResult {
	score := 0
	reasons := make([]string, 0, 4)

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
	if strings.Contains(text, "easy money") || strings.Contains(text, "100% guaranteed") {
		score += 40
		reasons = append(reasons, "подозрительные формулировки")
	}

	return models.ShadowCheckResult{
		IsShadow: score >= shadowThreshold,
		Score:    score,
		Reason:   strings.Join(reasons, "; "),
	}
}
