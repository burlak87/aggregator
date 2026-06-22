package service

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGenerateTextPDF(t *testing.T) {
	if FindUnicodeFont() == "" {
		t.Skip("unicode font not found")
	}
	out := filepath.Join(t.TempDir(), "test.pdf")
	if err := GenerateTextPDF("Адаптированное резюме на русском.\nGolang, PostgreSQL, Docker.", "Резюме", out); err != nil {
		t.Fatalf("GenerateTextPDF: %v", err)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatalf("read pdf: %v", err)
	}
	if len(data) < 500 {
		t.Errorf("PDF слишком мал: %d байт", len(data))
	}
	if string(data[:5]) != "%PDF-" {
		t.Errorf("не похоже на PDF: %q", string(data[:8]))
	}
}
