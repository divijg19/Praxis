package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/divijg19/Praxis/internal/content"
	"github.com/divijg19/Praxis/internal/stats"
)

var binPath string

func TestMain(m *testing.M) {
	binPath = filepath.Join(os.TempDir(), "praxis_test")
	build := exec.Command("go", "build", "-o", binPath, ".")
	build.Stderr = os.Stderr
	if err := build.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "build failed:", err)
		os.Exit(1)
	}
	os.Exit(m.Run())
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
	tr, ok := content.TraceFor(id)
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

func TestDescribeFields(t *testing.T) {
	out, code := runPraxis(t, "describe", "grid_rush")
	if code != 0 {
		t.Fatalf("exit code %d", code)
	}
	var d struct {
		StartRow int `json:"start_row"`
		Par      int `json:"par"`
	}
	if err := json.Unmarshal([]byte(out), &d); err != nil {
		t.Fatal(err)
	}
	if d.StartRow < 1 || d.Par < 1 {
		t.Errorf("describe fields = %+v", d)
	}
}

func TestTraceGate(t *testing.T) {
	if _, code := runPraxis(t, "trace", "grid_rush"); code != 1 {
		t.Error("trace must be dev-gated")
	}
	t.Setenv("PRAXIS_DEV", "1")
	out, code := runPraxis(t, "trace", "grid_rush")
	if code != 0 {
		t.Fatalf("exit code %d: %s", code, out)
	}
	var tr struct {
		Keys string `json:"keys"`
	}
	if err := json.Unmarshal([]byte(out), &tr); err != nil || tr.Keys == "" {
		t.Errorf("bad trace %q: %v", out, err)
	}
	if _, code := runPraxis(t, "trace", "does_not_exist"); code != 1 {
		t.Error("unknown id must exit 1")
	}
}

func TestStartAndComplete(t *testing.T) {
	freshProgress(t)
	if _, code := runPraxis(t, "start", "grid_rush"); code != 0 {
		t.Fatalf("start exit %d", code)
	}
	out, code := runPraxisStdin(t, canonicalInput(t, "grid_rush"), "complete", "grid_rush")
	if code != 0 {
		t.Fatalf("complete exit %d: %s", code, out)
	}
	var verdict struct {
		Verified    bool `json:"verified"`
		Marks       int  `json:"marks"`
		Completions int  `json:"completions"`
	}
	if err := json.Unmarshal([]byte(out), &verdict); err != nil {
		t.Fatal(err)
	}
	if !verdict.Verified || verdict.Marks < 1 || verdict.Completions != 1 {
		t.Errorf("bad verdict: %+v", verdict)
	}
}

func TestTaintedCompletionRejected(t *testing.T) {
	freshProgress(t)
	input := `{"keys":["j"],"tainted":true}`
	out, code := runPraxisStdin(t, input, "complete", "grid_rush")
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	if !strings.Contains(out, `"verified":false`) {
		t.Errorf("tainted input verified: %s", out)
	}
}

func TestRecordRemoved(t *testing.T) {
	if _, code := runPraxis(t, "record", "grid_rush", "1", "1"); code != 1 {
		t.Error("removed command `record` must exit 1")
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
	if err := os.MkdirAll(filepath.Join(d, "praxis"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(d, "praxis", "progress.json"), []byte(`{"format":1,"entries":{}}`), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestDescribeHintsCostOnly(t *testing.T) {
	out, code := runPraxis(t, "describe", "find_diw_combo")
	if code != 0 {
		t.Fatalf("exit code %d", code)
	}
	if strings.Contains(out, content.HintText("find_diw_combo", 1)) {
		t.Fatal("describe leaked hint text")
	}
	if !strings.Contains(out, `"hints":`) || !strings.Contains(out, `"cost":1`) {
		t.Fatalf("describe lacks hint costs: %s", out)
	}
}

func TestHintPreviewAndReveal(t *testing.T) {
	freshProgress(t)
	preview, code := runPraxis(t, "hint", "find_diw_combo", "1", "--preview")
	if code != 0 {
		t.Fatalf("preview exit %d: %s", code, preview)
	}
	if strings.Contains(preview, content.HintText("find_diw_combo", 1)) {
		t.Fatal("preview leaked hint text")
	}
	p, err := stats.Load()
	if err != nil {
		t.Fatal(err)
	}
	if stats.RevealedHintLevel(p, "find_diw_combo") != 0 {
		t.Fatal("preview wrote progress")
	}
	revealed, code := runPraxis(t, "hint", "find_diw_combo", "1")
	if code != 0 || !strings.Contains(revealed, content.HintText("find_diw_combo", 1)) {
		t.Fatalf("reveal failed: %s", revealed)
	}
	p, _ = stats.Load()
	if stats.RevealedHintLevel(p, "find_diw_combo") != 1 {
		t.Fatal("reveal was not persisted")
	}
}

func TestHintCostDerivedAndSpoofProof(t *testing.T) {
	freshProgress(t)
	if _, code := runPraxis(t, "start", "find_diw_combo"); code != 0 {
		t.Fatal("start failed")
	}
	if _, code := runPraxis(t, "hint", "find_diw_combo", "2"); code != 0 {
		t.Fatal("reveal failed")
	}
	payload := canonicalInput(t, "find_diw_combo")
	out, code := runPraxisStdin(t, payload, "complete", "find_diw_combo")
	if code != 0 {
		t.Fatalf("complete exit %d: %s", code, out)
	}
	var verdict struct {
		HintCost int `json:"hint_cost"`
		Marks    int `json:"marks"`
	}
	if err := json.Unmarshal([]byte(out), &verdict); err != nil {
		t.Fatal(err)
	}
	if verdict.HintCost != 3 {
		t.Fatalf("hint cost = %d, want 3", verdict.HintCost)
	}
	p, _ := stats.Load()
	if len(p.Events) != 1 || p.Events[0].HintCost != 3 {
		t.Fatalf("event hint cost wrong: %+v", p.Events)
	}
	// Send a *valid* payload containing spoofed fields. A malformed payload
	// would be silently truncated by json.Decoder and prove nothing.
	var input map[string]any
	if err := json.Unmarshal([]byte(payload), &input); err != nil {
		t.Fatal(err)
	}
	input["hint_cost"] = 0
	input["hint_level"] = 99
	input["marks"] = 3
	spoof, err := json.Marshal(input)
	if err != nil {
		t.Fatal(err)
	}
	out, code = runPraxisStdin(t, string(spoof), "verify", "find_diw_combo")
	if code != 0 {
		t.Fatalf("verify exit %d: %s", code, out)
	}
	var spoofed struct {
		HintCost int `json:"hint_cost"`
		Marks    int `json:"marks"`
	}
	if err := json.Unmarshal([]byte(out), &spoofed); err != nil {
		t.Fatal(err)
	}
	if spoofed.HintCost != 3 || spoofed.Marks != 1 {
		t.Fatalf("client fields not ignored: %s", out)
	}
}

func TestHintNotRetroactiveAndClearedOnStart(t *testing.T) {
	freshProgress(t)
	if _, code := runPraxis(t, "start", "find_diw_combo"); code != 0 {
		t.Fatal("start failed")
	}
	out, code := runPraxisStdin(t, canonicalInput(t, "find_diw_combo"), "complete", "find_diw_combo")
	if code != 0 {
		t.Fatalf("first complete failed: %s", out)
	}
	var first struct {
		Marks       int `json:"marks"`
		Completions int `json:"completions"`
	}
	if err := json.Unmarshal([]byte(out), &first); err != nil {
		t.Fatal(err)
	}
	if _, code := runPraxis(t, "hint", "find_diw_combo", "1"); code != 0 {
		t.Fatal("reveal failed")
	}
	p, _ := stats.Load()
	if len(p.Events) != 1 || p.Events[0].Marks != first.Marks {
		t.Fatal("reveal changed a stored mark")
	}
	if _, code := runPraxis(t, "start", "find_diw_combo"); code != 0 {
		t.Fatal("retry start failed")
	}
	p, _ = stats.Load()
	if stats.RevealedHintLevel(p, "find_diw_combo") != 0 {
		t.Fatal("start did not clear revealed hints")
	}
}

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
		if len(row) != 4 {
			t.Errorf("round row %d has extra fields: %v", i, row)
		}
		for _, key := range []string{"id", "name", "layer", "tier"} {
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
	if err := os.MkdirAll(filepath.Join(d, "praxis"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(d, "praxis", "progress.json"), []byte("{broken"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, code := runPraxis(t, "round", "dawn", "--count", "2")
	if code != 0 || len(strings.Split(strings.TrimRight(out, "\n"), "\n")) != 2 {
		t.Fatalf("round must not read progress: %s", out)
	}
	if _, err := os.Stat(filepath.Join(d, "praxis", "progress.json.corrupt")); !os.IsNotExist(err) {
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
