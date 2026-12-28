package content

import (
	"os"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/divijg19/Praxis/internal/challenge"
)

// H1: every Tutorial teaches exactly the primitive its metadata claims.
// The curriculum is the executable specification: metadata, instruction, replay,
// tests, and docs must all agree. Tutorials each teach one primitive,
// so its Concept must appear in the instruction line. Topic labels (utf8,
// hjkl) are whitelisted because they describe a family, not a literal key.
func TestConceptInstructionAgreement(t *testing.T) {
	whitelist := map[string]bool{"utf8": true, "hjkl": true}
	for _, c := range All() {
		if c.Layer != "Tutorial" {
			continue
		}
		m, ok := metadataFor(c.ID)
		if !ok {
			continue
		}
		if whitelist[m.Concept] {
			continue
		}
		if len(c.Content) == 0 {
			t.Errorf("challenge %q has no instruction line", c.ID)
			continue
		}
		if !strings.Contains(c.Content[0], m.Concept) {
			t.Errorf("challenge %q: instruction %q does not teach its Concept %q", c.ID, c.Content[0], m.Concept)
		}
	}
}

// H2: replay must derive its ID set from the CLI catalog rather than a
// hand-maintained list. Replay executes canonical keystroke solutions.
func TestReplayCoverage(t *testing.T) {
	data, err := os.ReadFile("../../tools/replay/replay.lua")
	if err != nil {
		t.Fatalf("cannot read replay.lua: %v", err)
	}
	raw := string(data)
	if !strings.Contains(raw, `"catalog", "--ids"`) {
		t.Fatal("replay.lua does not derive challenge IDs from praxis catalog --ids")
	}
	if strings.Contains(raw, "local all_ids = {") {
		t.Fatal("replay.lua still contains a hand-maintained all_ids table")
	}
}

// H2b: the learner journey harness completes the full curriculum and asserts
// "So far: N challenges completed." where N is derived from `praxis stats`.
// Guard that dynamic derivation so a future edit cannot silently restore a
// stale literal count when the curriculum grows or shrinks.
func TestJourneyCoverage(t *testing.T) {
	data, err := os.ReadFile("../../tools/journey/journey.lua")
	if err != nil {
		t.Fatalf("cannot read journey.lua: %v", err)
	}
	raw := string(data)

	// The harness derives its completion count from `praxis stats`, so there is
	// no literal count to compare. Guard that dynamic path instead.
	if !strings.Contains(raw, `Challenges Completed: (%d+)/(%d+)`) {
		t.Fatal("journey.lua does not derive its completion count from praxis stats")
	}
	if !strings.Contains(raw, `So far: " .. completed_total .. " challenges completed%.`) {
		t.Fatal("journey.lua completion assertion is not derived from praxis stats")
	}
	if !strings.Contains(raw, `"catalog", "--core"`) {
		t.Fatal("journey.lua does not derive Core IDs from praxis catalog --core")
	}
}

// H3: single owner for the verify/result/target shape invariant.
func TestVerifyResultTargetInvariant(t *testing.T) {
	for _, c := range All() {
		switch c.Verify {
		case "cursor":
			if c.Target == "" {
				t.Errorf("cursor challenge %q has empty Target", c.ID)
			}
			if len(c.Result) > 0 {
				t.Errorf("cursor challenge %q has unexpected Result", c.ID)
			}
		case "buffer", "composite":
			if c.Target != "" {
				t.Errorf("buffer-like challenge %q has non-empty Target: %q", c.ID, c.Target)
			}
			if len(c.Result) == 0 {
				t.Errorf("buffer-like challenge %q has empty Result", c.ID)
			}
		}
	}
}

// H4: a challenge name must match its identity. The "Unnamed Register Hunter"
// regression showed names can drift from their lesson; the name must contain a
// recognizable form of the challenge's human-readable purpose, not the bare ID.
func TestChallengeNameNotBareID(t *testing.T) {
	for _, c := range All() {
		if c.Name == "" {
			t.Errorf("challenge %q has empty name", c.ID)
			continue
		}
		// Names like "Find + Delete Word" legitimately differ from the ID;
		// the guard is only against placeholder/empty-looking names.
		if strings.Contains(strings.ToLower(c.Name), "unnamed") ||
			strings.EqualFold(c.Name, c.ID) {
			t.Errorf("challenge %q has a placeholder or ID-like name %q", c.ID, c.Name)
		}
	}
}

// H6: Core is finite and mandatory, not a frozen numeric count. Counts are
// outcomes; the invariants are that every Core id exists, is a Tutorial, and
// teaches a distinct concept.
func TestCoreTutorialInvariants(t *testing.T) {
	ids := CoreTutorialIDs()
	if len(ids) == 0 {
		t.Fatal("Core Tutorial is empty")
	}
	byID := make(map[string]challenge.Challenge, len(All()))
	for _, c := range All() {
		byID[c.ID] = c
	}
	concepts := make(map[string]string, len(ids))
	for _, id := range ids {
		c, ok := byID[id]
		if !ok {
			t.Errorf("Core id %q is not in the catalog", id)
			continue
		}
		if c.Layer != "Tutorial" {
			t.Errorf("Core challenge %q has Layer=%q, must be Tutorial", id, c.Layer)
		}
		m, ok := metadataFor(id)
		if !ok {
			t.Errorf("Core challenge %q has no curriculum metadata", id)
			continue
		}
		if other, duplicate := concepts[m.Concept]; duplicate {
			t.Errorf("Core challenges %q and %q share concept %q", id, other, m.Concept)
		}
		concepts[m.Concept] = id
	}
	if !isCoreTutorial("delete_inner_word_hunter") {
		t.Error("diw must be Core: Training and Trial compose it")
	}
}

// H6b: account for each operation in the authored solution, including
// supporting motions. This inventory never constrains learner solutions.
func TestCompositePrerequisitesCovered(t *testing.T) {
	steps := map[string][]string{
		"find_diw_combo":        {"f", "diw"},
		"find_daw_combo":        {"f", "daw"},
		"find_di_paren_combo":   {"f", "di("},
		"find_ca_quote_combo":   {"f", `ca"`},
		"find_ciw_combo":        {"f", "ciw"},
		"dw_dot_combo":          {"dw", "."},
		"ciw_dot_combo":         {"ciw", "w", "."},
		"yank_paste_combo":      {"yy", "j", "p"},
		"dd_paste_combo":        {"j", "dd", "p"},
		"dd_paste_before_combo": {"j", "dd", "P"},
		"trial_find_delete":     {"f", "diw"},
		"trial_find_change":     {`ci"`},
		"trial_dot_repeat":      {"dw", ".", "."},
		"trial_delete_choice":   {"w", "daw"},
		"trial_repeat_choice":   {"$", "ciw", "j", "$", ".", "j", "$", "."},
	}
	tutorialFor := map[string]string{}
	for _, c := range All() {
		if c.Layer == challenge.LayerTutorial {
			concept := curriculum[c.ID].Concept
			// A trailing period in prose is not a lesson on dot repeat.
			if concept == "." || concept == "P" {
				if len(c.Content) == 0 || !slices.Contains(strings.Fields(c.Content[0]), concept) {
					t.Errorf("%s must name the %q command explicitly", c.ID, concept)
				}
			}
			tutorialFor[concept] = c.ID
		}
	}
	// These two commands are taught alongside the primary register concept.
	for op, id := range map[string]string{"p": "yank_line_hunter", "$": "word_register_hunter"} {
		lesson := byID[id]
		if lesson.Layer != challenge.LayerTutorial || len(lesson.Content) == 0 ||
			!slices.Contains(strings.Fields(lesson.Content[0]), op) {
			t.Errorf("%s must teach and demonstrate %q", id, op)
		}
		tutorialFor[op] = id
	}
	for _, c := range All() {
		if c.Layer == challenge.LayerTutorial {
			continue
		}
		ops, ok := steps[c.ID]
		if !ok {
			t.Errorf("%s has no composition inventory", c.ID)
			continue
		}
		delete(steps, c.ID)
		if c.Layer == challenge.LayerTraining && len(ops) < 2 {
			t.Errorf("%s must compose at least two operations", c.ID)
		}
		for _, concept := range strings.Split(curriculum[c.ID].Concept, "/") {
			if tutorialFor[concept] == "" {
				t.Errorf("%s requires untaught concept %q", c.ID, concept)
			}
			if c.Layer == challenge.LayerTraining && !slices.Contains(ops, concept) {
				t.Errorf("%s does not practice its declared concept %q", c.ID, concept)
			}
		}
		for _, op := range ops {
			if tutorialFor[op] == "" {
				t.Errorf("%s requires untaught operation %q", c.ID, op)
			} else if tr, ok := TraceFor(tutorialFor[op]); !ok || !strings.Contains(tr.Keys, op) {
				t.Errorf("%s: no Tutorial trace demonstrates %q", c.ID, op)
			}
		}
		tr, ok := TraceFor(c.ID)
		if !ok || !matchesOperations(tr.Keys, ops) {
			t.Errorf("%s: trace disagrees with declared operations %q", c.ID, ops)
		}
	}
	for id := range steps {
		t.Errorf("stale composition inventory for %s", id)
	}
}

// Match only the operand forms used by the catalog: a find takes one
// character, and a change takes replacement text terminated by Escape.
func matchesOperations(keys string, ops []string) bool {
	for _, op := range ops {
		var ok bool
		keys, ok = strings.CutPrefix(keys, op)
		if !ok {
			return false
		}
		switch op {
		case "f":
			_, size := utf8.DecodeRuneInString(keys)
			if size == 0 {
				return false
			}
			keys = keys[size:]
		case "ciw", `ci"`, `ca"`:
			_, keys, ok = strings.Cut(keys, "\x1b")
			if !ok {
				return false
			}
		}
	}
	return keys == ""
}

func TestCompositionInventoryRejectsDrift(t *testing.T) {
	for _, tc := range []struct {
		keys string
		ops  []string
	}{
		{"dw.", []string{"dw"}},
		{"jddP", []string{"j", "dd", "p"}},
		{"f", []string{"f"}},
		{"ciwhello", []string{"ciw"}},
		{"ciwhello\x1bw.", []string{"ciw", "."}},
	} {
		if matchesOperations(tc.keys, tc.ops) {
			t.Errorf("accepted %q as %q", tc.keys, tc.ops)
		}
	}
}

// H7: Trial instructions must not prescribe specific keystrokes.
func TestTrialInstructionDoesNotPrescribe(t *testing.T) {
	prescriptiveTerms := []string{
		"use ", "Use ", "press ", "Press ", "type ", "Type ",
		"then ", "hit ", "Hit ",
		"expected text", "expected result",
	}
	for _, c := range All() {
		if c.Layer != "Trial" {
			continue
		}
		if len(c.Content) == 0 {
			continue
		}
		stringsToCheck := []string{c.Content[0]}
		for _, h := range c.Hints {
			stringsToCheck = append(stringsToCheck, h.Text)
		}
		for _, text := range stringsToCheck {
			for _, term := range prescriptiveTerms {
				if strings.Contains(text, term) {
					t.Errorf("Trial %q text %q contains prescriptive term %q; Trials must not prescribe keystrokes", c.ID, text, term)
				}
			}
		}
	}
}

// H5: every instruction line ends with a period, enforcing one editorial
// voice. Trial challenges use imperative goal statements ("Remove the third
// word.") which also end with a period, so the rule is uniform across layers.
func TestInstructionLineTerminates(t *testing.T) {
	for _, c := range All() {
		if len(c.Content) == 0 {
			continue
		}
		line := c.Content[0]
		if !strings.HasSuffix(line, ".") {
			t.Errorf("challenge %q instruction %q does not end with a period", c.ID, line)
		}
	}
}

// H8: Training instructions must follow the consistent "Use X to Y" pattern
// that frames the challenge as fluency practice, not concept teaching.
func TestTrainingInstructionConsistent(t *testing.T) {
	for _, c := range All() {
		if c.Layer != "Training" {
			continue
		}
		if len(c.Content) == 0 {
			continue
		}
		line := c.Content[0]
		if !strings.HasPrefix(line, "Use ") {
			t.Errorf("Training %q instruction %q does not start with 'Use '; Training should prescribe the technique for fluency practice", c.ID, line)
		}
	}
}
