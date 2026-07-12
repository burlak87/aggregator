package service

import (
	"context"
	"encoding/json"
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
	var b strings.Builder
	b.WriteString("Навыки кандидата: " + skills)
	if text := strings.TrimSpace(r.ResumeText); text != "" {
		if len([]rune(text)) > 5000 {
			text = string([]rune(text)[:5000])
		}
		b.WriteString("\n\nТекст резюме:\n" + text)
	}
	return b.String()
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

// AdaptResume адаптирует резюме под ATS/HH/конкретную вакансию.
func (f *AIFeatures) AdaptResume(ctx context.Context, resume *models.ResumeRecord, job *repository.Job, target string) (string, error) {
	targetHint := map[string]string{
		"hh":      "оптимизируй под HH: понятные заголовки, ключевые навыки, стек в первых блоках, без таблиц и декоративной верстки",
		"vacancy": "оптимизируй под конкретную вакансию: подними релевантный опыт, повтори важные ключевые слова естественно, убери нерелевантный шум",
		"ats":     "оптимизируй под ATS: простая структура, стандартные секции, ключевые слова, измеримые достижения, без таблиц и картинок",
	}[target]
	if targetHint == "" {
		targetHint = "оптимизируй под ATS: простая структура, стандартные секции, ключевые слова, измеримые достижения, без таблиц и картинок"
	}

	system := "Ты — карьерный редактор. Переписываешь резюме под вакансию и ATS/HH. Не выдумывай опыт, компании, даты, образование и цифры; если факта нет, формулируй нейтрально. Возвращай только готовый текст резюме на русском, со стандартными секциями."
	user := fmt.Sprintf(
		"Перепиши резюме кандидата. Режим: %s.\n\nВакансия:\n%s\n\nИсходные данные кандидата:\n%s\n\nСекции результата: Заголовок, Профиль, Ключевые навыки, Опыт, Проекты/достижения, Образование, ATS-примечания.",
		targetHint, vacancySummary(job), resumeSummary(resume))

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

// VacancyAnalysis — структурированный AI-разбор вакансии.
type VacancyAnalysis struct {
	Summary        string   `json:"summary"`         // 1–2 предложения о сути вакансии
	Pros           []string `json:"pros"`            // плюсы для соискателя
	RedFlags       []string `json:"red_flags"`       // подозрительное/настораживающее
	RequiredLevel  string   `json:"required_level"`  // junior | middle | senior | lead
	FitScore       int      `json:"fit_score"`       // 0..100 — насколько подходит кандидат
	FitExplanation string   `json:"fit_explanation"` // объяснение оценки совпадения
	MissingSkills  []string `json:"missing_skills"`  // чего не хватает кандидату
	Raw            string   `json:"raw,omitempty"`   // сырой ответ, если JSON не распарсился
}

const analyzeVacancySystem = `Ты — карьерный аналитик. Анализируешь вакансию для соискателя и возвращаешь СТРОГО JSON-объект (без markdown, без пояснений) со схемой:
{"summary": string, "pros": [string], "red_flags": [string], "required_level": "junior|middle|senior|lead", "fit_score": число 0-100, "fit_explanation": string, "missing_skills": [string]}
Пиши значения на русском. fit_score и missing_skills оценивай по навыкам кандидата; если резюме нет — fit_score=0, fit_explanation поясняет, что резюме не загружено.`

// AnalyzeVacancy выполняет AI-разбор вакансии относительно резюме кандидата.
func (f *AIFeatures) AnalyzeVacancy(ctx context.Context, resume *models.ResumeRecord, job *repository.Job) (VacancyAnalysis, error) {
	user := fmt.Sprintf("Проанализируй вакансию для кандидата.\n\n%s\n%s", vacancySummary(job), resumeSummary(resume))
	out, err := f.ai.Generate(ctx, analyzeVacancySystem, user)
	if err != nil {
		return VacancyAnalysis{}, err
	}
	return parseVacancyAnalysis(out), nil
}

// parseVacancyAnalysis извлекает JSON-объект из ответа LLM (best-effort).
// При неудаче возвращает Raw с исходным текстом — чистая функция, тестируется без сети.
func parseVacancyAnalysis(out string) VacancyAnalysis {
	jsonStr := extractJSONObject(out)

	var a VacancyAnalysis
	if jsonStr == "" || json.Unmarshal([]byte(jsonStr), &a) != nil {
		return VacancyAnalysis{Raw: strings.TrimSpace(out)}
	}

	if a.FitScore < 0 {
		a.FitScore = 0
	}
	if a.FitScore > 100 {
		a.FitScore = 100
	}
	return a
}

// ResumeRoast — структурированная AI-«прожарка» резюме.
type ResumeRoast struct {
	Score           int      `json:"score"`           // 0..100 — общая оценка резюме
	Verdict         string   `json:"verdict"`         // хлёсткий вердикт в 1–2 предложения
	Strengths       []string `json:"strengths"`       // что уже хорошо
	Problems        []string `json:"problems"`        // главные проблемы, по убыванию важности
	ATSIssues       []string `json:"ats_issues"`      // что помешает ATS-парсерам
	Recommendations []string `json:"recommendations"` // конкретные шаги исправления
	Raw             string   `json:"raw,omitempty"`   // сырой ответ, если JSON не распарсился
}

const roastResumeSystem = `Ты — жёсткий, но справедливый карьерный ревьюер резюме («прожарка»). Говоришь прямо, с лёгкой иронией, но всегда конструктивно и по делу — без оскорблений. Возвращаешь СТРОГО JSON-объект (без markdown, без пояснений) со схемой:
{"score": число 0-100, "verdict": string, "strengths": [string], "problems": [string], "ats_issues": [string], "recommendations": [string]}
Пиши на русском. score — честная оценка резюме целиком; problems сортируй по убыванию вреда; ats_issues — что сломает автоматические парсеры (таблицы, картинки, нестандартные заголовки); recommendations — конкретные действия, а не общие слова.`

// RoastResume выполняет AI-«прожарку» текста резюме.
func (f *AIFeatures) RoastResume(ctx context.Context, resumeText string, skills []string) (ResumeRoast, error) {
	text := resumeText
	if len([]rune(text)) > 6000 {
		text = string([]rune(text)[:6000])
	}
	var b strings.Builder
	b.WriteString("Разбери это резюме кандидата.\n\n")
	if strings.TrimSpace(text) != "" {
		b.WriteString("Текст резюме:\n" + text + "\n")
	}
	if len(skills) > 0 {
		b.WriteString("\nНавыки, которые распознал наш парсер: " + strings.Join(skills, ", ") + "\n")
	}

	out, err := f.ai.Generate(ctx, roastResumeSystem, b.String())
	if err != nil {
		return ResumeRoast{}, err
	}
	return parseResumeRoast(out), nil
}

// parseResumeRoast извлекает JSON-объект из ответа LLM (best-effort);
// при неудаче возвращает Raw — чистая функция, тестируется без сети.
func parseResumeRoast(out string) ResumeRoast {
	jsonStr := extractJSONObject(out)

	var r ResumeRoast
	if jsonStr == "" || json.Unmarshal([]byte(jsonStr), &r) != nil {
		return ResumeRoast{Raw: strings.TrimSpace(out)}
	}
	if r.Score < 0 {
		r.Score = 0
	}
	if r.Score > 100 {
		r.Score = 100
	}
	return r
}

const extractSkillsSystem = `Ты извлекаешь технические навыки из текста вакансии. Верни СТРОГО JSON-массив строк с названиями навыков/технологий (например: ["Go","PostgreSQL","Docker"]). Без пояснений, без markdown. Максимум 15 навыков, без дубликатов.`

// ExtractSkills извлекает список навыков из описания вакансии через LLM.
// Используется как fallback, когда HTML-парсер не дал навыков.
func (f *AIFeatures) ExtractSkills(ctx context.Context, title, description string) ([]string, error) {
	desc := description
	if len([]rune(desc)) > 3000 {
		desc = string([]rune(desc)[:3000])
	}
	user := fmt.Sprintf("Вакансия: %s\n\nОписание:\n%s", title, desc)
	out, err := f.ai.Generate(ctx, extractSkillsSystem, user)
	if err != nil {
		return nil, err
	}
	return parseSkillList(out), nil
}

// parseSkillList разбирает JSON-массив строк из ответа LLM (best-effort).
func parseSkillList(out string) []string {
	start := strings.IndexByte(out, '[')
	end := strings.LastIndexByte(out, ']')
	if start == -1 || end == -1 || end < start {
		return nil
	}

	var raw []string
	if json.Unmarshal([]byte(out[start:end+1]), &raw) != nil {
		return nil
	}

	seen := make(map[string]bool, len(raw))
	skills := make([]string, 0, len(raw))
	for _, s := range raw {
		s = strings.TrimSpace(s)
		key := strings.ToLower(s)
		if s == "" || seen[key] {
			continue
		}
		seen[key] = true
		skills = append(skills, s)
	}
	return skills
}

// extractJSONObject вырезает подстроку от первой '{' до последней '}'
// (LLM нередко оборачивает JSON в ```json ... ``` или добавляет текст вокруг).
func extractJSONObject(s string) string {
	start := strings.IndexByte(s, '{')
	end := strings.LastIndexByte(s, '}')
	if start == -1 || end == -1 || end < start {
		return ""
	}
	return s[start : end+1]
}
