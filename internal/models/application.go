package models

import "time"

// Статусы отклика.
const (
	StatusSent      = "sent"
	StatusViewed    = "viewed"
	StatusInterview = "interview"
	StatusOffer     = "offer"
	StatusRejected  = "rejected"
)

type Application struct {
	ID          string     `json:"id"`
	UserID      string     `json:"user_id"`
	VacancyID   string     `json:"vacancy_id"`
	Status      string     `json:"status"`
	Rank        int        `json:"rank"`
	Notes       string     `json:"notes"`
	AppliedAt   time.Time  `json:"applied_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	InterviewAt *time.Time `json:"interview_at,omitempty"` // дата собеседования (для календаря)
}

// ResumeRecord — строка таблицы resumes (персистентное резюме пользователя).
// Отличается от models.Resume — доменной модели для матчинга навыков.
type ResumeRecord struct {
	ID               string    `json:"id"`
	UserID           string    `json:"user_id"`
	FileURL          string    `json:"file_url"`
	ResumeText       string    `json:"resume_text"`
	ParsedSkills     []string  `json:"parsed_skills"`
	ParsedExperience string    `json:"parsed_experience"` // JSON-строка
	ParsedEducation  string    `json:"parsed_education"`  // JSON-строка
	IsPrimary        bool      `json:"is_primary"`
	CreatedAt        time.Time `json:"created_at"`
}
