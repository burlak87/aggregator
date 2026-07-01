package service

import (
	"fmt"
	"strings"
	"time"
)

// CalendarEvent — одно событие для .ics (например, собеседование).
type CalendarEvent struct {
	UID         string
	Start       time.Time
	DurationMin int
	Summary     string
	Description string
	URL         string
}

// BuildICS собирает iCalendar (RFC 5545) из событий. Возвращает текст .ics.
// Чистая функция — тестируется без БД.
func BuildICS(events []CalendarEvent) string {
	var b strings.Builder
	b.WriteString("BEGIN:VCALENDAR\r\n")
	b.WriteString("VERSION:2.0\r\n")
	b.WriteString("PRODID:-//JobAggregator//Tracker//RU\r\n")
	b.WriteString("CALSCALE:GREGORIAN\r\n")
	b.WriteString("METHOD:PUBLISH\r\n")

	now := time.Now().UTC()
	for _, e := range events {
		dur := e.DurationMin
		if dur <= 0 {
			dur = 60
		}
		start := e.Start.UTC()
		end := start.Add(time.Duration(dur) * time.Minute)

		b.WriteString("BEGIN:VEVENT\r\n")
		fmt.Fprintf(&b, "UID:%s\r\n", icsEscape(e.UID))
		fmt.Fprintf(&b, "DTSTAMP:%s\r\n", now.Format("20060102T150405Z"))
		fmt.Fprintf(&b, "DTSTART:%s\r\n", start.Format("20060102T150405Z"))
		fmt.Fprintf(&b, "DTEND:%s\r\n", end.Format("20060102T150405Z"))
		fmt.Fprintf(&b, "SUMMARY:%s\r\n", icsEscape(e.Summary))
		if e.Description != "" {
			fmt.Fprintf(&b, "DESCRIPTION:%s\r\n", icsEscape(e.Description))
		}
		if e.URL != "" {
			fmt.Fprintf(&b, "URL:%s\r\n", icsEscape(e.URL))
		}
		b.WriteString("END:VEVENT\r\n")
	}

	b.WriteString("END:VCALENDAR\r\n")
	return b.String()
}

// icsEscape экранирует спецсимволы значений по RFC 5545 (запятая, точка с
// запятой, обратный слэш, перевод строки).
func icsEscape(s string) string {
	r := strings.NewReplacer(
		"\\", "\\\\",
		";", "\\;",
		",", "\\,",
		"\n", "\\n",
		"\r", "",
	)
	return r.Replace(s)
}
