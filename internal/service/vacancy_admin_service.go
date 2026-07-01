package service

import (
	"context"

	"aggregator/internal/models"
	"aggregator/internal/repository"
)

type VacancyAdminService struct {
	repo    *repository.JobRepo
	cleaner *VacancyCleaner
	query   *VacancyQueryService
}

func NewVacancyAdminService(repo *repository.JobRepo) *VacancyAdminService {
	return &VacancyAdminService{
		repo:    repo,
		cleaner: NewVacancyCleaner(repo),
		query:   NewVacancyQueryService(),
	}
}

func (s *VacancyAdminService) CleanupShadowVacancies(ctx context.Context, vacancies []models.Vacancy) ([]models.Vacancy, error) {
	return s.cleaner.Clean(ctx, vacancies)
}

func (s *VacancyAdminService) SearchVacancies(vacancies []models.Vacancy, filter models.VacancyFilter) []models.Vacancy {
	return s.query.FilterSortPaginate(vacancies, filter)
}

// List возвращает не-теневые вакансии из БД по фильтрам с пагинацией.
func (s *VacancyAdminService) List(ctx context.Context, params repository.ListParams) ([]repository.Job, int, error) {
	return s.repo.List(ctx, params)
}

// GetByID возвращает не-теневую вакансию по uuid (nil, если не найдена/теневая).
func (s *VacancyAdminService) GetByID(ctx context.Context, id string) (*repository.Job, error) {
	return s.repo.GetByVacancyID(ctx, id, false)
}
