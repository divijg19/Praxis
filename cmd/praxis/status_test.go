package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/divijg19/Praxis/internal/content"
	"github.com/divijg19/Praxis/internal/stats"
)

func TestPracticeStatus(t *testing.T) {
	freshProgress(t)
	read := func() snapshot {
		t.Helper()
		before, _ := runPraxis(t, "stats", "--json")
		raw, code := runPraxis(t, "status", "--json")
		var s snapshot
		if code != 0 || json.Unmarshal([]byte(raw), &s) != nil || strings.Contains(raw, `"keys"`) {
			t.Fatalf("invalid status: %s", raw)
		}
		after, _ := runPraxis(t, "stats", "--json")
		next, _ := runPraxis(t, "next")
		if before != after || (s.Next == nil) != (strings.TrimSpace(next) == "") ||
			(s.Next != nil && s.Next.ID != strings.TrimSpace(next)) {
			t.Fatalf("status disagrees with CLI or wrote progress: %s", raw)
		}
		return s
	}
	ids := content.IDs()
	if s := read(); s.Catalog.Total != len(ids) || s.Onboarding.Total != len(content.CoreTutorialIDs()) ||
		s.Review != nil || s.Next == nil || s.Next.ID != ids[0] {
		t.Fatalf("fresh status: %+v", s)
	}
	fill := func(ids []string, count int) {
		t.Helper()
		if err := stats.Mutate(func(p *stats.Progress) error {
			for _, id := range ids {
				p.Entries[id] = stats.Stats{Starts: count, Completions: count, LastPlayed: "2026-01-01"}
			}
			return nil
		}); err != nil {
			t.Fatal(err)
		}
	}
	fill(content.CoreTutorialIDs(), 1)
	if s := read(); !s.Onboarding.Complete || s.Next == nil || s.Next.Completions != 1 || s.Review != nil {
		t.Fatalf("core status: %+v", s)
	}
	fill(ids, 3)
	if s := read(); s.Next != nil || s.Review == nil || s.Catalog.Completed != len(ids) {
		t.Fatalf("completed status: %+v", s)
	}
}
