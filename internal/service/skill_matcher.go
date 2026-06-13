package service

import (
	"math"
	"sort"
	"strings"
)

// SkillMatchResult — результат сопоставления навыков резюме и вакансии.
type SkillMatchResult struct {
	Score         float64  `json:"score"` // 0..100
	MatchedSkills []string `json:"matched_skills"`
	MissingSkills []string `json:"missing_skills"`
}

// MatchSkills сопоставляет навыки резюме с требуемыми навыками вакансии
// (пересечение множеств с нормализацией синонимов). Score = доля покрытых
// навыков вакансии, 0..100.
func MatchSkills(resumeSkills, vacancySkills []string) SkillMatchResult {
	resumeSet := make(map[string]bool, len(resumeSkills))
	for _, s := range resumeSkills {
		if k := normKey(s); k != "" {
			resumeSet[k] = true
		}
	}

	matched := make([]string, 0)
	missing := make([]string, 0)
	seen := make(map[string]bool)

	for _, raw := range vacancySkills {
		k := normKey(raw)
		if k == "" || seen[k] {
			continue
		}
		seen[k] = true
		if resumeSet[k] {
			matched = append(matched, k)
		} else {
			missing = append(missing, k)
		}
	}

	sort.Strings(matched)
	sort.Strings(missing)

	total := len(matched) + len(missing)
	score := 0.0
	if total > 0 {
		score = math.Round(float64(len(matched))/float64(total)*1000) / 10
	}

	return SkillMatchResult{Score: score, MatchedSkills: matched, MissingSkills: missing}
}

// normKey нормализует навык: нижний регистр + синонимы (go->golang и т.п.).
func normKey(s string) string {
	return normalizeSkill(strings.ToLower(strings.TrimSpace(s)))
}
