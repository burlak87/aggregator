package service

import (
	"context"
	"log"

	"aggregator/internal/models"
	"aggregator/internal/repository"
)

type VacancyCleaner struct {
	repo    *repository.JobRepo
	checker *ShadowChecker
}

func NewVacancyCleaner(repo *repository.JobRepo) *VacancyCleaner {
	return &VacancyCleaner{
		repo:    repo,
		checker: NewShadowChecker(),
	}
}

func (c *VacancyCleaner) Clean(ctx context.Context, vacancies []models.Vacancy) ([]models.Vacancy, error) {
	cleaned := make([]models.Vacancy, 0, len(vacancies))

	for _, v := range vacancies {
		check := c.checker.Check(v)
		if check.IsShadow {
			if err := c.repo.Delete(ctx, v.Source, v.ID); err != nil {
				log.Printf("delete shadow vacancy source=%s id=%s err=%v", v.Source, v.ID, err)
				continue
			}
			continue
		}

		if v.IsShadow {
			continue
		}

		cleaned = append(cleaned, v)
	}

	return cleaned, nil
}
