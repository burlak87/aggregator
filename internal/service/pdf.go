package service

import (
	"fmt"
	"os"

	"github.com/go-pdf/fpdf"
)

// типичные расположения Unicode-шрифта (кириллица).
var fontCandidates = []string{
	"/usr/share/fonts/dejavu/DejaVuSans.ttf",   // alpine font-dejavu
	"/usr/share/fonts/TTF/DejaVuSans.ttf",      // arch/cachyos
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

// GenerateTextPDF создаёт PDF из текста (с кириллицей) и сохраняет в path.
func GenerateTextPDF(text, title, outPath string) error {
	fontPath := FindUnicodeFont()
	if fontPath == "" {
		return fmt.Errorf("unicode font not found (set FONT_PATH or install font-dejavu)")
	}

	fontBytes, err := os.ReadFile(fontPath)
	if err != nil {
		return fmt.Errorf("read font: %w", err)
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

	return pdf.OutputFileAndClose(outPath)
}
