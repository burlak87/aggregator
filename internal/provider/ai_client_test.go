package provider

import (
	"context"
	"errors"
	"testing"
)

type fakeProvider struct {
	name string
	out  string
	err  error
}

func (f *fakeProvider) Name() string { return f.name }
func (f *fakeProvider) Generate(context.Context, string, string) (string, error) {
	return f.out, f.err
}

func TestAIClientFallback(t *testing.T) {
	// первый провайдер падает — клиент переключается на второй
	c := &AIClient{providers: []AIProvider{
		&fakeProvider{name: "gemini", err: errors.New("boom")},
		&fakeProvider{name: "groq", out: "ok-result"},
	}}

	out, err := c.Generate(context.Background(), "sys", "user")
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if out != "ok-result" {
		t.Errorf("ожидали результат второго провайдера, got %q", out)
	}
}

func TestAIClientFirstSucceeds(t *testing.T) {
	c := &AIClient{providers: []AIProvider{
		&fakeProvider{name: "gemini", out: "from-gemini"},
		&fakeProvider{name: "groq", out: "from-groq"},
	}}
	out, _ := c.Generate(context.Background(), "s", "u")
	if out != "from-gemini" {
		t.Errorf("ожидали ответ первого провайдера, got %q", out)
	}
}

func TestAIClientAllFail(t *testing.T) {
	c := &AIClient{providers: []AIProvider{
		&fakeProvider{name: "gemini", err: errors.New("e1")},
		&fakeProvider{name: "groq", err: errors.New("e2")},
	}}
	if _, err := c.Generate(context.Background(), "s", "u"); err == nil {
		t.Error("ожидали ошибку, когда все провайдеры падают")
	}
}

func TestAIClientNotConfigured(t *testing.T) {
	c := NewAIClient(AIConfig{})
	if c.Configured() {
		t.Error("без ключей клиент не должен быть настроен")
	}
	if _, err := c.Generate(context.Background(), "s", "u"); err == nil {
		t.Error("ожидали ошибку без провайдеров")
	}
}

func TestNewAIClientProviderOrder(t *testing.T) {
	// при наличии обоих ключей Gemini идёт первым
	c := NewAIClient(AIConfig{GeminiAPIKey: "g", GroqAPIKey: "q"})
	if len(c.providers) != 2 || c.providers[0].Name() != "gemini" || c.providers[1].Name() != "groq" {
		t.Errorf("неверный порядок провайдеров: %+v", c.providers)
	}
	// только Groq
	c2 := NewAIClient(AIConfig{GroqAPIKey: "q"})
	if len(c2.providers) != 1 || c2.providers[0].Name() != "groq" {
		t.Errorf("ожидали только groq, got %+v", c2.providers)
	}
}
