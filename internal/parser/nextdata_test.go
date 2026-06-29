package parser

import (
	"os"
	"path/filepath"
	"testing"
)

// Прогон парсеров __NEXT_DATA__ на сохранённых образцах SPA-сайтов (TASK-056).
// Файлы не коммитятся — без образца подтест пропускается.
func TestParseNextDataOnSamples(t *testing.T) {
	cases := []struct {
		file   string
		source string
		minJob int
	}{
		{"arc_dev.html", "arc_dev", 5},
		{"remote_co.html", "remote_co", 5},
	}

	for _, tc := range cases {
		t.Run(tc.source, func(t *testing.T) {
			path := filepath.Join("..", "..", "docs", "samples", tc.file)
			data, err := os.ReadFile(path)
			if err != nil {
				t.Skipf("образец %s отсутствует: %v", tc.file, err)
			}
			cfg := NextDataSources[tc.source]
			if cfg == nil {
				t.Fatalf("нет конфига %s", tc.source)
			}

			jobs, err := cfg.Parse(string(data), cfg.Name)
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}
			if len(jobs) < tc.minJob {
				t.Fatalf("%s: извлечено %d, ожидалось >= %d", tc.source, len(jobs), tc.minJob)
			}
			seen := map[string]bool{}
			for i, j := range jobs {
				if j.Title == "" || j.URL == "" {
					t.Errorf("%s[%d]: пустой title/url: %+v", tc.source, i, j)
				}
				if seen[j.URL] {
					t.Errorf("%s: дублирующийся url %s", tc.source, j.URL)
				}
				seen[j.URL] = true
			}
			t.Logf("%s: %d вакансий, пример: %q -> %s (%s)", tc.source, len(jobs), jobs[0].Title, jobs[0].URL, jobs[0].Company)
		})
	}
}
