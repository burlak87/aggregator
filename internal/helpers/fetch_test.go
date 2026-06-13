package helpers

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestDefaultFetchOptions(t *testing.T) {
	opts := DefaultFetchOptions()
	if len(opts.UserAgents) < 10 {
		t.Errorf("ожидали минимум 10 User-Agent, got %d", len(opts.UserAgents))
	}
	if opts.MinDelay < time.Second {
		t.Errorf("минимальная задержка должна быть >= 1с, got %v", opts.MinDelay)
	}
}

func TestRandomUserAgentRotation(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 300; i++ {
		seen[RandomUserAgent()] = true
	}
	if len(seen) < 5 {
		t.Errorf("ожидали ротацию по пулу, уникальных: %d", len(seen))
	}
}

func TestRandomDelayInRange(t *testing.T) {
	for i := 0; i < 100; i++ {
		d := RandomDelay(time.Second, 3*time.Second)
		if d < time.Second || d > 3*time.Second {
			t.Fatalf("задержка вне диапазона: %v", d)
		}
	}
	if RandomDelay(time.Second, time.Second) != time.Second {
		t.Error("при min==max ожидали min")
	}
}

// сервер собирает User-Agent'ы и отдаёт 503 на первый запрос (проверка ретрая).
func TestFetchWithCollyRotatesUAAndRetries(t *testing.T) {
	var mu sync.Mutex
	var agents []string
	var calls atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		agents = append(agents, r.Header.Get("User-Agent"))
		mu.Unlock()

		if calls.Add(1) == 1 {
			w.WriteHeader(http.StatusServiceUnavailable) // 503 -> должен быть ретрай
			return
		}
		_, _ = w.Write([]byte("<html>ok</html>"))
	}))
	defer srv.Close()

	opts := DefaultFetchOptions()
	opts.MinDelay = 0 // ускоряем тест
	opts.MaxDelay = 0
	opts.MaxRetries = 3

	html, err := FetchWithCollyOpts(srv.URL, opts)
	if err != nil {
		t.Fatalf("FetchWithCollyOpts: %v", err)
	}
	if html != "<html>ok</html>" {
		t.Errorf("неожиданное тело: %q", html)
	}
	if calls.Load() < 2 {
		t.Errorf("ожидали ретрай после 503, вызовов: %d", calls.Load())
	}

	mu.Lock()
	defer mu.Unlock()
	for _, ua := range agents {
		if ua == "" {
			t.Error("User-Agent не выставлен")
		}
	}
}
