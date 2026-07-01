package service

import (
	"archive/zip"
	"bytes"
	"fmt"
	"testing"
)

// makePDF собирает минимальный валидный PDF с заданным текстом.
func makePDF(text string) []byte {
	objs := []string{
		"<</Type/Catalog/Pages 2 0 R>>",
		"<</Type/Pages/Kids[3 0 R]/Count 1>>",
		"<</Type/Page/Parent 2 0 R/MediaBox[0 0 612 792]/Contents 4 0 R/Resources<</Font<</F1 5 0 R>>>>>>",
		"",
		"<</Type/Font/Subtype/Type1/BaseFont/Helvetica>>",
	}
	stream := "BT /F1 24 Tf 72 700 Td (" + text + ") Tj ET"
	objs[3] = fmt.Sprintf("<</Length %d>>\nstream\n%s\nendstream", len(stream), stream)

	var buf bytes.Buffer
	buf.WriteString("%PDF-1.4\n")
	offs := make([]int, len(objs)+1)
	for i, o := range objs {
		offs[i+1] = buf.Len()
		buf.WriteString(fmt.Sprintf("%d 0 obj\n%s\nendobj\n", i+1, o))
	}
	xref := buf.Len()
	buf.WriteString(fmt.Sprintf("xref\n0 %d\n", len(objs)+1))
	buf.WriteString("0000000000 65535 f \n")
	for i := 1; i <= len(objs); i++ {
		buf.WriteString(fmt.Sprintf("%010d 00000 n \n", offs[i]))
	}
	buf.WriteString(fmt.Sprintf("trailer\n<</Root 1 0 R/Size %d>>\nstartxref\n%d\n%%%%EOF", len(objs)+1, xref))
	return buf.Bytes()
}

func TestExtractResumeTextPDF(t *testing.T) {
	pdf := makePDF("Golang PostgreSQL Docker Kubernetes")
	text, err := ExtractResumeText("resume.pdf", pdf)
	if err != nil {
		t.Fatalf("ExtractResumeText (pdf): %v", err)
	}
	skills := ExtractSkills(text)
	if len(skills) < 3 {
		t.Errorf("ожидали >=3 навыка из PDF, got %v (text=%q)", skills, text)
	}
}

// makeDOCX собирает минимальный валидный .docx с заданным текстом.
func makeDOCX(t *testing.T, text string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	ct, _ := zw.Create("[Content_Types].xml")
	_, _ = ct.Write([]byte(`<?xml version="1.0"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"/>`))

	doc, _ := zw.Create("word/document.xml")
	_, _ = doc.Write([]byte(`<?xml version="1.0"?><w:document xmlns:w="x"><w:body><w:p><w:r><w:t>` +
		text + `</w:t></w:r></w:p></w:body></w:document>`))

	if err := zw.Close(); err != nil {
		t.Fatalf("zip close: %v", err)
	}
	return buf.Bytes()
}

func TestExtractResumeTextDOCX(t *testing.T) {
	docx := makeDOCX(t, "Senior Go Developer. Стек: Golang, PostgreSQL, Docker, Kubernetes.")
	text, err := ExtractResumeText("resume.docx", docx)
	if err != nil {
		t.Fatalf("ExtractResumeText: %v", err)
	}
	if !bytes.Contains([]byte(text), []byte("Golang")) {
		t.Errorf("текст не извлечён: %q", text)
	}
}

func TestExtractResumeTextUnsupported(t *testing.T) {
	png := []byte("\x89PNG\r\n\x1a\n....")
	if _, err := ExtractResumeText("photo.png", png); err != ErrUnsupportedResume {
		t.Errorf("ожидали ErrUnsupportedResume, got %v", err)
	}
}

func TestExtractSkills(t *testing.T) {
	text := "Опыт: Golang, PostgreSQL, Docker, Kubernetes, React. Знаю Go и postgres."
	skills := ExtractSkills(text)

	want := map[string]bool{"golang": true, "postgresql": true, "docker": true, "kubernetes": true, "react": true}
	got := map[string]bool{}
	for _, s := range skills {
		got[s] = true
	}
	for w := range want {
		if !got[w] {
			t.Errorf("навык %q не найден в %v", w, skills)
		}
	}
	if len(skills) < 3 {
		t.Errorf("ожидали минимум 3 навыка, got %d: %v", len(skills), skills)
	}
}

func TestExtractSkillsNoFalsePositive(t *testing.T) {
	// 'go' внутри 'mongodb'/'algorithm' не должно ловиться как Go
	skills := ExtractSkills("MongoDB algorithms and good engineering")
	for _, s := range skills {
		if s == "golang" {
			t.Errorf("ложное срабатывание golang в %v", skills)
		}
	}
}

func TestExtractResumeTextDOCXAndSkillsCount(t *testing.T) {
	docx := makeDOCX(t, "Backend developer: Golang, Redis, Kafka")
	text, err := ExtractResumeText("cv.docx", docx)
	if err != nil {
		t.Fatalf("ExtractResumeText: %v", err)
	}
	if skills := ExtractSkills(text); len(skills) < 3 {
		t.Errorf("ожидали >=3 навыка из DOCX, got %v", skills)
	}
}
