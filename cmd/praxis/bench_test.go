package main

import (
	"os/exec"
	"testing"

	"github.com/divijg19/Praxis/internal/content"
	"github.com/divijg19/Praxis/internal/stats"
)

func BenchmarkCatalogValidation(b *testing.B) {
	for b.Loop() {
		if err := content.ValidateAll(); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkStatus(b *testing.B) {
	p := stats.Progress{Entries: map[string]stats.Stats{}}
	for _, id := range content.IDs() {
		p.Entries[id] = stats.Stats{Starts: 3, Completions: 3, LastPlayed: "2026-01-01"}
	}
	for b.Loop() {
		_ = practiceStatus(p)
	}
}

func BenchmarkHistory(b *testing.B) {
	for _, size := range []struct {
		name string
		n    int
	}{{"empty", 0}, {"full", 2000}} {
		b.Run(size.name, func(b *testing.B) {
			b.Setenv("XDG_DATA_HOME", b.TempDir())
			if err := stats.Mutate(func(p *stats.Progress) error {
				for range size.n {
					stats.StartInteractive(p, "grid_rush")
					if _, _, err := stats.Complete(p, stats.Event{ID: "grid_rush", Verified: true, Keys: 7, Par: 7}); err != nil {
						return err
					}
				}
				return nil
			}); err != nil {
				b.Fatal(err)
			}
			for b.Loop() {
				if _, err := stats.Load(); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkCLI(b *testing.B) {
	b.Setenv("XDG_DATA_HOME", b.TempDir())
	for b.Loop() {
		if err := exec.Command(binPath, "status", "--json").Run(); err != nil {
			b.Fatal(err)
		}
	}
}
