package service

import (
	"bytes"
	"fmt"
	"os"

	"github.com/go-pdf/fpdf"
)

// типичные расположения Unicode-шрифта (кириллица).
var fontCandidates = []string{
	"/usr/share/fonts/dejavu/DejaVuSans.ttf",          // alpine font-dejavu
	"/usr/share/fonts/TTF/DejaVuSans.ttf",             // arch/cachyos
	"/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf", // debian/ubuntu
}

// FindUnicodeFont возвращает путь к Unicode-шрифту (FONT_PATH или из кандидатов).
func FindUnicodeFont() string {
	if p := os.Getenv("FONT_PATH"); p != "" {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	for _, p := range fontCandidates {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

// RenderTextPDF рендерит PDF из текста (с кириллицей) в память — для стриминга
// в HTTP-ответ без временных файлов.
func RenderTextPDF(text, title string) ([]byte, error) {
	fontPath := FindUnicodeFont()
	if fontPath == "" {
		return nil, fmt.Errorf("unicode font not found (set FONT_PATH or install font-dejavu)")
	}

	fontBytes, err := os.ReadFile(fontPath)
	if err != nil {
		return nil, fmt.Errorf("read font: %w", err)
	}

	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.AddUTF8FontFromBytes("dejavu", "", fontBytes)
	pdf.SetMargins(20, 20, 20)
	pdf.AddPage()

	if title != "" {
		pdf.SetFont("dejavu", "", 16)
		pdf.MultiCell(0, 8, title, "", "L", false)
		pdf.Ln(4)
	}
	pdf.SetFont("dejavu", "", 11)
	pdf.MultiCell(0, 6, text, "", "L", false)

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// GenerateTextPDF создаёт PDF из текста (с кириллицей) и сохраняет в path.
func GenerateTextPDF(text, title, outPath string) error {
	data, err := RenderTextPDF(text, title)
	if err != nil {
		return err
	}
	return os.WriteFile(outPath, data, 0o644)
}
