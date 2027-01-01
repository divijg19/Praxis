package content

import (
	"slices"
	"strings"
	"testing"
)

func TestCoreConceptCoverage(t *testing.T) {
	seen := make(map[string]bool)
	for _, c := range All() {
		meta, ok := curriculum[c.ID]
		if !ok {
			t.Errorf("challenge %q missing from curriculum map", c.ID)
			continue
		}
		seen[meta.Concept] = true
	}

	families := []struct {
		name   string
		values []string
	}{
		{"fFtT", []string{"f", "F", "t", "T"}},
		{"wWeEeBb", []string{"w", "W", "e", "E", "b", "B"}},
		{"registers", []string{"\"a", "\"A", "\"ap"}},
	}
	for _, f := range families {
		var found bool
		for _, v := range f.values {
			if seen[v] {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("no challenge teaches a %q family concept (values: %v)", f.name, f.values)
		}
	}

	for _, concept := range []string{"dd", "dw", "diw", "daw", "ciw", "yy"} {
		if !seen[concept] {
			t.Errorf("core concept %q is not taught by any challenge", concept)
		}
	}
}

func TestNoDuplicateChallengeContent(t *testing.T) {
	seen := map[string]string{}
	for _, c := range All() {
		key := strings.Join(c.Content, "\n") + "\x00" + strings.Join(c.Result, "\n") + "\x00" + c.Target
		if first := seen[key]; first != "" {
			t.Errorf("same task %s and %s", first, c.ID)
		}
		seen[key] = c.ID
	}
}

func TestCurriculumMapComplete(t *testing.T) {
	if len(curriculum) != len(All()) {
		t.Errorf("curriculum map has %d entries, expected %d", len(curriculum), len(All()))
	}

	for _, c := range All() {
		meta, ok := curriculum[c.ID]
		if !ok {
			t.Errorf("challenge %q missing from curriculum map", c.ID)
			continue
		}
		if meta.Concept == "" {
			t.Errorf("challenge %q has empty curriculum concept", c.ID)
		}
	}

	for id := range curriculum {
		var found bool
		for _, c := range All() {
			if c.ID == id {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("curriculum map has unknown challenge %q", id)
		}
	}
}

func TestTrialIntegrity(t *testing.T) {
	for _, c := range All() {
		m, ok := metadataFor(c.ID)
		if !ok {
			t.Errorf("challenge %q missing from curriculum", c.ID)
			continue
		}

		switch c.Layer {
		case "Trial":
			if len(m.DerivedFrom) == 0 {
				t.Errorf("Trial %q: empty DerivedFrom", c.ID)
			}
			for i, dep := range m.DerivedFrom {
				if LayerFor(dep) != "Training" {
					t.Errorf("Trial %q: %q must identify a Training challenge", c.ID, dep)
				}
				if slices.Contains(m.DerivedFrom[:i], dep) {
					t.Errorf("Trial %q: duplicate prerequisite %q", c.ID, dep)
				}
			}
		default:
			if len(m.DerivedFrom) != 0 {
				t.Errorf("non-Trial %q (layer=%q): unexpected DerivedFrom %v", c.ID, c.Layer, m.DerivedFrom)
			}
		}
	}
}

func equalStringSet(a, b []string) bool {
	sorted, other := slices.Clone(a), slices.Clone(b)
	slices.Sort(sorted)
	slices.Sort(other)
	return slices.Equal(sorted, other)
}

func TestDerivedFromAcyclic(t *testing.T) {
	adj := make(map[string][]string)
	for _, c := range All() {
		m, ok := metadataFor(c.ID)
		if !ok {
			continue
		}
		if len(m.DerivedFrom) > 0 {
			adj[c.ID] = m.DerivedFrom
		}
	}

	white := make(map[string]bool)
	gray := make(map[string]bool)
	black := make(map[string]bool)

	for id := range adj {
		white[id] = true
	}

	var dfs func(id string) bool
	dfs = func(id string) bool {
		delete(white, id)
		gray[id] = true

		for _, dep := range adj[id] {
			if gray[dep] {
				return true
			}
			if white[dep] {
				if dfs(dep) {
					return true
				}
			}
		}

		delete(gray, id)
		black[id] = true
		return false
	}

	for id := range adj {
		if white[id] {
			if dfs(id) {
				t.Errorf("DerivedFrom cycle detected involving %q", id)
			}
		}
	}
}

func TestCurriculumReachable(t *testing.T) {
	if err := ValidateAll(); err != nil {
		t.Fatal(err)
	}
	if len(IDs()) != 61 || len(CoreTutorialIDs()) != 11 {
		t.Fatal("unexpected curriculum size")
	}
}

func TestTrialFixturesDistinct(t *testing.T) {
	for _, trial := range All() {
		if trial.Layer != "Trial" {
			continue
		}
		for _, other := range All() {
			if other.ID == trial.ID || len(other.Result) == 0 {
				continue
			}
			if slices.Equal(trial.Content, other.Content) && slices.Equal(trial.Result, other.Result) {
				t.Errorf("%s repeats the same transformation as %s", trial.ID, other.ID)
			}
		}
	}
}

func TestTrialObjectivesDistinct(t *testing.T) {
	type trialMeta struct {
		id   string
		meta Metadata
	}
	var trials []trialMeta
	for _, c := range All() {
		m, ok := metadataFor(c.ID)
		if !ok {
			continue
		}
		if c.Layer == "Trial" {
			trials = append(trials, trialMeta{c.ID, m})
		}
	}

	for i := 0; i < len(trials); i++ {
		for j := i + 1; j < len(trials); j++ {
			a, b := trials[i], trials[j]
			if equalStringSet(a.meta.DerivedFrom, b.meta.DerivedFrom) &&
				a.meta.Concept == b.meta.Concept &&
				a.meta.Context == b.meta.Context {
				t.Errorf("Trials %q and %q have identical DerivedFrom, Concept, and Context:\n  DerivedFrom: %v\n  Concept: %q\n  Context: %q",
					a.id, b.id, a.meta.DerivedFrom, a.meta.Concept, a.meta.Context)
			}
		}
	}
}

func TestTutorialTiersAssigned(t *testing.T) {
	var core, optional int
	for _, c := range All() {
		if c.Layer != "Tutorial" {
			if Tier(c.ID) != "" {
				t.Errorf("non-Tutorial %q has a Tutorial tier %q", c.ID, Tier(c.ID))
			}
			continue
		}
		switch Tier(c.ID) {
		case "core":
			core++
		case "optional":
			optional++
		default:
			t.Errorf("Tutorial %q has no Tier assigned", c.ID)
		}
	}
	// Core is finite and non-empty; its size is an outcome, not a design goal.
	if core == 0 {
		t.Error("Core Tutorial has no challenges")
	}
	if optional < core {
		t.Errorf("Optional Tutorial count %d should be at least the Core count %d", optional, core)
	}
}

func TestCoreTutorialSetConsistent(t *testing.T) {
	ids := CoreTutorialIDs()
	if len(ids) == 0 {
		t.Fatal("Core Tutorial set is empty")
	}
	var ordered []string
	for _, task := range All() {
		if Tier(task.ID) == "core" {
			ordered = append(ordered, task.ID)
		}
	}
	if !slices.Equal(ids, ordered) || len(ids) != len(coreTutorials) {
		t.Fatalf("core sequence %v, want teaching order %v", ids, ordered)
	}
	for _, id := range ids {
		if !isCoreTutorial(id) {
			t.Errorf("CoreTutorialIDs contains %q but isCoreTutorial disagrees", id)
		}
		if _, ok := metadataFor(id); !ok {
			t.Errorf("Core Tutorial %q has no metadata", id)
		}
		if Tier(id) != "core" {
			t.Errorf("Core Tutorial %q is not marked Tier=core", id)
		}
	}
}
