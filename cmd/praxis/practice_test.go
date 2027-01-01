package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/divijg19/Praxis/internal/stats"
	"github.com/divijg19/Praxis/internal/verify"
)

func rpc(t *testing.T, r request, want int) string {
	t.Helper()
	r.Protocol = frontendProtocol
	data, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	out, code := runPraxisStdin(t, string(data), "editor")
	if code != want || !json.Valid([]byte(out)) {
		t.Fatalf("%s: code=%d %s", r.Op, code, out)
	}
	return out
}

func openAttempt(t *testing.T, id string) string {
	t.Helper()
	var r struct {
		Attempt  string
		Protocol int
	}
	raw := rpc(t, request{Op: "begin", ID: id}, 0)
	if json.Unmarshal([]byte(raw), &r) != nil || r.Attempt == "" || r.Protocol != frontendProtocol {
		t.Fatal(raw)
	}
	return r.Attempt
}

func solution(t *testing.T, id, token string) request {
	var in verify.Input
	if err := json.Unmarshal([]byte(canonicalInput(t, id)), &in); err != nil {
		t.Fatal(err)
	}
	return request{ID: id, Attempt: token, Op: "complete", Input: &in}
}

func TestEditorProtocol(t *testing.T) {
	freshProgress(t)
	t.Setenv("PRAXIS_DEV", "1")
	for _, op := range []string{"start", "describe", "trace", "verify", "complete", "hint", "dev", "record"} {
		if _, code := runPraxis(t, op, "grid_rush"); code == 0 {
			t.Errorf("unexpected command %s", op)
		}
	}
	for _, raw := range []string{`{}`, `{"op":"begin","id":"grid_rush","protocol":1}`, `{"protocol":2,"op":"begin","id":"grid_rush","marks":3}`, `{"protocol":2,"op":"home"}{}`} {
		if _, code := runPraxisStdin(t, raw, "editor"); code == 0 {
			t.Fatal(raw)
		}
	}
	id := "grid_rush"
	rpc(t, solution(t, id, ""), 1)
	token := openAttempt(t, id)
	q := solution(t, id, token)
	q.Input.Tainted = true
	if !strings.Contains(rpc(t, q, 0), `"verified":false`) {
		t.Fatal("tainted run accepted")
	}
	q.Input.Tainted = false
	if !strings.Contains(rpc(t, q, 0), `"verified":true`) {
		t.Fatal("solve failed")
	}
	rpc(t, q, 0)
	rpc(t, request{Op: "receipt", ID: id, Attempt: token}, 0)
	p, err := stats.Load()
	if err != nil || len(p.Events) != 1 || p.Entries[id].Completions != 1 || p.Entries[id].Starts != 1 {
		t.Fatal(p, err)
	}
	for _, args := range [][]string{nil, {"status", "--json"}, {"next"}} {
		if s, _ := runPraxis(t, args...); !strings.Contains(s, "find_hunter") {
			t.Fatal(s)
		}
	}
	if err := stats.Reset(); err != nil {
		t.Fatal(err)
	}
	rpc(t, q, 1)
}

func TestHintsAndSupersession(t *testing.T) {
	freshProgress(t)
	id := "find_diw_combo"
	old := openAttempt(t, id)
	token := openAttempt(t, id)
	rpc(t, solution(t, id, old), 1)
	r := request{Op: "hint", ID: id, Attempt: old, Level: 1}
	rpc(t, r, 1)
	r.Attempt = token
	r.Op = "preview"
	if strings.Contains(rpc(t, r, 0), `"text"`) {
		t.Fatal("preview leaked")
	}
	r.Op = "hint"
	r.Level = 2
	rpc(t, r, 1)
	r.Level = 1
	for range 2 {
		if !strings.Contains(rpc(t, r, 0), `"text"`) {
			t.Fatal("missing hint")
		}
	}
	if !strings.Contains(rpc(t, solution(t, id, token), 0), `"hint_cost":1`) {
		t.Fatal("wrong cost")
	}
	token = openAttempt(t, id)
	if !strings.Contains(rpc(t, solution(t, id, token), 0), `"hint_cost":0`) {
		t.Fatal("retry retained hint cost")
	}
}

func TestIndependentProgress(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_DATA_HOME", root)
	dir := filepath.Join(root, "praxis")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"progress.json", "progress.json.corrupt", "progress.json.flock"} {
		if err := os.WriteFile(filepath.Join(dir, f), []byte("keep"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	id := "change_word_hunter"
	q := solution(t, id, openAttempt(t, id))
	q.Input.Keys = strings.Split("ciwprivate\x1buciwbar\x1b", "")
	out := rpc(t, q, 0)
	saved, err := os.ReadFile(stats.ProgressPath())
	if err != nil || !strings.Contains(out, `"verified":true`) || strings.Contains(out+string(saved), "private") || strings.Contains(string(saved), "actions") {
		t.Fatal(out, err)
	}
	if err := stats.Reset(); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"progress.json", "progress.json.corrupt", "progress.json.flock"} {
		if b, err := os.ReadFile(filepath.Join(dir, f)); err != nil || string(b) != "keep" {
			t.Fatal(f)
		}
	}
}

func TestConcurrentReceipt(t *testing.T) {
	freshProgress(t)
	id := "grid_rush"
	token := openAttempt(t, id)
	req := solution(t, id, token)
	req.Protocol = frontendProtocol
	data, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	results := make(chan []byte, 4)
	for range cap(results) {
		go func() {
			cmd := exec.Command(binPath, "editor")
			cmd.Stdin = bytes.NewReader(data)
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Errorf("complete: %v %s", err, out)
			}
			results <- out
		}()
	}
	for range cap(results) {
		var f feedback
		out := <-results
		if json.Unmarshal(out, &f) != nil || !f.Verified || f.Completions != 1 || f.Keys != 7 {
			t.Errorf("invalid receipt %s", out)
		}
	}
	p, err := stats.Load()
	if err != nil || len(p.Events) != 1 || p.Entries[id].Completions != 1 {
		t.Fatal(p, err)
	}
}
