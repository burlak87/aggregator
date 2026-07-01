package models

import "time"

type VacancyMap struct {
	Values map[string]string
}

type Vacancy struct {
	Source       string            `json:"source"`
	ID           string            `json:"id"`
	Title        string            `json:"title"`
	Company      string            `json:"company"`
	Description  string            `json:"description"`
	Salary       int               `json:"salary"`
	Published    time.Time         `json:"published"`
	Metadata     map[string]string `json:"metadata"`
	MatchScore   int               `json:"match_score"`
	Rank         int               `json:"rank"`
	IsShadow     bool              `json:"is_shadow"`
	ShadowReason string            `json:"shadow_reason"`
}

type VacancyFilter struct {
	Source          string
	SortBy          string
	Order           string
	Page            int
	Limit           int
	MinSalary       int
	MaxSalary       int
	MinMatchScore   int
	MinRank         int
	PublishedAfter  *time.Time
	PublishedBefore *time.Time
}

type ShadowCheckResult struct {
	IsShadow bool
	Score    int
	Reason   string
}
