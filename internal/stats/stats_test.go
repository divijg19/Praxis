package stats

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func writeProgress(t *testing.T, data string) {
	t.Helper()
	d := t.TempDir()
	t.Setenv("XDG_DATA_HOME", d)
	if err := os.MkdirAll(filepath.Join(d, "praxis", "v0.5"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(d, "praxis", "v0.5", "progress.json"), []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLoadMissing(t *testing.T) {
	d := t.TempDir()
	t.Setenv("XDG_DATA_HOME", d)
	p, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if p.Format != currentFormat || len(p.Entries) != 0 {
		t.Errorf("unexpected fresh progress: %+v", p)
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	d := t.TempDir()
	t.Setenv("XDG_DATA_HOME", d)
	p := empty()
	StartInteractive(&p, "grid_rush")
	if _, _, err := Complete(&p, Event{ID: "grid_rush", Keys: 5, Par: 7, Verified: true}); err != nil {
		t.Fatal(err)
	}
	if err := Save(p); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if got := loaded.Entries["grid_rush"].BestKeys; got != 5 {
		t.Errorf("BestKeys = %d, want 5", got)
	}
}

func TestCorruptAndUnsupportedRejected(t *testing.T) {
	for _, tc := range []struct{ data, want string }{
		{`{broken`, "corrupt"},
		{`{"format":99,"entries":{}}`, "format 99"},
		{`{"format":2,"entries":{"a":{"starts":-1}}}`, "negative"},
		{`{"format":2,"events_trimmed":-1}`, "negative"},
	} {
		writeProgress(t, tc.data)
		_, err := Load()
		if err == nil {
			t.Fatalf("expected error for %s", tc.data)
		}
		if !strings.Contains(err.Error(), tc.want) {
			t.Errorf("error = %q, want containing %q", err, tc.want)
		}
	}
}

func TestWriterProcess(t *testing.T) {
	switch os.Getenv("PRAXIS_TEST_WRITER") {
	case "hold":
		if _, err := acquireLock(); err != nil {
			t.Fatal(err)
		}
		fmt.Println("locked")
		_, _ = bufio.NewReader(os.Stdin).ReadByte()
		// Leave without an unlock. Process exit must release the lock.
	case "write":
		if err := Mutate(func(p *Progress) error {
			Start(p, "grid_rush")
			StartInteractive(p, "find_diw_combo")
			RevealHint(p, "find_diw_combo", 1)
			_, _, err := Complete(p, Event{ID: "grid_rush", Keys: 7, Par: 7, Verified: true})
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
}

func TestProcessLock(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	worker := func(mode string) *exec.Cmd {
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestWriterProcess$")
		cmd.Env = append(os.Environ(), "PRAXIS_TEST_WRITER="+mode)
		return cmd
	}
	holder := worker("hold")
	in, err := holder.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := holder.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := holder.Start(); err != nil {
		t.Fatal(err)
	}
	if line, err := bufio.NewReader(out).ReadString('\n'); err != nil || line != "locked\n" {
		t.Fatalf("lock handshake: %s, %v", line, err)
	}
	old := time.Now().Add(-time.Hour)
	if err := os.Chtimes(ProgressPath()+".flock", old, old); err != nil {
		t.Fatal(err)
	}
	if err := Reset(); !errors.Is(err, ErrLocked) {
		t.Fatalf("reset bypassed live writer: %v", err)
	}
	_ = in.Close()
	if err := holder.Wait(); err != nil {
		t.Fatal(err)
	}
	const count = 8
	var wg sync.WaitGroup
	for range count {
		wg.Go(func() {
			if output, err := worker("write").CombinedOutput(); err != nil {
				t.Errorf("writer: %v: %s", err, output)
			}
		})
	}
	wg.Wait()
	p, err := Load()
	s := p.Entries["grid_rush"]
	if err != nil || s.Starts != count || s.Completions != count || len(p.Events) != count || RevealedHintLevel(p, "find_diw_combo") != 1 {
		t.Fatalf("lost update: %+v, %v", p, err)
	}
}

func TestMutateSerializes(t *testing.T) {
	d := t.TempDir()
	t.Setenv("XDG_DATA_HOME", d)
	const writers = 50
	var wg sync.WaitGroup
	errs := make(chan error, writers)
	for i := 0; i < writers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs <- Mutate(func(p *Progress) error { Start(p, "grid_rush"); return nil })
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	p, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if got := p.Entries["grid_rush"].Starts; got != writers {
		t.Errorf("Starts = %d, want %d", got, writers)
	}
}

func TestCompleteRejectsUnverified(t *testing.T) {
	p := empty()
	if _, _, err := Complete(&p, Event{ID: "grid_rush", Keys: 1, Par: 1, Verified: false}); !errors.Is(err, ErrUnverified) {
		t.Fatalf("error = %v, want ErrUnverified", err)
	}
	if len(p.Entries) != 0 {
		t.Fatal("unverified completion wrote progress")
	}
}

func TestCompleteUsesGoMarks(t *testing.T) {
	p := empty()
	s, marks, err := Complete(&p, Event{ID: "grid_rush", Keys: 7, Par: 5, Marks: 99, Verified: true})
	if err != nil {
		t.Fatal(err)
	}
	if marks != 2 || s.BestMarks != 2 {
		t.Errorf("marks=%d BestMarks=%d, client-supplied 99 must be ignored", marks, s.BestMarks)
	}
	if len(p.Events) != 1 || p.Events[0].Marks != 2 {
		t.Errorf("event marks = %+v", p.Events)
	}
}

func TestResetRemovesBackup(t *testing.T) {
	writeProgress(t, `{broken`)
	if _, err := Load(); err == nil {
		t.Fatal("expected corrupt error")
	}
	if err := Reset(); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"progress.json", "progress.json.corrupt"} {
		p := filepath.Join(os.Getenv("XDG_DATA_HOME"), "praxis", "v0.5", name)
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Errorf("%s still exists after reset", name)
		}
	}
}

func TestRevealHintAndStartClears(t *testing.T) {
	p := empty()
	RevealHint(&p, "grid_rush", 2)
	if got := RevealedHintLevel(p, "grid_rush"); got != 2 {
		t.Fatalf("level = %d, want 2", got)
	}
	RevealHint(&p, "grid_rush", 1)
	if got := RevealedHintLevel(p, "grid_rush"); got != 2 {
		t.Fatalf("level regressed to %d", got)
	}
	Start(&p, "grid_rush")
	if got := RevealedHintLevel(p, "grid_rush"); got != 0 {
		t.Fatalf("Start did not clear level: %d", got)
	}
}

func TestRejectsNegativeHintCost(t *testing.T) {
	p := empty()
	p.Events = []Event{{ID: "grid_rush", Keys: 1, Par: 1, Marks: 3, HintCost: -1, Verified: true}}
	if err := validate(p); err == nil {
		t.Fatal("negative hint cost accepted")
	}
}
