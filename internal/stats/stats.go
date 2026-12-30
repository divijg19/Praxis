// Package stats owns progress persistence and all derived progress facts.
// v0.4.x uses one canonical, strict schema: no legacy readers, no migrations.
package stats

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/divijg19/Praxis/internal/score"
	"github.com/gofrs/flock"
)

var (
	ErrCorrupt      = errors.New("corrupt progress file")
	ErrUnsupported  = errors.New("unsupported progress format")
	ErrInvalidStats = errors.New("invalid progress values")
	ErrUnverified   = errors.New("completion was not verified")
	ErrLocked       = errors.New("progress file is locked by another process")
	ErrSuperseded   = errors.New("this attempt was reset or replaced; retry the challenge")
)

const (
	currentFormat = 1
	maxEvents     = 2000

	lockTimeout   = 2 * time.Second
	lockRetryWait = 5 * time.Millisecond
)

// Stats is the per-challenge aggregate. Completions are verified completions
// only; Starts record effort and are never used as a completion proxy.
type Stats struct {
	Attempt     string `json:"attempt,omitempty"`
	Starts      int    `json:"starts"`
	Completions int    `json:"completions"`
	BestKeys    int    `json:"best_keys"`
	BestEdits   int    `json:"best_edits"`
	BestMarks   int    `json:"best_marks"`
	LastPlayed  string `json:"last_played"`
}

// Event is an immutable record of a verified completion. Raw key logs are
// deliberately not persisted.
type Event struct {
	ID       string `json:"id"`
	Keys     int    `json:"keys"`
	Par      int    `json:"par"`
	HintCost int    `json:"hint_cost,omitempty"`
	Marks    int    `json:"marks"`
	Edits    int    `json:"edits"`
	Seed     string `json:"seed,omitempty"`
	Verified bool   `json:"verified"`
}

// Progress is the single on-disk document.
type Progress struct {
	Format        int              `json:"format"`
	Entries       map[string]Stats `json:"entries"`
	Events        []Event          `json:"events,omitempty"`
	EventsTrimmed int              `json:"events_trimmed,omitempty"`
	RevealedHints map[string]int   `json:"revealed_hints,omitempty"`
}

// ProgressPath returns the same local file used for reads and transactions.
func ProgressPath() string {
	xdg := os.Getenv("XDG_DATA_HOME")
	if xdg == "" {
		home, _ := os.UserHomeDir()
		xdg = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(xdg, "praxis", "progress.json")
}

func path() string { return ProgressPath() }

// Queue local writers instead of waking every goroutine on each lock retry.
var writers = make(chan struct{}, 1)

func acquireLock() (func(), error) {
	lock := path() + ".flock"
	if err := os.MkdirAll(filepath.Dir(lock), 0o755); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), lockTimeout)
	defer cancel()
	select {
	case writers <- struct{}{}:
	case <-ctx.Done():
		return nil, ErrLocked
	}
	// The inode must remain stable across unlocks. The OS releases ownership on exit.
	f := flock.New(lock, flock.SetPermissions(0o600))
	ok, err := f.TryLockContext(ctx, lockRetryWait)
	if !ok {
		_ = f.Close()
		<-writers
		if err == nil || errors.Is(err, context.DeadlineExceeded) {
			return nil, ErrLocked
		}
		return nil, err
	}
	return func() {
		_ = f.Close()
		<-writers
	}, nil
}

func empty() Progress {
	return Progress{Format: currentFormat, Entries: make(map[string]Stats)}
}

func decodeProgress(data []byte) (Progress, error) {
	var p Progress
	if err := json.Unmarshal(data, &p); err != nil {
		return empty(), fmt.Errorf("%w: %v", ErrCorrupt, err)
	}
	if p.Format != currentFormat {
		return empty(), fmt.Errorf("%w %d (supported: %d)", ErrUnsupported, p.Format, currentFormat)
	}
	if p.Entries == nil {
		p.Entries = make(map[string]Stats)
	}
	if err := validate(p); err != nil {
		return empty(), err
	}
	return p, nil
}

func validate(p Progress) error {
	if p.EventsTrimmed < 0 {
		return fmt.Errorf("%w: negative trimmed event count", ErrInvalidStats)
	}
	for id, s := range p.Entries {
		if s.Starts < 0 || s.Completions < 0 || s.BestKeys < 0 || s.BestEdits < 0 || s.BestMarks < 0 {
			return fmt.Errorf("%w: challenge %q has negative values", ErrInvalidStats, id)
		}
	}
	for _, level := range p.RevealedHints {
		if level < 0 {
			return fmt.Errorf("%w: negative revealed hint level", ErrInvalidStats)
		}
	}
	for _, e := range p.Events {
		if !e.Verified || e.Keys <= 0 || e.Marks < 1 || e.Marks > 3 || e.HintCost < 0 {
			return fmt.Errorf("%w: invalid completion event", ErrInvalidStats)
		}
	}
	return nil
}

// Load returns the canonical progress document. A missing file is fresh state.
func Load() (Progress, error) {
	return load(false)
}

func load(locked bool) (Progress, error) {
	data, err := os.ReadFile(path())
	if err != nil {
		if os.IsNotExist(err) {
			return empty(), nil
		}
		return empty(), err
	}
	p, err := decodeProgress(data)
	if err == nil {
		return p, nil
	}
	if !locked {
		// Re-read under the writer lock before creating a backup: reset may have won.
		unlock, lockErr := acquireLock()
		if lockErr != nil {
			return empty(), lockErr
		}
		defer unlock()
		return load(true)
	}
	backup := path() + ".corrupt"
	if backupErr := saveBackup(backup, data); backupErr != nil {
		if os.IsExist(backupErr) {
			return empty(), fmt.Errorf("%w; no new backup saved: %s already exists", err, backup)
		}
		return empty(), fmt.Errorf("%w; backup could not be saved: %v", err, backupErr)
	}
	return empty(), fmt.Errorf("%w; backup saved to %s", err, backup)
}

// A later read of different invalid data must never replace the first copy.
func saveBackup(name string, data []byte) error {
	f, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(name)
	}
	return err
}

// Save replaces the whole document. Use Mutate for read-modify-write.
func Save(p Progress) error {
	unlock, err := acquireLock()
	if err != nil {
		return err
	}
	defer unlock()
	return save(p)
}

func save(p Progress) error {
	if err := validate(p); err != nil {
		return err
	}
	p.Format = currentFormat
	dir := filepath.Dir(path())
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "progress.json.*")
	if err != nil {
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmp.Name())
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmp.Name())
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmp.Name())
		return err
	}
	if err := os.Rename(tmp.Name(), path()); err != nil {
		_ = os.Remove(tmp.Name())
		return err
	}
	return nil
}

// Mutate applies fn to progress under the inter-process lock.
func Mutate(fn func(*Progress) error) error {
	unlock, err := acquireLock()
	if err != nil {
		return err
	}
	defer unlock()
	p, err := load(true)
	if err != nil {
		return err
	}
	if err := fn(&p); err != nil {
		return err
	}
	return save(p)
}

func Reset() error {
	unlock, err := acquireLock()
	if err != nil {
		return err
	}
	defer unlock()
	// Refuse unexpected directories before deleting either file.
	files := []string{path(), path() + ".corrupt"}
	for _, p := range files {
		info, err := os.Lstat(p)
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		if err == nil && info.IsDir() {
			return fmt.Errorf("refusing to reset directory %s", p)
		}
	}
	for _, p := range files {
		if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

// Start records that a challenge was opened. It never creates a completion.
func Start(p *Progress, id string) {
	s := p.Entries[id]
	s.Starts++
	s.Attempt = ""
	p.Entries[id] = s
	// Each attempt starts clean: hints from a previous try do not carry over.
	if p.RevealedHints != nil {
		delete(p.RevealedHints, id)
	}
}

// StartInteractive identifies the latest editor attempt even across a reset.
func StartInteractive(p *Progress, id string) string {
	Start(p, id)
	s := p.Entries[id]
	s.Attempt = rand.Text()
	p.Entries[id] = s
	return s.Attempt
}

func CheckAttempt(p Progress, id, attempt string) error {
	if attempt != "" && p.Entries[id].Attempt != attempt {
		return ErrSuperseded
	}
	return nil
}

// RevealHint records the highest hint level revealed for an id.
func RevealHint(p *Progress, id string, level int) {
	if level < 0 {
		return
	}
	if p.RevealedHints == nil {
		p.RevealedHints = make(map[string]int)
	}
	if level > p.RevealedHints[id] {
		p.RevealedHints[id] = level
	}
}

// RevealedHintLevel returns the stored hint level for an id.
func RevealedHintLevel(p Progress, id string) int {
	return p.RevealedHints[id]
}

// Complete records a verified completion. Marks are recomputed here; clients
// cannot supply them.
func Complete(p *Progress, e Event) (Stats, int, error) {
	if !e.Verified {
		return Stats{}, 0, ErrUnverified
	}
	e.Marks = score.Marks(e.Keys, e.Par, e.HintCost)
	if e.Marks < 1 || e.Marks > 3 {
		return Stats{}, 0, fmt.Errorf("%w: invalid mark", ErrInvalidStats)
	}
	s := p.Entries[e.ID]
	s.Completions++
	s.Attempt = ""
	s.LastPlayed = time.Now().Format("2006-01-02")
	if s.Completions == 1 || e.Keys < s.BestKeys {
		s.BestKeys = e.Keys
	}
	if s.Completions == 1 || e.Edits < s.BestEdits {
		s.BestEdits = e.Edits
	}
	if e.Marks > s.BestMarks {
		s.BestMarks = e.Marks
	}
	p.Entries[e.ID] = s
	p.Events = append(p.Events, e)
	if len(p.Events) > maxEvents {
		p.EventsTrimmed += len(p.Events) - maxEvents
		p.Events = append([]Event(nil), p.Events[len(p.Events)-maxEvents:]...)
	}
	return s, e.Marks, nil
}

const (
	PracticeTarget = 3
	learningMax    = PracticeTarget - 1
	experiencedMin = 8
)

func NextChallenge(p Progress, curriculum []string) string {
	for _, id := range curriculum {
		if p.Entries[id].Completions <= learningMax {
			return id
		}
	}
	return ""
}

func RecommendedReview(p Progress, curriculum []string) string {
	var practiced, experienced string
	var practicedDate, experiencedDate string
	for _, id := range curriculum {
		s := p.Entries[id]
		if s.LastPlayed == "" {
			continue
		}
		switch MasteryTier(s) {
		case "Practiced":
			if practicedDate == "" || s.LastPlayed < practicedDate {
				practicedDate, practiced = s.LastPlayed, id
			}
		case "Experienced":
			if experiencedDate == "" || s.LastPlayed < experiencedDate {
				experiencedDate, experienced = s.LastPlayed, id
			}
		}
	}
	if practiced != "" {
		return practiced
	}
	return experienced
}

func MasteryTier(s Stats) string {
	switch {
	case s.Completions >= experiencedMin:
		return "Experienced"
	case s.Completions > learningMax:
		return "Practiced"
	case s.Completions >= 1:
		return "Learning"
	default:
		return "Unseen"
	}
}

func MasteryDistribution(p Progress, totalChallenges int) map[string]int {
	unseen := totalChallenges - len(p.Entries)
	if unseen < 0 {
		unseen = 0
	}
	dist := map[string]int{
		"Unseen": unseen, "Learning": 0, "Practiced": 0, "Experienced": 0,
	}
	for _, s := range p.Entries {
		dist[MasteryTier(s)]++
	}
	return dist
}
