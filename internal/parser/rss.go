package parser

import (
	"encoding/xml"
	"fmt"
	"strings"
	"time"

	"aggregator/internal/helpers"
	"aggregator/internal/models"
	"aggregator/internal/repository"
)

// RSSParser читает RSS 2.0 / Atom ленты вакансий.
type RSSParser struct {
	source models.SourceConfig
}

func NewRSSParser(source models.SourceConfig) *RSSParser {
	return &RSSParser{source: source}
}

// Parse реализует интерфейс service.Parser (config-driven путь, FactoryService):
// читает source.URL и возвращает VacancyMap'ы.
func (p *RSSParser) Parse(source models.SourceConfig) ([]models.VacancyMap, error) {
	jobs, err := FetchRSS(source.URL, source.Name)
	if err != nil {
		return nil, err
	}
	maps := make([]models.VacancyMap, 0, len(jobs))
	for _, j := range jobs {
		maps = append(maps, models.VacancyMap{Values: map[string]string{
			"title":       j.Title,
			"url":         j.URL,
			"description": j.Description,
			"published":   j.Published.Format(time.RFC3339),
		}})
	}
	return maps, nil
}

// FetchRSS загружает и разбирает ленту, возвращая записи как repository.Job.
func FetchRSS(feedURL, source string) ([]repository.Job, error) {
	html, err := helpers.FetchWithColly(feedURL)
	if err != nil {
		return nil, fmt.Errorf("fetch rss %s: %w", feedURL, err)
	}
	return ParseRSS([]byte(html), source)
}

// --- структуры RSS 2.0 ---
type rssFeed struct {
	XMLName xml.Name  `xml:"rss"`
	Items   []rssItem `xml:"channel>item"`
}

type rssItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	PubDate     string `xml:"pubDate"`
	Description string `xml:"description"`
}

// --- структуры Atom ---
type atomFeed struct {
	XMLName xml.Name    `xml:"feed"`
	Entries []atomEntry `xml:"entry"`
}

type atomEntry struct {
	Title   string     `xml:"title"`
	Links   []atomLink `xml:"link"`
	Updated string     `xml:"updated"`
	Summary string     `xml:"summary"`
}

type atomLink struct {
	Href string `xml:"href,attr"`
	Rel  string `xml:"rel,attr"`
}

// ParseRSS разбирает RSS 2.0 или Atom (по содержимому) в записи вакансий.
func ParseRSS(data []byte, source string) ([]repository.Job, error) {
	trimmed := strings.TrimSpace(string(data))

	if strings.Contains(trimmed, "<feed") {
		return parseAtom(data, source)
	}
	return parseRSS2(data, source)
}

func parseRSS2(data []byte, source string) ([]repository.Job, error) {
	var feed rssFeed
	if err := xml.Unmarshal(data, &feed); err != nil {
		return nil, fmt.Errorf("parse rss: %w", err)
	}

	jobs := make([]repository.Job, 0, len(feed.Items))
	for _, it := range feed.Items {
		title := strings.TrimSpace(it.Title)
		link := strings.TrimSpace(it.Link)
		if title == "" || link == "" {
			continue
		}
		jobs = append(jobs, repository.Job{
			Source:      source,
			Title:       title,
			URL:         link,
			Description: strings.TrimSpace(it.Description),
			Published:   parseFeedDate(it.PubDate),
		})
	}
	return jobs, nil
}

func parseAtom(data []byte, source string) ([]repository.Job, error) {
	var feed atomFeed
	if err := xml.Unmarshal(data, &feed); err != nil {
		return nil, fmt.Errorf("parse atom: %w", err)
	}

	jobs := make([]repository.Job, 0, len(feed.Entries))
	for _, e := range feed.Entries {
		title := strings.TrimSpace(e.Title)
		link := atomPrimaryLink(e.Links)
		if title == "" || link == "" {
			continue
		}
		jobs = append(jobs, repository.Job{
			Source:      source,
			Title:       title,
			URL:         link,
			Description: strings.TrimSpace(e.Summary),
			Published:   parseFeedDate(e.Updated),
		})
	}
	return jobs, nil
}

// atomPrimaryLink выбирает ссылку rel="alternate" или первую доступную.
func atomPrimaryLink(links []atomLink) string {
	for _, l := range links {
		if l.Rel == "alternate" || l.Rel == "" {
			return strings.TrimSpace(l.Href)
		}
	}
	if len(links) > 0 {
		return strings.TrimSpace(links[0].Href)
	}
	return ""
}

// parseFeedDate разбирает дату RSS (RFC1123Z) или Atom (RFC3339).
func parseFeedDate(s string) time.Time {
	s = strings.TrimSpace(s)
	for _, layout := range []string{time.RFC1123Z, time.RFC1123, time.RFC3339, "2006-01-02T15:04:05Z"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t
		}
	}
	return time.Time{}
}
