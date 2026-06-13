package service

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strings"

	"github.com/ledongthuc/pdf"
)

// ErrUnsupportedResume — формат файла не поддерживается.
var ErrUnsupportedResume = fmt.Errorf("unsupported resume format")

// ExtractResumeText извлекает текст из файла резюме по расширению/содержимому.
func ExtractResumeText(filename string, data []byte) (string, error) {
	switch {
	case strings.HasSuffix(strings.ToLower(filename), ".pdf") || bytes.HasPrefix(data, []byte("%PDF")):
		return extractPDF(data)
	case strings.HasSuffix(strings.ToLower(filename), ".docx") || bytes.HasPrefix(data, []byte("PK")):
		return extractDOCX(data)
	case strings.HasSuffix(strings.ToLower(filename), ".txt"):
		return string(data), nil
	default:
		return "", ErrUnsupportedResume
	}
}

func extractPDF(data []byte) (string, error) {
	r, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", fmt.Errorf("read pdf: %w", err)
	}
	var buf bytes.Buffer
	reader, err := r.GetPlainText()
	if err != nil {
		return "", fmt.Errorf("pdf text: %w", err)
	}
	if _, err := io.Copy(&buf, reader); err != nil {
		return "", err
	}
	return buf.String(), nil
}

var docxTagRe = regexp.MustCompile(`<[^>]+>`)

func extractDOCX(data []byte) (string, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", fmt.Errorf("open docx: %w", err)
	}

	for _, f := range zr.File {
		if f.Name != "word/document.xml" {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return "", err
		}
		defer rc.Close()

		raw, err := io.ReadAll(rc)
		if err != nil {
			return "", err
		}
		// абзацы/переносы -> пробелы, затем срезаем XML-теги
		xml := string(raw)
		xml = strings.ReplaceAll(xml, "</w:p>", "\n")
		xml = strings.ReplaceAll(xml, "<w:br/>", "\n")
		text := docxTagRe.ReplaceAllString(xml, "")
		return strings.TrimSpace(text), nil
	}
	return "", fmt.Errorf("docx: word/document.xml not found")
}

// skillsDictionary — словарь распознаваемых навыков (нижний регистр).
var skillsDictionary = []string{
	"golang", "go", "python", "java", "javascript", "typescript", "c++", "c#", "rust", "php",
	"ruby", "kotlin", "scala", "swift", "elixir",
	"postgresql", "postgres", "mysql", "mongodb", "redis", "cassandra", "clickhouse", "elasticsearch",
	"kafka", "rabbitmq", "nats", "grpc", "graphql", "rest",
	"docker", "kubernetes", "k8s", "terraform", "ansible", "helm", "prometheus", "grafana",
	"aws", "gcp", "azure", "linux", "nginx", "git", "ci/cd",
	"react", "vue", "angular", "node.js", "nodejs", "django", "flask", "fastapi", "spring", "gin",
}

// boundary-aware матч (чтобы 'go' не ловился внутри 'mongodb')
var skillPatterns = buildSkillPatterns()

func buildSkillPatterns() map[string]*regexp.Regexp {
	m := make(map[string]*regexp.Regexp, len(skillsDictionary))
	for _, s := range skillsDictionary {
		// границы — не-буквенно-цифровой символ (учитываем +, # как часть навыка)
		m[s] = regexp.MustCompile(`(?i)(^|[^a-z0-9+#.])` + regexp.QuoteMeta(s) + `($|[^a-z0-9+#])`)
	}
	return m
}

// ExtractSkills находит навыки из словаря в тексте резюме (нормализованные).
func ExtractSkills(text string) []string {
	found := map[string]bool{}
	for _, skill := range skillsDictionary {
		if skillPatterns[skill].MatchString(text) {
			found[normalizeSkill(skill)] = true
		}
	}

	result := make([]string, 0, len(found))
	for s := range found {
		result = append(result, s)
	}
	sort.Strings(result)
	return result
}

// normalizeSkill приводит синонимы к каноничному виду.
func normalizeSkill(s string) string {
	switch s {
	case "go":
		return "golang"
	case "postgres":
		return "postgresql"
	case "k8s":
		return "kubernetes"
	case "nodejs":
		return "node.js"
	default:
		return s
	}
}
