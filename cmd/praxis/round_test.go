package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/divijg19/Praxis/internal/content"
	"github.com/divijg19/Praxis/internal/stats"
)

func TestRoundDeterministicAndValid(t *testing.T) {
	freshProgress(t)
	before, err := stats.Load()
	if err != nil {
		t.Fatal(err)
	}

	out, code := runPraxis(t, "round", "dawn", "--count", "3")
	if code != 0 {
		t.Fatalf("round exit %d: %s", code, out)
	}
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("round returned %d lines: %s", len(lines), out)
	}
	want := content.RoundIDs("dawn", 3)
	for i := range want {
		if lines[i] != want[i] {
			t.Fatalf("round line %d = %q, want %q", i, lines[i], want[i])
		}
	}
	seen := map[string]bool{}
	for _, id := range lines {
		if !content.Exists(id) {
			t.Errorf("round returned unregistered id %q", id)
		}
		if seen[id] {
			t.Errorf("round returned duplicate id %q", id)
		}
		seen[id] = true
	}
	again, code := runPraxis(t, "round", "dawn", "--count", "3")
	if code != 0 || again != out {
		t.Fatalf("round is not deterministic: %q vs %q", out, again)
	}

	jsonOut, code := runPraxis(t, "round", "dawn", "--count", "3", "--json")
	if code != 0 {
		t.Fatalf("round --json exit %d: %s", code, jsonOut)
	}
	var rows []map[string]any
	if err := json.Unmarshal([]byte(jsonOut), &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 {
		t.Fatalf("round --json returned %d rows", len(rows))
	}
	for i, row := range rows {
		if len(row) != 5 {
			t.Errorf("round row %d has extra fields: %v", i, row)
		}
		for _, key := range []string{"id", "name", "layer", "tier", "goal"} {
			if _, ok := row[key].(string); !ok {
				t.Errorf("round row %d field %q = %v", i, key, row[key])
			}
		}
		for _, key := range []string{"id", "name", "layer"} {
			if row[key] == "" {
				t.Errorf("round row %d field %q is empty", i, key)
			}
		}
		if row["id"] != lines[i] {
			t.Errorf("round row %d id = %v, want %q", i, row["id"], lines[i])
		}
	}
	lower := strings.ToLower(jsonOut)
	for _, banned := range []string{`"content"`, `"result"`, `"target"`, `"keys"`, `"hints"`, `"verified"`, `"marks"`} {
		if strings.Contains(lower, banned) {
			t.Errorf("round --json leaked %s", banned)
		}
	}

	defaultOut, code := runPraxis(t, "round", "dawn")
	if code != 0 || len(strings.Split(strings.TrimRight(defaultOut, "\n"), "\n")) != 5 {
		t.Fatalf("default round must return 5 IDs: %s", defaultOut)
	}
	maxOut, code := runPraxis(t, "round", "dawn", "--count", strconv.Itoa(len(content.All())))
	if code != 0 || len(strings.Split(strings.TrimRight(maxOut, "\n"), "\n")) != len(content.All()) {
		t.Fatalf("maximum round must return every catalog ID: %s", maxOut)
	}
	longSeed := strings.Repeat("x", 128)
	if out, code := runPraxis(t, "round", longSeed, "--count", "1"); code != 0 || strings.TrimRight(out, "\n") == "" {
		t.Fatalf("128-byte seed must be accepted: %s", out)
	}

	after, err := stats.Load()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(before, after) {
		t.Fatal("round mutated progress")
	}
}

func TestRoundIgnoresCorruptProgress(t *testing.T) {
	d := t.TempDir()
	t.Setenv("XDG_DATA_HOME", d)
	if err := os.MkdirAll(filepath.Join(d, "praxis", "v0.5"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(d, "praxis", "v0.5", "progress.json"), []byte("{broken"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, code := runPraxis(t, "round", "dawn", "--count", "2")
	if code != 0 || len(strings.Split(strings.TrimRight(out, "\n"), "\n")) != 2 {
		t.Fatalf("round must not read progress: %s", out)
	}
	if _, err := os.Stat(filepath.Join(d, "praxis", "v0.5", "progress.json.corrupt")); !os.IsNotExist(err) {
		t.Error("round must not trigger corruption backup")
	}
}

func TestRoundUsageAndBounds(t *testing.T) {
	freshProgress(t)
	tooLong := strings.Repeat("x", 129)
	tooMany := strconv.Itoa(len(content.All()) + 1)
	cases := [][]string{
		{"round"},
		{"round", ""},
		{"round", "x", "--count", "0"},
		{"round", "x", "--count", tooMany},
		{"round", "x", "--count"},
		{"round", "x", "--count", "many"},
		{"round", "x", "--bogus"},
		{"round", "x", "--json", "--json"},
		{"round", tooLong},
	}
	for _, args := range cases {
		if _, code := runPraxis(t, args...); code != 1 {
			t.Errorf("round %v should exit 1, got %d", args, code)
		}
	}
}
