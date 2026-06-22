package models

import "time"

// InterviewQuestion — вопрос из тренажёра собеседований (таблица interview_questions).
type InterviewQuestion struct {
	ID           string    `json:"id"`
	Company      string    `json:"company"`
	Stack        string    `json:"stack"`
	QuestionText string    `json:"question_text"`
	QuestionType string    `json:"question_type"` // coding | theory
	Difficulty   string    `json:"difficulty"`    // junior | middle | senior
	AskedCount   int       `json:"asked_count"`
	CreatedAt    time.Time `json:"created_at"`
}
