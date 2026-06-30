package service

import (
	"strings"
	"testing"
	"time"
)

func TestBuildICS(t *testing.T) {
	start := time.Date(2026, 7, 10, 14, 0, 0, 0, time.UTC)
	ics := BuildICS([]CalendarEvent{{
		UID:         "app-1@job-aggregator",
		Start:       start,
		DurationMin: 90,
		Summary:     "Собеседование: Acme, Inc — Go Developer",
		Description: "тест",
		URL:         "https://hh.ru/vacancy/1",
	}})

	for _, want := range []string{
		"BEGIN:VCALENDAR", "VERSION:2.0", "BEGIN:VEVENT",
		"UID:app-1@job-aggregator",
		"DTSTART:20260710T140000Z",
		"DTEND:20260710T153000Z", // +90 минут
		"URL:https://hh.ru/vacancy/1",
		"END:VEVENT", "END:VCALENDAR",
	} {
		if !strings.Contains(ics, want) {
			t.Errorf("в .ics нет %q\n%s", want, ics)
		}
	}
	// Запятая в SUMMARY должна быть экранирована.
	if !strings.Contains(ics, "Acme\\, Inc") {
		t.Errorf("запятая в SUMMARY не экранирована:\n%s", ics)
	}
	// CRLF-переносы строк по RFC 5545.
	if !strings.Contains(ics, "\r\n") {
		t.Errorf("ожидали CRLF-переводы строк")
	}
}

func TestBuildICSDefaultDuration(t *testing.T) {
	start := time.Date(2026, 7, 10, 9, 0, 0, 0, time.UTC)
	ics := BuildICS([]CalendarEvent{{UID: "x", Start: start, Summary: "S"}})
	if !strings.Contains(ics, "DTEND:20260710T100000Z") { // default 60 минут
		t.Errorf("ожидали дефолтную длительность 60 минут:\n%s", ics)
	}
}

func TestBuildICSEmpty(t *testing.T) {
	ics := BuildICS(nil)
	if !strings.Contains(ics, "BEGIN:VCALENDAR") || !strings.Contains(ics, "END:VCALENDAR") {
		t.Errorf("пустой календарь должен быть валидным:\n%s", ics)
	}
	if strings.Contains(ics, "BEGIN:VEVENT") {
		t.Errorf("в пустом календаре не должно быть событий")
	}
}
