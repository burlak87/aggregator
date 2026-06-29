package parser

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"aggregator/internal/helpers"
	"aggregator/internal/repository"

	"github.com/PuerkitoBio/goquery"
)

// Парсеры SPA-сайтов на Next.js: данные вакансий лежат в JSON-блоке
// <script id="__NEXT_DATA__">, а не в HTML-разметке, поэтому CSS-селекторы
// неприменимы (TASK-056).

// NextDataConfig описывает источник, парсящийся из __NEXT_DATA__.
type NextDataConfig struct {
	Name      string
	SearchURL func(stack string) string
	Parse     func(html, source string) ([]repository.Job, error)
}

// NextDataSources — реестр SPA-источников (Next.js).
var NextDataSources = map[string]*NextDataConfig{
	"arc_dev": {
		Name:      "arc.dev",
		SearchURL: func(s string) string { return "https://arc.dev/remote-jobs?search=" + s },
		Parse:     ParseArcDev,
	},
	"remote_co": {
		Name:      "remote.co",
		SearchURL: func(s string) string { return "https://remote.co/remote-jobs/developer/" },
		Parse:     ParseRemoteCo,
	},
}

// NextDataByName ищет SPA-конфиг по имени источника (sources.name).
func NextDataByName(name string) *NextDataConfig {
	for _, c := range NextDataSources {
		if c.Name == name {
			return c
		}
	}
	return nil
}

// extractNextData достаёт содержимое скрипта __NEXT_DATA__ из HTML.
func extractNextData(html string) ([]byte, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil, err
	}
	raw := doc.Find("script#__NEXT_DATA__").First().Text()
	if strings.TrimSpace(raw) == "" {
		return nil, fmt.Errorf("__NEXT_DATA__ not found")
	}
	return []byte(raw), nil
}

// --- arc.dev ---

type arcNextData struct {
	Props struct {
		PageProps struct {
			ExternalJobs []struct {
				Title     string `json:"title"`
				URLString string `json:"urlString"`
				Company   struct {
					Name string `json:"name"`
				} `json:"company"`
				PostedAt int64 `json:"postedAt"`
			} `json:"externalJobs"`
		} `json:"pageProps"`
	} `json:"props"`
}

// ParseArcDev извлекает вакансии arc.dev из __NEXT_DATA__.
func ParseArcDev(html, source string) ([]repository.Job, error) {
	data, err := extractNextData(html)
	if err != nil {
		return nil, err
	}
	var nd arcNextData
	if err := json.Unmarshal(data, &nd); err != nil {
		return nil, fmt.Errorf("arc.dev parse: %w", err)
	}

	var jobs []repository.Job
	for _, j := range nd.Props.PageProps.ExternalJobs {
		if j.Title == "" || j.URLString == "" {
			continue
		}
		job := repository.Job{
			Source:  source,
			Title:   j.Title,
			URL:     "https://arc.dev/remote-jobs/" + j.URLString,
			Company: j.Company.Name,
		}
		if j.PostedAt > 0 {
			job.Published = time.Unix(j.PostedAt, 0).UTC()
		}
		jobs = append(jobs, job)
	}
	return jobs, nil
}

// --- remote.co ---

type remoteCoNextData struct {
	Props struct {
		PageProps struct {
			JobCardData struct {
				Jobs struct {
					Results []struct {
						Title   string `json:"title"`
						Slug    string `json:"slug"`
						Company struct {
							Name string `json:"name"`
						} `json:"company"`
						SalaryMin      int    `json:"salaryMin"`
						SalaryMax      int    `json:"salaryMax"`
						SalaryCurrency string `json:"salaryCurrency"`
					} `json:"results"`
				} `json:"jobs"`
			} `json:"jobCardData"`
		} `json:"pageProps"`
	} `json:"props"`
}

// ParseRemoteCo извлекает вакансии remote.co из __NEXT_DATA__.
func ParseRemoteCo(html, source string) ([]repository.Job, error) {
	data, err := extractNextData(html)
	if err != nil {
		return nil, err
	}
	var nd remoteCoNextData
	if err := json.Unmarshal(data, &nd); err != nil {
		return nil, fmt.Errorf("remote.co parse: %w", err)
	}

	var jobs []repository.Job
	for _, r := range nd.Props.PageProps.JobCardData.Jobs.Results {
		if r.Title == "" || r.Slug == "" {
			continue
		}
		jobs = append(jobs, repository.Job{
			Source:    source,
			Title:     r.Title,
			URL:       "https://remote.co/job/" + r.Slug,
			Company:   r.Company.Name,
			Salary:    r.SalaryMin,
			SalaryMax: r.SalaryMax,
			Currency:  r.SalaryCurrency,
		})
	}
	return jobs, nil
}

// FetchNextData загружает страницу источника и парсит её через указанный конфиг.
func (c *NextDataConfig) Fetch(stack string) ([]repository.Job, error) {
	html, err := helpers.FetchWithColly(c.SearchURL(stack))
	if err != nil || strings.TrimSpace(html) == "" {
		html, err = helpers.FetchWithPlaywright(c.SearchURL(stack))
		if err != nil {
			return nil, fmt.Errorf("fetch %s: %w", c.Name, err)
		}
	}
	return c.Parse(html, c.Name)
}
