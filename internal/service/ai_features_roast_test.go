package service

import "testing"

func TestParseResumeRoast(t *testing.T) {
	t.Run("валидный JSON с обёрткой", func(t *testing.T) {
		out := "```json\n{\"score\": 62, \"verdict\": \"Неплохо, но скучно\", \"strengths\": [\"опыт\"], \"problems\": [\"нет цифр\"], \"ats_issues\": [\"таблицы\"], \"recommendations\": [\"добавить метрики\"]}\n```"
		r := parseResumeRoast(out)
		if r.Score != 62 || r.Verdict != "Неплохо, но скучно" {
			t.Errorf("unexpected roast: %+v", r)
		}
		if len(r.Problems) != 1 || r.Problems[0] != "нет цифр" {
			t.Errorf("problems: %v", r.Problems)
		}
		if r.Raw != "" {
			t.Errorf("raw должен быть пуст: %q", r.Raw)
		}
	})

	t.Run("score зажимается в 0..100", func(t *testing.T) {
		if r := parseResumeRoast(`{"score": 250}`); r.Score != 100 {
			t.Errorf("score=%d, want 100", r.Score)
		}
		if r := parseResumeRoast(`{"score": -5}`); r.Score != 0 {
			t.Errorf("score=%d, want 0", r.Score)
		}
	})

	t.Run("не-JSON уходит в Raw", func(t *testing.T) {
		r := parseResumeRoast("резюме так себе, вот мои мысли без структуры")
		if r.Raw == "" {
			t.Error("ожидали Raw при непарсибельном ответе")
		}
	})
}
