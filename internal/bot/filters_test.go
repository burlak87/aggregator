package bot

import (
	"strings"
	"testing"
)

func TestFilterStore(t *testing.T) {
	s := newFilterStore()

	if got := s.get(1); got.Market != "" || got.WorkFormat != "" {
		t.Fatalf("expected empty filter, got %+v", got)
	}

	s.setMarket(1, "global")
	s.setFormat(1, "remote")
	got := s.get(1)
	if got.Market != "global" || got.WorkFormat != "remote" {
		t.Fatalf("unexpected filter: %+v", got)
	}

	// Перезапись одного поля не сбрасывает другое.
	s.setMarket(1, "cis")
	if got := s.get(1); got.Market != "cis" || got.WorkFormat != "remote" {
		t.Fatalf("partial update lost state: %+v", got)
	}

	// Изоляция между чатами.
	if got := s.get(2); got.Market != "" {
		t.Fatalf("chat 2 should be empty, got %+v", got)
	}
}

func TestFilterSummary(t *testing.T) {
	out := filterSummary(ChatFilter{})
	if !strings.Contains(out, "по умолчанию") || !strings.Contains(out, "любой") {
		t.Fatalf("empty summary wrong: %q", out)
	}
	out = filterSummary(ChatFilter{Market: "global", WorkFormat: "remote"})
	if !strings.Contains(out, "global") || !strings.Contains(out, "remote") {
		t.Fatalf("summary missing values: %q", out)
	}
}
