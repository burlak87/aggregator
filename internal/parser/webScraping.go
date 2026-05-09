package parser

import (
	"aggregator/internal/models"
	"fmt"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/gocolly/colly"
	"github.com/playwright-community/playwright-go"
)

type WebScraping struct {
	url    string
	source string
}

func NewWebScrapingParser(source models.SourceConfig) *WebScraping {
	return &WebScraping{
		url:    source.URL,
		source: source.Name,
	}
}

func (w *WebScraping) Parse(source models.SourceConfig) (*models.Vacancy, error) {
	html, err := w.fetchWithColly(source.URL)

	if err != nil || strings.TrimSpace(html) == "" {
		html, err = w.FetchWithPlaywright(source.URL)
		if err != nil || strings.TrimSpace(html) == "" {
			return nil, err
		}
	}

	vacancy, err := w.ExtractWithGoquery(html, source.Field)
	if err != nil {
		return nil, err
	}

	return vacancy, nil
}

func (w *WebScraping) fetchWithColly(url string) (string, error) {
	var html string
	c := colly.NewCollector()

	c.OnRequest(func(r *colly.Request) {
		fmt.Printf("Visiting %s\n", r.URL)
	})
	c.OnResponse(func(r *colly.Response) {
		html = string(r.Body)
	})

	err := c.Visit(url)
	if err != nil {
		return "", err
	}

	// for page := 0; page < 3; page++ {
	// 	urlCreated := fmt.Sprintf("%s=%v", url, page)
	// 	err := c.Visit(urlCreated)
	// 	if err != nil {
	// 		log.Fatal(err.Error())
	// 	}
	// }

	c.Wait()
	return html, nil
}

func (w *WebScraping) FetchWithPlaywright(url string) (string, error) {
	pw, err := playwright.Run()
	if err != nil {
		return "", err
	}
	defer pw.Stop()

	browser, err := pw.Chromium.Launch()
	if err != nil {
		return "", err
	}
	defer browser.Close()

	page, err := browser.NewPage()
	if err != nil {
		return "", err
	}

	_, err = page.Goto(url)
	if err != nil {
		return "", err
	}

	err = page.WaitForLoadState(playwright.PageWaitForLoadStateOptions{
		State: playwright.LoadStateNetworkidle,
	})
	if err != nil {
		return "", err
	}

	// _, _ := page.WaitForLoadState("networkidle")

	content, err := page.Content()
	if err != nil {
		return "", err
	}

	return content, nil
}

func (w *WebScraping) ExtractWithGoquery(html string, fields []models.FieldConfig) (*models.Vacancy, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil, err
	}

	result := &models.Vacancy{Values: map[string]string{}}

	for _, field := range fields {
		value := ""
		for _, sel := range field.Selectors {
			s := doc.Find(string(sel)).First()
			if s.Length() == 0 {
				continue
			}

			if field.Attr != "" {
				v, ok := s.Attr(field.Attr)
				if ok {
					value = strings.TrimSpace(v)
				}
			} else {
				value = strings.TrimSpace(s.Text())
			}

			if value != "" {
				break
			}
		}

		if value == "" && field.Required {
			return nil, fmt.Errorf("required field not found: %s", field.Name)
		}

		result.Values[field.Name] = value
	}

	return result, nil
}
