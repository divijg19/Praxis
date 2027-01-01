package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/divijg19/Praxis/internal/content"
	"github.com/divijg19/Praxis/internal/stats"
	"github.com/divijg19/Praxis/internal/testkit"
)

var binPath string

func TestRecoveryMessagesPreserveData(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_DATA_HOME", root)
	dir := filepath.Join(root, "praxis", "v0.5")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "progress.json")
	backup := path + ".corrupt"
	write := func(data string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("{broken")
	if out, code := runPraxis(t, "next"); code != 1 || !strings.Contains(out, "backup saved to "+backup) {
		t.Fatalf("bad JSON: %d %s", code, out)
	}
	unsupported := `{"format":99,"entries":{}}`
	write(unsupported)
	if out, code := runPraxis(t, "status"); code != 1 || !strings.Contains(out, "unsupported progress format 99") ||
		!strings.Contains(out, "no new backup saved") || strings.Contains(out, "backup saved to") {
		t.Fatalf("existing backup: %d %s", code, out)
	}
	if data, err := os.ReadFile(backup); err != nil || string(data) != "{broken" {
		t.Fatalf("original backup lost: %q, %v", data, err)
	}
	if err := os.Remove(backup); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(backup, 0o700); err != nil {
		t.Fatal(err)
	}
	if out, code := runPraxis(t, "stats"); code != 1 || strings.Contains(out, "backup saved to") || !strings.Contains(out, "already exists") {
		t.Fatalf("backup collision: %d %s", code, out)
	}
	if out, code := runPraxis(t, "reset", "--yes"); code != 1 || !strings.Contains(out, "refusing") {
		t.Fatalf("unsafe reset: %d %s", code, out)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != unsupported {
		t.Fatalf("progress lost: %q, %v", data, err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatal(err)
	}
	if out, code := runPraxis(t, "next"); code != 1 || strings.Contains(out, "reset") || strings.Contains(out, "backup") {
		t.Fatalf("unexpected recovery advice on read error: %d %s", code, out)
	}
}

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "praxis tests ")
	if err != nil {
		panic(err)
	}
	binPath = filepath.Join(dir, "praxis")
	build := exec.Command("go", "build", "-o", binPath, ".")
	build.Stderr = os.Stderr
	if err := build.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "build failed:", err)
		_ = os.RemoveAll(dir)
		os.Exit(1)
	}
	result := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(result)
}

func TestRedirectedLaunch(t *testing.T) {
	freshProgress(t)
	if out, code := runPraxis(t); code != 0 || !strings.Contains(out, "Next:") {
		t.Fatalf("redirected: %d %s", code, out)
	}
	if out, code := runPraxis(t, "play"); code != 1 || !strings.Contains(out, "requires terminal") {
		t.Fatalf("play: %d %s", code, out)
	}
	if out, code := runPraxis(t, "play", "grid_rush|quit"); code != 1 || !strings.Contains(out, "unknown challenge") {
		t.Fatalf("invalid id: %d %s", code, out)
	}
}

func runPraxis(t *testing.T, args ...string) (string, int) { return runPraxisStdin(t, "", args...) }

func runPraxisStdin(t *testing.T, stdin string, args ...string) (string, int) {
	t.Helper()
	cmd := exec.Command(binPath, args...)
	cmd.Stdin = strings.NewReader(stdin)
	out, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return string(exitErr.Stderr), exitErr.ExitCode()
		}
		t.Fatal(err)
	}
	return string(out), 0
}

func canonicalInput(t *testing.T, id string) string {
	t.Helper()
	tr, ok := testkit.TraceFor(id)
	if !ok {
		t.Fatalf("no trace for %s", id)
	}
	var keys []string
	for _, r := range tr.Keys {
		keys = append(keys, string(r))
	}
	b, err := json.Marshal(map[string]any{"keys": keys})
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestCatalogOutputStable(t *testing.T) {
	out, code := runPraxis(t, "catalog")
	if code != 0 {
		t.Fatalf("exit code %d", code)
	}
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	all := content.All()
	if len(lines) != len(all) {
		t.Fatalf("got %d names, want %d", len(lines), len(all))
	}
	for i, c := range all {
		if lines[i] != c.Name {
			t.Errorf("line[%d] = %q, want %q", i, lines[i], c.Name)
		}
	}
}

func TestCatalogFlags(t *testing.T) {
	ids, code := runPraxis(t, "catalog", "--ids")
	if code != 0 {
		t.Fatalf("exit code %d", code)
	}
	if len(strings.Split(strings.TrimRight(ids, "\n"), "\n")) != len(content.All()) {
		t.Fatal("catalog --ids count mismatch")
	}
	core, code := runPraxis(t, "catalog", "--core")
	if code != 0 {
		t.Fatalf("exit code %d", code)
	}
	if len(strings.Split(strings.TrimRight(core, "\n"), "\n")) != len(content.CoreTutorialIDs()) {
		t.Fatal("catalog --core count mismatch")
	}
}

func TestCatalogJSONHasNoSpoilers(t *testing.T) {
	out, code := runPraxis(t, "catalog", "--json")
	if code != 0 {
		t.Fatalf("exit code %d", code)
	}
	for _, banned := range []string{`"content"`, `"result"`, `"target"`, `"keys"`, `"hints"`, `"start_row"`} {
		if strings.Contains(out, banned) {
			t.Errorf("catalog --json leaked %s", banned)
		}
	}
}

func TestCatalogProgress(t *testing.T) {
	freshProgress(t)
	if err := stats.Mutate(func(p *stats.Progress) error {
		stats.StartInteractive(p, "grid_rush")
		if _, _, err := stats.Complete(p, stats.Event{ID: "grid_rush", Keys: 7, Par: 7, Verified: true}); err != nil {
			return err
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	out, code := runPraxis(t, "catalog", "--progress")
	var rows []struct {
		ID        string
		Completed bool
	}
	ids := content.IDs()
	if code != 0 || json.Unmarshal([]byte(out), &rows) != nil || len(rows) != len(ids) || strings.Contains(out, "private") {
		t.Fatalf("bad catalog progress: %s", out)
	}
	for i, r := range rows {
		if r.ID != ids[i] || r.Completed != (r.ID == "grid_rush") {
			t.Fatalf("incorrect entry %d: %+v", i, r)
		}
	}
	if plain, code := runPraxis(t, "catalog", "--json"); code != 0 || strings.Contains(plain, `"completed"`) {
		t.Fatal("metadata-only catalog exposed completion state")
	}
}

func TestReset(t *testing.T) {
	d := t.TempDir()
	t.Setenv("XDG_DATA_HOME", d)
	out, code := runPraxis(t, "reset", "--yes")
	if code != 0 || !strings.Contains(out, "reset") {
		t.Errorf("reset output %q code %d", out, code)
	}
}

func freshProgress(t *testing.T) {
	t.Helper()
	d := t.TempDir()
	t.Setenv("XDG_DATA_HOME", d)
	if err := os.MkdirAll(filepath.Join(d, "praxis", "v0.5"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(d, "praxis", "v0.5", "progress.json"), []byte(`{"format":2,"entries":{}}`), 0o644); err != nil {
		t.Fatal(err)
	}
}
