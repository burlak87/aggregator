package service

import (
	"context"
	"fmt"
	"strings"

	"aggregator/internal/models"
	"aggregator/internal/provider"
	"aggregator/internal/repository"
)

// AIFeatures — Premium AI-функции поверх единого AI-клиента.
type AIFeatures struct {
	ai *provider.AIClient
}

func NewAIFeatures(ai *provider.AIClient) *AIFeatures {
	return &AIFeatures{ai: ai}
}

func (f *AIFeatures) Configured() bool { return f.ai != nil && f.ai.Configured() }

// resumeSummary — краткое представление резюме для промпта.
func resumeSummary(r *models.ResumeRecord) string {
	if r == nil {
		return "Резюме не загружено."
	}
	skills := strings.Join(r.ParsedSkills, ", ")
	if skills == "" {
		skills = "не указаны"
	}
	return "Навыки кандидата: " + skills
}

func vacancySummary(j *repository.Job) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Вакансия: %s", j.Title)
	if j.Company != "" {
		fmt.Fprintf(&b, " в компании %s", j.Company)
	}
	b.WriteString(".\n")
	if len(j.Skills) > 0 {
		fmt.Fprintf(&b, "Требуемые навыки: %s.\n", strings.Join(j.Skills, ", "))
	}
	if j.Description != "" {
		desc := j.Description
		if len([]rune(desc)) > 1500 {
			desc = string([]rune(desc)[:1500])
		}
		fmt.Fprintf(&b, "Описание: %s\n", desc)
	}
	return b.String()
}

// CoverLetter генерирует сопроводительное письмо в заданном стиле.
func (f *AIFeatures) CoverLetter(ctx context.Context, resume *models.ResumeRecord, job *repository.Job, style string) (string, error) {
	styleHint := map[string]string{
		"formal":   "официальный, деловой тон",
		"friendly": "дружелюбный, тёплый тон",
		"brief":    "очень краткий тон, не более 4–5 предложений",
	}[style]
	if styleHint == "" {
		styleHint = "профессиональный тон"
	}

	system := "Ты — карьерный помощник. Пишешь сопроводительные письма на русском языке от первого лица. Возвращай только текст письма без пояснений."
	user := fmt.Sprintf(
		"Напиши сопроводительное письмо (%s) на эту вакансию от лица кандидата.\n\n%s\n%s",
		styleHint, vacancySummary(job), resumeSummary(resume))

	return f.ai.Generate(ctx, system, user)
}

// AdaptResume адаптирует резюме под вакансию (текст под ключевые слова).
func (f *AIFeatures) AdaptResume(ctx context.Context, resume *models.ResumeRecord, job *repository.Job) (string, error) {
	system := "Ты — карьерный помощник. Адаптируешь резюме под конкретную вакансию, подчёркивая релевантные навыки и ключевые слова из вакансии. Возвращай только адаптированный текст резюме на русском."
	user := fmt.Sprintf(
		"Адаптируй резюме кандидата под эту вакансию, выделив релевантный опыт и ключевые слова.\n\n%s\n%s",
		vacancySummary(job), resumeSummary(resume))

	return f.ai.Generate(ctx, system, user)
}

// FollowUp генерирует follow-up письмо работодателю по данным отклика.
func (f *AIFeatures) FollowUp(ctx context.Context, company, title string, daysAgo int) (string, error) {
	system := "Ты — карьерный помощник. Пишешь короткие вежливые follow-up письма работодателю на русском. Возвращай только текст письма."
	user := fmt.Sprintf("Напиши follow-up письмо: я откликнулся на вакансию «%s» в компании «%s» %d дней назад, ответа пока нет.",
		title, company, daysAgo)
	return f.ai.Generate(ctx, system, user)
}

// InterviewFeedback даёт фидбек на ответ кандидата на вопрос собеседования.
func (f *AIFeatures) InterviewFeedback(ctx context.Context, question, answer string) (string, error) {
	system := "Ты — опытный технический интервьюер. Оцениваешь ответ кандидата на вопрос собеседования: отмечаешь сильные стороны, пробелы и как улучшить ответ. Пиши на русском, конструктивно и по делу."
	user := fmt.Sprintf("Вопрос собеседования:\n%s\n\nОтвет кандидата:\n%s\n\nДай развёрнутый фидбек.", question, answer)
	return f.ai.Generate(ctx, system, user)
}

// AutoReply генерирует ответ на письмо работодателя.
func (f *AIFeatures) AutoReply(ctx context.Context, incoming string) (string, error) {
	system := "Ты — карьерный помощник. Пишешь вежливые профессиональные ответы на письма работодателей на русском. Возвращай только текст ответа."
	user := "Сформулируй ответ на это письмо работодателя:\n\n" + incoming
	return f.ai.Generate(ctx, system, user)
}
