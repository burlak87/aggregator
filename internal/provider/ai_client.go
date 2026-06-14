package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"time"
)

// AIProvider — единый интерфейс генерации текста LLM-провайдером.
type AIProvider interface {
	Name() string
	Generate(ctx context.Context, system, user string) (string, error)
}

// AIClient объединяет провайдеров с автоматическим fallback и логированием.
type AIClient struct {
	providers []AIProvider
}

// AIConfig — настройки AI-клиента.
type AIConfig struct {
	GeminiAPIKey string
	GroqAPIKey   string
	ProxyURL     string
}

// NewAIClient собирает клиент: первым пробуется Gemini (если задан ключ),
// затем Groq. Прокси (PROXY_URL) применяется к обоим.
func NewAIClient(cfg AIConfig) *AIClient {
	httpClient := buildHTTPClient(cfg.ProxyURL)

	var providers []AIProvider
	if cfg.GeminiAPIKey != "" {
		providers = append(providers, NewGeminiClient(cfg.GeminiAPIKey, httpClient))
	}
	if cfg.GroqAPIKey != "" {
		providers = append(providers, NewGroqClient(cfg.GroqAPIKey, httpClient))
	}
	return &AIClient{providers: providers}
}

// Configured сообщает, есть ли хотя бы один провайдер.
func (c *AIClient) Configured() bool {
	return len(c.providers) > 0
}

// Generate пробует провайдеров по порядку, переключаясь при ошибке.
// Логирует провайдера, длительность и статус каждого запроса.
func (c *AIClient) Generate(ctx context.Context, system, user string) (string, error) {
	if len(c.providers) == 0 {
		return "", errors.New("no ai provider configured (set GROQ_API_KEY or GEMINI_API_KEY)")
	}

	var lastErr error
	for _, p := range c.providers {
		start := time.Now()
		out, err := p.Generate(ctx, system, user)
		dur := time.Since(start)
		if err != nil {
			log.Printf("ai: provider=%s status=error duration=%s err=%v", p.Name(), dur, err)
			lastErr = err
			continue
		}
		log.Printf("ai: provider=%s status=ok duration=%s", p.Name(), dur)
		return out, nil
	}
	return "", fmt.Errorf("all ai providers failed: %w", lastErr)
}

func buildHTTPClient(proxyURL string) *http.Client {
	client := &http.Client{Timeout: 60 * time.Second}
	if proxyURL != "" {
		if u, err := url.Parse(proxyURL); err == nil {
			client.Transport = &http.Transport{Proxy: http.ProxyURL(u)}
		} else {
			log.Printf("ai: invalid PROXY_URL %q: %v", proxyURL, err)
		}
	}
	return client
}

// --- Groq ---

type GroqClient struct {
	apiKey string
	model  string
	http   *http.Client
}

func NewGroqClient(apiKey string, httpClient *http.Client) *GroqClient {
	return &GroqClient{apiKey: apiKey, model: "llama-3.3-70b-versatile", http: httpClient}
}

func (g *GroqClient) Name() string { return "groq" }

func (g *GroqClient) Generate(ctx context.Context, system, user string) (string, error) {
	body := map[string]any{
		"model": g.model,
		"messages": []map[string]string{
			{"role": "system", "content": system},
			{"role": "user", "content": user},
		},
	}
	b, _ := json.Marshal(body)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		"https://api.groq.com/openai/v1/chat/completions", bytes.NewReader(b))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+g.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := g.http.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("groq status %d", resp.StatusCode)
	}

	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", err
	}
	if len(out.Choices) == 0 {
		return "", errors.New("empty groq response")
	}
	return out.Choices[0].Message.Content, nil
}

// --- Gemini ---

type GeminiClient struct {
	apiKey string
	model  string
	http   *http.Client
}

func NewGeminiClient(apiKey string, httpClient *http.Client) *GeminiClient {
	return &GeminiClient{apiKey: apiKey, model: "gemini-2.5-flash", http: httpClient}
}

func (g *GeminiClient) Name() string { return "gemini" }

func (g *GeminiClient) Generate(ctx context.Context, system, user string) (string, error) {
	body := map[string]any{
		"systemInstruction": map[string]any{
			"parts": []map[string]string{{"text": system}},
		},
		"contents": []map[string]any{
			{"parts": []map[string]string{{"text": user}}},
		},
	}
	b, _ := json.Marshal(body)

	endpoint := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent", g.model)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(b))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", g.apiKey)

	resp, err := g.http.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("gemini status %d", resp.StatusCode)
	}

	var out struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", err
	}
	if len(out.Candidates) == 0 || len(out.Candidates[0].Content.Parts) == 0 {
		return "", errors.New("empty gemini response")
	}
	return out.Candidates[0].Content.Parts[0].Text, nil
}
