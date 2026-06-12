package service

import (
	"context"
	"log"

	"aggregator/internal/models"
	"aggregator/internal/repository"

	"github.com/gocql/gocql"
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
			id, err := gocql.ParseUUID(v.ID)
			if err != nil {
				log.Printf("invalid shadow vacancy id source=%s id=%s err=%v", v.Source, v.ID, err)
				continue
			}
			if err := c.repo.Delete(ctx, v.Source, id); err != nil {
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
