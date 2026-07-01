package service

import (
	"context"

	"aggregator/internal/repository"
)

// RestService — сервисный слой REST-доступа к вакансиям. Используется
// HTTP-хендлером (handler.VacancyHandler) для GET /api/vacancies и
// GET /api/vacancies/:id; делегирует выборку в VacancyAdminService.
type RestService struct {
	admin *VacancyAdminService
}

func NewRestService(repo *repository.JobRepo) *RestService {
	return &RestService{admin: NewVacancyAdminService(repo)}
}

// ListVacancies — данные для GET /api/vacancies (фильтры, сортировка, пагинация).
func (s *RestService) ListVacancies(ctx context.Context, params repository.ListParams) ([]repository.Job, int, error) {
	return s.admin.List(ctx, params)
}

// GetVacancy — данные для GET /api/vacancies/:id (nil, если не найдена/теневая).
func (s *RestService) GetVacancy(ctx context.Context, id string) (*repository.Job, error) {
	return s.admin.GetByID(ctx, id)
}
