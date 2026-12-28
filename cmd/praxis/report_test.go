package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/divijg19/Praxis/internal/content"
	"github.com/divijg19/Praxis/internal/stats"
)

func TestReportEmpty(t *testing.T) {
	freshProgress(t)
	out, code := runPraxis(t, "report")
	if code != 0 {
		t.Fatalf("report exit %d: %s", code, out)
	}
	for _, want := range []string{"Private practice report", "Total: 0", "Tutorial: 0", "none"} {
		if !strings.Contains(out, want) {
			t.Errorf("empty report missing %q: %s", want, out)
		}
	}
	jsonOut, code := runPraxis(t, "report", "--json")
	if code != 0 {
		t.Fatalf("report --json exit %d: %s", code, jsonOut)
	}
	var data struct {
		Runs   int `json:"runs"`
		Recent []struct {
			ID string `json:"id"`
		} `json:"recent"`
	}
	if err := json.Unmarshal([]byte(jsonOut), &data); err != nil {
		t.Fatal(err)
	}
	if data.Runs != 0 || len(data.Recent) != 0 {
		t.Fatalf("empty report has runs: %s", jsonOut)
	}
	if _, code := runPraxis(t, "report", "--bogus"); code != 1 {
		t.Error("report must reject unknown flags")
	}
}

func TestReportDescriptiveAndReadOnly(t *testing.T) {
	freshProgress(t)
	for _, id := range []string{"find_diw_combo", "grid_rush"} {
		if _, code := runPraxis(t, "start", id); code != 0 {
			t.Fatalf("start %s failed", id)
		}
	}
	if _, code := runPraxis(t, "hint", "find_diw_combo", "2"); code != 0 {
		t.Fatal("hint reveal failed")
	}
	for _, id := range []string{"find_diw_combo", "grid_rush", "grid_rush"} {
		out, code := runPraxisStdin(t, canonicalInput(t, id), "complete", id)
		if code != 0 || !strings.Contains(out, `"verified":true`) {
			t.Fatalf("complete %s failed: %s", id, out)
		}
	}
	before, err := stats.Load()
	if err != nil {
		t.Fatal(err)
	}

	jsonOut, code := runPraxis(t, "report", "--json")
	if code != 0 {
		t.Fatalf("report --json exit %d: %s", code, jsonOut)
	}
	var data struct {
		CompletionsByLayer map[string]int `json:"completions_by_layer"`
		Runs               int            `json:"runs"`
		Marks              map[string]int `json:"marks"`
		HintRuns           int            `json:"hint_runs"`
		HintKeyEquivalents int            `json:"hint_key_equivalents"`
		Recent             []struct {
			ID           string `json:"id"`
			VerifiedKeys int    `json:"verified_keys"`
			Par          int    `json:"par"`
			Marks        int    `json:"marks"`
			HintCost     int    `json:"hint_cost"`
		} `json:"recent"`
	}
	if err := json.Unmarshal([]byte(jsonOut), &data); err != nil {
		t.Fatal(err)
	}
	if data.Runs != 3 || len(data.Recent) != 3 {
		t.Fatalf("runs = %d, recent = %d: %s", data.Runs, len(data.Recent), jsonOut)
	}
	if data.CompletionsByLayer["Tutorial"] != 2 || data.CompletionsByLayer["Training"] != 1 || data.CompletionsByLayer["Trial"] != 0 {
		t.Errorf("layer distribution = %v", data.CompletionsByLayer)
	}
	if data.Marks["3"] != 2 || data.Marks["1"] != 1 {
		t.Errorf("marks distribution = %v", data.Marks)
	}
	if data.HintRuns != 1 || data.HintKeyEquivalents != 3 {
		t.Errorf("hint usage = %d runs, %d key-equivalents", data.HintRuns, data.HintKeyEquivalents)
	}
	first := data.Recent[0]
	if first.ID != "find_diw_combo" || first.VerifiedKeys != 5 || first.Par != 5 || first.Marks != 1 || first.HintCost != 3 {
		t.Errorf("recent run = %+v", first)
	}

	out, code := runPraxis(t, "report")
	if code != 0 {
		t.Fatalf("report exit %d: %s", code, out)
	}
	for _, want := range []string{"Runs with hints: 1", "Hint key-equivalents: 3", "3 marks: 2   2 marks: 0   1 mark: 1"} {
		if !strings.Contains(out, want) {
			t.Errorf("report missing %q: %s", want, out)
		}
	}
	lower := strings.ToLower(out + jsonOut)
	for _, banned := range []string{"score", "rank", "leaderboard", "achievement", "xp"} {
		if strings.Contains(lower, banned) {
			t.Errorf("report contains score-like term %q", banned)
		}
	}
	if strings.Contains(out+jsonOut, content.HintText("find_diw_combo", 1)) {
		t.Error("report leaked hint text")
	}

	after, err := stats.Load()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(before, after) {
		t.Fatal("report mutated progress")
	}
}

func TestReportHistoryWindow(t *testing.T) {
	freshProgress(t)
	const id = "find_diw_combo"
	if out, code := runPraxis(t, "stats", id); code != 0 || strings.Contains(out, "Best ") {
		t.Fatalf("unexpected personal best before first completion: %s", out)
	}
	p, err := stats.Load()
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2001; i++ {
		event := stats.Event{ID: id, Verified: true, Keys: 5, Par: 5, Edits: 1}
		if i == 0 {
			event.HintCost = 1
		}
		if _, _, err := stats.Complete(&p, event); err != nil {
			t.Fatal(err)
		}
	}
	if err := stats.Save(p); err != nil {
		t.Fatal(err)
	}
	out, code := runPraxis(t, "report", "--json")
	var data reportData
	if code != 0 || json.Unmarshal([]byte(out), &data) != nil || data.CompletionsByLayer["Training"] != 2001 ||
		data.Runs != 2000 || data.EventsTrimmed != 1 || data.Marks["3"] != 2000 || data.HintRuns != 0 || len(data.Recent) != 5 {
		t.Fatalf("report mixed retained and lifetime data: %s", out)
	}
	out, code = runPraxis(t, "report")
	if code != 0 || !strings.Contains(out, "Lifetime completions") || !strings.Contains(out, "retained history") ||
		!strings.Contains(out, "Older runs excluded from this breakdown: 1") {
		t.Fatalf("missing history context: %s", out)
	}
	if out, code := runPraxis(t, "stats", id); code != 0 || strings.Contains(out, "Best Edits") || !strings.Contains(out, "Best Keys: 5") {
		t.Fatalf("unexpected personal bests: %s", out)
	}
}

func TestReportCorruptProgress(t *testing.T) {
	d := t.TempDir()
	t.Setenv("XDG_DATA_HOME", d)
	if err := os.MkdirAll(filepath.Join(d, "praxis"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(d, "praxis", "progress.json"), []byte("{broken"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, code := runPraxis(t, "report")
	if code != 1 || !strings.Contains(out, "corrupt") {
		t.Fatalf("corrupt report exit %d: %s", code, out)
	}
}
