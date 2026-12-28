package content

import (
	"slices"
	"testing"
)

var stableChallengeIDs = []string{
	"grid_rush",
	"find_hunter",
	"word_hunter",
	"line_hunter",
	"paren_hunter",
	"sentence_hunter",
	"slash_hunter",
	"question_hunter",
	"repeat_hunter",
	"inner_paren_hunter",
	"around_paren_hunter",
	"inner_quote_hunter",
	"around_quote_hunter",
	"paragraph_hunter",
	"delete_character_hunter",
	"replace_character_hunter",
	"toggle_case_hunter",
	"delete_word_hunter",
	"change_word_hunter",
	"utf8_cursor_hunter",
	"delete_line_hunter",
	"delete_to_end_hunter",
	"delete_inner_word_hunter",
	"delete_around_word_hunter",
	"delete_inner_paren_hunter",
	"delete_around_paren_hunter",
	"delete_inner_quote_hunter",
	"delete_around_quote_hunter",
	"change_inner_paren_hunter",
	"change_inner_quote_hunter",
	"yank_line_hunter",
	"word_register_hunter",
	"register_replace_hunter",
	"find_diw_combo",
	"find_daw_combo",
	"find_di_paren_combo",
	"find_ca_quote_combo",
	"find_ciw_combo",
	"dw_dot_combo",
	"ciw_dot_combo",
	"yank_paste_combo",
	"dd_paste_combo",
	"dd_paste_before_combo",
	"trial_find_delete",
	"trial_find_change",
	"trial_dot_repeat",
	"trial_delete_choice",
	"trial_repeat_choice",
	"repeat_change_hunter",
	"put_before_hunter",
	"change_around_quote_hunter",
}

func TestUniqueChallengeIDs(t *testing.T) {
	seen := make(map[string]bool)
	for _, c := range All() {
		if seen[c.ID] {
			t.Errorf("duplicate ID: %s", c.ID)
		}
		seen[c.ID] = true
	}
}

func TestInstructionLinePresent(t *testing.T) {
	for _, c := range All() {
		if len(c.Content) == 0 || c.Content[0] == "" {
			t.Errorf("challenge %s has empty or missing instruction line", c.ID)
		}
	}
}

func TestChallengeIDsStable(t *testing.T) {
	got := make([]string, len(All()))
	for i, c := range All() {
		got[i] = c.ID
	}
	if len(got) != len(stableChallengeIDs) {
		t.Fatalf("got %d challenges, want %d", len(got), len(stableChallengeIDs))
	}
	for i, id := range got {
		if id != stableChallengeIDs[i] {
			t.Errorf("challenge[%d] = %q, want %q", i, id, stableChallengeIDs[i])
		}
	}
}

func TestChallengeNamesUnique(t *testing.T) {
	seen := make(map[string]bool)
	for _, c := range All() {
		if seen[c.Name] {
			t.Errorf("duplicate challenge name %q", c.Name)
		}
		seen[c.Name] = true
	}
}

func TestBufferChallengeLayout(t *testing.T) {
	for _, c := range All() {
		if c.Verify != "buffer" && c.Verify != "composite" {
			continue
		}
		if len(c.Content) < 3 {
			t.Errorf("buffer-like challenge %s has fewer than 3 content lines", c.ID)
			continue
		}
		if c.Content[1] != "" {
			t.Errorf("buffer-like challenge %s content[1] is not blank", c.ID)
		}
		if len(c.Result) > 0 && c.Result[0] != c.Content[0] {
			t.Errorf("buffer-like challenge %s result[0] != content[0]", c.ID)
		}
	}
}

func TestAllChallengesHaveLayer(t *testing.T) {
	for _, c := range All() {
		if c.Layer == "" {
			t.Errorf("challenge %s has empty Layer", c.ID)
		}
	}
}

func TestRoundIDs(t *testing.T) {
	all := IDs()
	full := RoundIDs("round-seed", len(all)+10)
	if len(full) != len(all) {
		t.Fatalf("RoundIDs length = %d, want %d", len(full), len(all))
	}
	if !slices.Equal(RoundIDs("round-seed", 5), full[:5]) {
		t.Error("a short round must be a prefix of the full seeded ordering")
	}
	if !slices.Equal(RoundIDs("round-seed", 5), RoundIDs("round-seed", 5)) {
		t.Error("the same seed must produce the same round")
	}
	if slices.Equal(RoundIDs("round-seed", 5), RoundIDs("other-seed", 5)) {
		t.Error("different seeds must produce different rounds")
	}
	registered := make(map[string]bool, len(all))
	for _, id := range all {
		registered[id] = true
	}
	seen := make(map[string]bool, len(full))
	for _, id := range full {
		if !registered[id] {
			t.Errorf("round contains unregistered id %q", id)
		}
		if seen[id] {
			t.Errorf("round contains duplicate id %q", id)
		}
		seen[id] = true
	}
	if got := RoundIDs("round-seed", 0); len(got) != 0 {
		t.Errorf("count 0 = %v, want empty", got)
	}
	// The seeded view must not mutate the canonical catalog order.
	if !slices.Equal(IDs(), all) {
		t.Error("RoundIDs mutated the canonical catalog order")
	}
}

func TestLayerFor(t *testing.T) {
	for _, c := range All() {
		if got := LayerFor(c.ID); got != c.Layer {
			t.Errorf("LayerFor(%s) = %q, want %q", c.ID, got, c.Layer)
		}
	}
	if got := LayerFor("does_not_exist"); got != "" {
		t.Errorf("LayerFor(unknown) = %q, want empty", got)
	}
}

func TestLayerValidValues(t *testing.T) {
	allowed := map[string]bool{
		"Tutorial": true,
		"Training": true,
		"Trial":    true,
	}
	for _, c := range All() {
		if !allowed[c.Layer] {
			t.Errorf("challenge %s has invalid Layer %q", c.ID, c.Layer)
		}
	}
}

// Layers must be populated; exact counts are curriculum policy, not a test
// invariant. This keeps content evolution from being blocked by arithmetic.
func TestCurriculumLayersPopulated(t *testing.T) {
	valid := map[string]bool{
		"Tutorial": true, "Training": true, "Trial": true,
	}
	counts := map[string]int{}
	for _, c := range All() {
		if !valid[c.Layer] {
			t.Errorf("challenge %s has invalid layer %q", c.ID, c.Layer)
			continue
		}
		counts[c.Layer]++
	}
	for _, layer := range []string{"Tutorial", "Training", "Trial"} {
		if counts[layer] == 0 {
			t.Errorf("no challenges in layer %s", layer)
		}
	}
}

func TestContentResultLineCountReasonable(t *testing.T) {
	for _, c := range All() {
		if c.Verify != "buffer" && c.Verify != "composite" {
			continue
		}
		n := len(c.Result)
		m := len(c.Content)
		if n < m-1 || n > m+1 {
			t.Errorf("buffer-like challenge %s: Result has %d lines, Content has %d (reasonable range: %d to %d)",
				c.ID, n, m, m-1, m+1)
		}
	}
}
