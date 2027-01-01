package verify

import (
	"strings"
	"testing"

	"github.com/divijg19/Praxis/internal/content"
	"github.com/divijg19/Praxis/internal/testkit"
)

func TestSinglePassReplayBoundaries(t *testing.T) {
	for _, tc := range []struct {
		id   string
		keys []string
		want int
	}{
		{"grid_rush", []string{"<Down>", "6", "<Right>", "h"}, 3},
		{"delete_character_hunter", []string{"3", "l", "x", "u"}, 3},
		{"grid_rush", strings.Split(strings.Repeat("lh", 4996)+"jllllllh", ""), 9999},
		{"grid_rush", strings.Split(strings.Repeat("lh", 5000), ""), 0},
		{"grid_rush", strings.Split(strings.Repeat("l", 10001), ""), 0},
	} {
		result, err := Run(tc.id, Input{Keys: tc.keys})
		if err != nil || result.Keys != tc.want || result.Verified != (tc.want > 0) {
			t.Errorf("%s (%d keys): want prefix %d, got %+v, %v", tc.id, len(tc.keys), tc.want, result, err)
		}
	}
}

func TestCanonicalTracesVerifyInCleanNeovim(t *testing.T) {
	for _, id := range content.IDs() {
		tr, ok := testkit.TraceFor(id)
		if !ok {
			t.Fatalf("missing trace for %s", id)
		}
		var keys []string
		for _, r := range tr.Keys {
			keys = append(keys, string(r))
		}
		result, err := Run(id, Input{Keys: keys})
		if err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		total := 0
		for _, a := range result.Actions {
			if a.Key == "Other" || a.Count < 1 || a.Cost < a.Count {
				t.Errorf("%s: unrecognized canonical action %+v", id, a)
			}
			total += a.Cost
		}
		if total != result.Keys {
			t.Errorf("%s: %d action keys, verified %d", id, total, result.Keys)
		}
		if !result.Verified {
			t.Errorf("%s: canonical trace did not verify: %s", id, result.Reason)
		} else if result.Keys != content.ParFor(id) || result.Keys != result.Par {
			t.Errorf("%s: first verified prefix %d, par %d", id, result.Keys, result.Par)
		}
	}
}

func TestChangeRequiresNormalMode(t *testing.T) {
	keys := []string{"c", "i", "w", "b", "a", "r"}
	incomplete, err := Run("change_word_hunter", Input{Keys: keys})
	if err != nil || incomplete.Verified {
		t.Fatalf("unfinished change: %+v, %v", incomplete, err)
	}
	finished, err := Run("change_word_hunter", Input{Keys: append(keys, "<Esc>", "l")})
	if err != nil || !finished.Verified || finished.Keys != len(keys)+1 {
		t.Fatalf("finished change: %+v, %v", finished, err)
	}
}

func TestTaintedInputIsRejected(t *testing.T) {
	result, err := Run("grid_rush", Input{Keys: []string{"j"}, Tainted: true})
	if err != nil {
		t.Fatal(err)
	}
	if result.Verified {
		t.Fatal("tainted input verified")
	}
}

func TestRejectsExCommandKeys(t *testing.T) {
	result, err := Run("grid_rush", Input{Keys: []string{":"}})
	if err != nil {
		t.Fatal(err)
	}
	if result.Verified || result.Reason != "invalid key in log" {
		t.Fatalf("ex-command key was not rejected: %+v", result)
	}
}

func TestFirstRowIsPlayable(t *testing.T) {
	r, err := Run("find_hunter", Input{Keys: []string{"f", "z"}})
	if err != nil || !r.Verified {
		t.Fatal(r, err)
	}
}

func TestReportsMatchedPrefixLength(t *testing.T) {
	tr, _ := testkit.TraceFor("grid_rush")
	var keys []string
	for _, r := range tr.Keys {
		keys = append(keys, string(r))
	}
	keys = append(keys, "j") // extra key after the goal
	result, err := Run("grid_rush", Input{Keys: keys})
	if err != nil {
		t.Fatal(err)
	}
	if !result.Verified || result.Keys != len(tr.Keys) {
		t.Fatalf("matched keys = %d, want %d: %+v", result.Keys, len(tr.Keys), result)
	}
}

func TestRejectsAssembledTermcode(t *testing.T) {
	// "<Char-58>" is ":" when termcodes are expanded; assembled from single
	// printable keys it must still be rejected.
	keys := []string{"<", "C", "h", "a", "r", "-", "5", "8", ">", "q", "a", "!", "<CR>"}
	result, err := Run("grid_rush", Input{Keys: keys})
	if err != nil {
		t.Fatal(err)
	}
	if result.Verified || result.Reason != "invalid key in log" {
		t.Fatalf("assembled termcode was not rejected: %+v", result)
	}
}

func TestRejectsExModeEntry(t *testing.T) {
	keys := []string{"g", "Q", "!", "e", "c", "h", "o", "<CR>"}
	result, err := Run("grid_rush", Input{Keys: keys})
	if err != nil {
		t.Fatal(err)
	}
	if result.Verified || result.Reason != "invalid key in log" {
		t.Fatalf("Ex-mode entry was not rejected: %+v", result)
	}
}

func TestStartPositionIsNotGoal(t *testing.T) {
	result, err := Run("repeat_hunter", Input{Keys: []string{"h"}})
	if err != nil {
		t.Fatal(err)
	}
	if result.Verified {
		t.Fatal("a no-op key verified a challenge already solved at its start")
	}
}

func TestReportsShortestPrefix(t *testing.T) {
	tr, _ := testkit.TraceFor("grid_rush")
	var keys []string
	for _, r := range tr.Keys {
		keys = append(keys, string(r))
	}
	keys = append(keys, "\x1b") // harmless trailing key
	result, err := Run("grid_rush", Input{Keys: keys})
	if err != nil {
		t.Fatal(err)
	}
	if !result.Verified || result.Keys != len(tr.Keys) {
		t.Fatalf("matched keys = %d, want %d: %+v", result.Keys, len(tr.Keys), result)
	}
}
