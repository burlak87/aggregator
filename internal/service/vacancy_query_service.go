package service

import (
	"sort"
	"strings"
	"time"

	"aggregator/internal/models"
)

type VacancyQueryService struct{}

func NewVacancyQueryService() *VacancyQueryService {
	return &VacancyQueryService{}
}

func (s *VacancyQueryService) FilterSortPaginate(vacancies []models.Vacancy, filter models.VacancyFilter) []models.Vacancy {
	result := make([]models.Vacancy, 0, len(vacancies))

	for _, v := range vacancies {
		if filter.Source != "" && v.Source != filter.Source {
			continue
		}
		if filter.MinSalary > 0 && v.Salary < filter.MinSalary {
			continue
		}
		if filter.MaxSalary > 0 && v.Salary > filter.MaxSalary {
			continue
		}
		if filter.MinMatchScore > 0 && v.MatchScore < filter.MinMatchScore {
			continue
		}
		if filter.MinRank > 0 && v.Rank < filter.MinRank {
			continue
		}
		if filter.PublishedAfter != nil && v.Published.Before(*filter.PublishedAfter) {
			continue
		}
		if filter.PublishedBefore != nil && v.Published.After(*filter.PublishedBefore) {
			continue
		}
		result = append(result, v)
	}

	sort.SliceStable(result, func(i, j int) bool {
		a, b := result[i], result[j]

		switch filter.SortBy {
		case "salary":
			if filter.Order == "asc" {
				return a.Salary < b.Salary
			}
			return a.Salary > b.Salary
		case "rank":
			if filter.Order == "asc" {
				return a.Rank < b.Rank
			}
			return a.Rank > b.Rank
		case "published":
			if filter.Order == "asc" {
				return a.Published.Before(b.Published)
			}
			return a.Published.After(b.Published)
		case "match_score":
			if filter.Order == "asc" {
				return a.MatchScore < b.MatchScore
			}
			return a.MatchScore > b.MatchScore
		default:
			return false
		}
	})

	return paginate(result, filter.Page, filter.Limit)
}

func paginate(items []models.Vacancy, page, limit int) []models.Vacancy {
	if limit <= 0 {
		limit = 20
	}
	if page <= 0 {
		page = 1
	}

	start := (page - 1) * limit
	if start >= len(items) {
		return []models.Vacancy{}
	}

	end := start + limit
	if end > len(items) {
		end = len(items)
	}

	return items[start:end]
}

func NormalizeSortBy(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "salary", "rank", "published", "match_score":
		return strings.ToLower(strings.TrimSpace(value))
	default:
		return ""
	}
}

func NowPtr() *time.Time {
	t := time.Now()
	return &t
}
