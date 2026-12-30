package main

import (
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/divijg19/Praxis/internal/content"
	"github.com/divijg19/Praxis/internal/stats"
)

func TestPublishedRoute(t *testing.T) {
	ids := content.IDs()
	p := stats.Progress{Entries: map[string]stats.Stats{"outside_catalog": {Completions: 8}}}
	if s := practiceStatus(p); s.Mastery["Unseen"] != len(ids) || s.Mastery["Experienced"] != 0 {
		t.Fatal(s.Mastery)
	}
	core := 0
	for i, id := range ids {
		d, ok := content.DescriptionFor(id)
		if !ok || d.ID != id || d.StartRow < 2 || d.StartRow > len(d.Content) || d.Stage == "" || d.Concept == "" || d.Par < 1 {
			t.Fatalf("metadata: %s", id)
		}
		line := d.Content[d.StartRow-1]
		if d.StartCol < 0 || d.StartCol > len(line) || !utf8.ValidString(line[:d.StartCol]) || (len(line) > 0 && d.StartCol == len(line)) {
			t.Fatalf("cursor: %s", id)
		}
		for n := 0; n < 3; n++ {
			p.Entries[id] = stats.Stats{Starts: n + 1, Completions: n, LastPlayed: "2026-01-01"}
			s := practiceStatus(p)
			if s.Next == nil || s.Next.ID != id || s.Next.Completions != n || s.Next.Layer != d.Layer || s.Next.Stage != d.Stage || s.Next.Tier != content.Tier(id) {
				t.Fatalf("destination %s/%d: %+v", id, n, s.Next)
			}
			if n == 1 && content.Tier(id) == "core" {
				core++
			}
			if s.Onboarding.Completed != core || s.Onboarding.Complete != (core == len(content.CoreTutorialIDs())) || s.Mastery["Practiced"] != i {
				t.Fatalf("milestone %s/%d: %+v", id, n, s)
			}
		}
		p.Entries[id] = stats.Stats{Starts: 3, Completions: 3, LastPlayed: "2026-01-01"}
	}
	if s := practiceStatus(p); s.Next != nil || s.Review == nil || s.Review.ID != ids[0] || s.Catalog.Completed != len(ids) {
		t.Fatalf("finished: %+v", s)
	}
	for i, id := range ids {
		p.Entries[id] = stats.Stats{Starts: 8, Completions: 8, LastPlayed: "2025-01-01"}
		s := practiceStatus(p)
		if s.Mastery["Experienced"] != i+1 || s.Review == nil || s.Review.ID != ids[(i+1)%len(ids)] {
			t.Fatalf("review after %s: %+v", id, s)
		}
	}
}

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
