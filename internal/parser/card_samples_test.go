package parser

import (
	"os"
	"path/filepath"
	"testing"
)

// Тест прогоняет ParseCards на сохранённых образцах страниц поиска
// (docs/samples). Файлы большие и не коммитятся (.gitignore) — если образца
// нет, подтест пропускается. Цель: эмпирически валидировать CSS-селекторы
// конфигов CardSources (TASK-049/056).
func TestParseCardsOnSamples(t *testing.T) {
	cases := []struct {
		file   string // имя файла в docs/samples
		source string // ключ в CardSources
		minJob int    // минимум ожидаемых карточек
	}{
		{"superjob.html", "superjob", 5},
		{"rabota_ru.html", "rabota_ru", 1},
		{"zarplata_ru.html", "zarplata", 5},
		{"rabota_by.html", "rabota_by", 5},
		{"work_ua.html", "work_ua", 2},
		{"praca_by.html", "praca_by", 3},
		{"jobs_devby.html", "jobs_devby", 3},
		{"olx_ua.html", "olx_ua", 1},
	}

	for _, tc := range cases {
		t.Run(tc.source, func(t *testing.T) {
			path := filepath.Join("..", "..", "docs", "samples", tc.file)
			data, err := os.ReadFile(path)
			if err != nil {
				t.Skipf("образец %s отсутствует: %v", tc.file, err)
			}
			cfg := CardSources[tc.source]
			if cfg == nil {
				t.Fatalf("нет конфига %s", tc.source)
			}

			jobs, err := ParseCards(string(data), cfg)
			if err != nil {
				t.Fatalf("ParseCards: %v", err)
			}
			if len(jobs) < tc.minJob {
				t.Fatalf("%s: извлечено %d карточек, ожидалось >= %d", tc.source, len(jobs), tc.minJob)
			}

			// у каждой карточки должны быть непустые title и url
			for i, j := range jobs {
				if j.Title == "" || j.URL == "" {
					t.Errorf("%s[%d]: пустой title/url: %+v", tc.source, i, j)
				}
			}
			t.Logf("%s: %d карточек, пример: %q -> %s", tc.source, len(jobs), jobs[0].Title, jobs[0].URL)
		})
	}
}
