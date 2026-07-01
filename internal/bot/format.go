package bot

import (
	"fmt"
	"strings"

	"aggregator/internal/repository"

	"github.com/go-telegram/bot/models"
)

// formatVacancyCard формирует текст карточки вакансии и inline-кнопку «Открыть».
func formatVacancyCard(j repository.Job) (string, *models.InlineKeyboardMarkup) {
	var b strings.Builder
	fmt.Fprintf(&b, "*%s*\n", escapeMD(j.Title))
	if j.Company != "" {
		fmt.Fprintf(&b, "%s", escapeMD(j.Company))
		if j.Location != "" {
			fmt.Fprintf(&b, " · %s", escapeMD(j.Location))
		}
		b.WriteString("\n")
	}
	if s := salaryLine(j); s != "" {
		fmt.Fprintf(&b, "%s\n", s)
	}
	if len(j.Skills) > 0 {
		limit := len(j.Skills)
		if limit > 5 {
			limit = 5
		}
		fmt.Fprintf(&b, "_%s_\n", escapeMD(strings.Join(j.Skills[:limit], ", ")))
	}

	var markup *models.InlineKeyboardMarkup
	if j.URL != "" {
		markup = &models.InlineKeyboardMarkup{
			InlineKeyboard: [][]models.InlineKeyboardButton{
				{{Text: "Открыть", URL: j.URL}},
			},
		}
	}
	return b.String(), markup
}

func salaryLine(j repository.Job) string {
	switch {
	case j.Salary > 0 && j.SalaryMax > 0:
		return fmt.Sprintf("💰 %d–%d %s", j.Salary, j.SalaryMax, j.Currency)
	case j.Salary > 0:
		return fmt.Sprintf("💰 от %d %s", j.Salary, j.Currency)
	case j.SalaryMax > 0:
		return fmt.Sprintf("💰 до %d %s", j.SalaryMax, j.Currency)
	default:
		return ""
	}
}

// escapeMD экранирует спецсимволы Markdown (legacy) в тексте.
func escapeMD(s string) string {
	return strings.NewReplacer("_", " ", "*", " ", "`", "'", "[", "(", "]", ")").Replace(s)
}
