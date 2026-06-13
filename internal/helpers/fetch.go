package helpers

import (
	"log"
	"math/rand"
	"os"
	"time"

	"github.com/gocolly/colly"
)

// UserAgents — пул реальных браузерных User-Agent для ротации (≥10 вариантов).
var UserAgents = []string{
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/137.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/136.0.0.0 Safari/537.36 Edg/136.0.0.0",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/137.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.4 Safari/605.1.15",
	"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/137.0.0.0 Safari/537.36",
	"Mozilla/5.0 (X11; Linux x86_64; rv:139.0) Gecko/20100101 Firefox/139.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:139.0) Gecko/20100101 Firefox/139.0",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10.15; rv:139.0) Gecko/20100101 Firefox/139.0",
	"Mozilla/5.0 (X11; Ubuntu; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/136.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 11.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/137.0.0.0 Safari/537.36",
	"Mozilla/5.0 (iPhone; CPU iPhone OS 18_4 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.4 Mobile/15E148 Safari/604.1",
	"Mozilla/5.0 (Linux; Android 15; Pixel 9) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/137.0.0.0 Mobile Safari/537.36",
}

// RandomUserAgent возвращает случайный User-Agent из пула.
func RandomUserAgent() string {
	return UserAgents[rand.Intn(len(UserAgents))]
}

// RandomDelay возвращает случайную задержку в диапазоне [min, max].
func RandomDelay(min, max time.Duration) time.Duration {
	if max <= min {
		return min
	}
	return min + time.Duration(rand.Int63n(int64(max-min)))
}

// FetchOptions управляет поведением FetchWithColly.
type FetchOptions struct {
	UserAgents  []string      // пул User-Agent для ротации
	MinDelay    time.Duration // минимальная задержка между запросами к домену
	MaxDelay    time.Duration // максимальная задержка
	ProxyURL    string        // HTTP-прокси (опционально)
	MaxBodySize int           // лимит размера тела ответа, байт
	MaxRetries  int           // повторы при 429/503
}

// DefaultFetchOptions — разумные значения по умолчанию; ProxyURL берётся из PROXY_URL.
func DefaultFetchOptions() FetchOptions {
	return FetchOptions{
		UserAgents:  UserAgents,
		MinDelay:    1 * time.Second,
		MaxDelay:    3 * time.Second,
		ProxyURL:    os.Getenv("PROXY_URL"),
		MaxBodySize: 10 * 1024 * 1024, // 10 MB
		MaxRetries:  2,
	}
}

// FetchWithColly загружает страницу с ротацией User-Agent, задержками,
// повтором при 429/503 и опциональным прокси (настройки по умолчанию).
func FetchWithColly(targetURL string) (string, error) {
	return FetchWithCollyOpts(targetURL, DefaultFetchOptions())
}

// FetchWithCollyOpts — то же, но с явными опциями.
func FetchWithCollyOpts(targetURL string, opts FetchOptions) (string, error) {
	uas := opts.UserAgents
	if len(uas) == 0 {
		uas = UserAgents
	}

	var lastErr error
	for attempt := 0; attempt <= opts.MaxRetries; attempt++ {
		if attempt > 0 {
			// экспоненциальная пауза перед повтором
			time.Sleep(time.Duration(attempt) * time.Second)
		}

		c := colly.NewCollector(colly.IgnoreRobotsTxt())
		if opts.MaxBodySize > 0 {
			c.MaxBodySize = opts.MaxBodySize
		}
		_ = c.Limit(&colly.LimitRule{
			DomainGlob:  "*",
			Delay:       opts.MinDelay,
			RandomDelay: opts.MaxDelay - opts.MinDelay,
		})
		if opts.ProxyURL != "" {
			if err := c.SetProxy(opts.ProxyURL); err != nil {
				return "", err
			}
		}

		var html string
		var status int

		c.OnRequest(func(r *colly.Request) {
			r.Headers.Set("User-Agent", uas[rand.Intn(len(uas))])
			r.Headers.Set("Accept-Language", "ru-RU,ru;q=0.9,en;q=0.8")
		})
		c.OnResponse(func(r *colly.Response) {
			html = string(r.Body)
			status = r.StatusCode
		})
		c.OnError(func(r *colly.Response, err error) {
			status = r.StatusCode
			lastErr = err
		})

		if err := c.Visit(targetURL); err != nil {
			lastErr = err
		}
		c.Wait()

		// повтор при троттлинге/временной недоступности
		if status == 429 || status == 503 {
			log.Printf("fetch: %s -> %d, retry %d/%d", targetURL, status, attempt+1, opts.MaxRetries)
			continue
		}
		if html != "" {
			return html, nil
		}
	}

	return "", lastErr
}
