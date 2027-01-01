// Package stats owns progress persistence and all derived progress facts.
// The v0.5 store is independent of all earlier practice data.
package stats

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"github.com/divijg19/Praxis/internal/content"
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
	currentFormat = 2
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
	Attempt  string `json:"attempt,omitempty"`
	Ordinal  int    `json:"ordinal"`
	Verified bool   `json:"-"`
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
	return filepath.Join(xdg, "praxis", "v0.5", "progress.json")
}

// Queue local writers instead of waking every goroutine on each lock retry.
var writers = make(chan struct{}, 1)

func acquireLock() (func(), error) {
	lock := ProgressPath() + ".flock"
	if err := os.MkdirAll(filepath.Dir(lock), 0o700); err != nil {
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
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&p); err != nil {
		return empty(), fmt.Errorf("%w: %v", ErrCorrupt, err)
	}
	if decoder.Decode(new(any)) != io.EOF {
		return empty(), ErrCorrupt
	}
	if p.Format != currentFormat {
		return empty(), fmt.Errorf("%w %d (supported: %d)", ErrUnsupported, p.Format, currentFormat)
	}

	if err := validate(p); err != nil {
		return empty(), err
	}
	return p, nil
}

var tokenPattern = regexp.MustCompile("^[A-Z2-7]{26}$")

func Receipt(p Progress, id, token string) (Event, bool) {
	if token != "" {
		for i := len(p.Events) - 1; i >= 0; i-- {
			e := p.Events[i]
			if e.ID == id && e.Attempt == token {
				return e, true
			}
		}
	}
	return Event{}, false
}

func validate(p Progress) error {
	if p.EventsTrimmed < 0 {
		return fmt.Errorf("%w: negative trimmed event count", ErrInvalidStats)
	}
	if p.Entries == nil || len(p.Events) > maxEvents {
		return ErrInvalidStats
	}
	total := 0
	for id, s := range p.Entries {
		if s.Starts < 0 || s.Completions < 0 {
			return fmt.Errorf("%w: negative counters", ErrInvalidStats)
		}
		if !content.Exists(id) || s.Completions > s.Starts || s.Starts > 1<<40 || s.BestMarks < 0 || s.BestMarks > 3 || s.BestKeys < 0 || s.BestKeys > 10000 {
			return ErrInvalidStats
		}
		if s.Attempt != "" && (!tokenPattern.MatchString(s.Attempt) || s.Starts <= s.Completions) {
			return ErrInvalidStats
		}
		if s.Completions > 0 {
			if _, err := time.Parse(time.RFC3339Nano, s.LastPlayed); err != nil || s.BestKeys == 0 || s.BestMarks == 0 {
				return ErrInvalidStats
			}
		} else if s.LastPlayed != "" || s.BestMarks != 0 || s.BestKeys != 0 {
			return ErrInvalidStats
		}
		total += s.Completions
	}
	if total-len(p.Events) != p.EventsTrimmed {
		return ErrInvalidStats
	}
	for id, n := range p.RevealedHints {
		if n < 1 || n > content.HintCount(id) || p.Entries[id].Attempt == "" {
			return ErrInvalidStats
		}
	}
	receipts := make(map[string]bool, len(p.Events))
	last := map[string]int{}
	for _, e := range p.Events {
		s := p.Entries[e.ID]
		if e.Ordinal < 1 || e.Ordinal > s.Completions || e.Keys < s.BestKeys || e.Keys > 10000 || e.Par != content.ParFor(e.ID) || e.HintCost < 0 || e.HintCost > content.HintCostThrough(e.ID, 3) || e.Marks != score.Marks(e.Keys, e.Par, e.HintCost) || e.Marks > s.BestMarks {
			return ErrInvalidStats
		}
		if n := last[e.ID]; n > 0 && e.Ordinal != n+1 {
			return ErrInvalidStats
		}
		last[e.ID] = e.Ordinal
		if e.Attempt != "" {
			if receipts[e.Attempt] || !tokenPattern.MatchString(e.Attempt) || s.Attempt == e.Attempt {
				return ErrInvalidStats
			}
			receipts[e.Attempt] = true
		}
	}
	for id, n := range last {
		if p.Entries[id].Completions != n {
			return ErrInvalidStats
		}
	}
	return nil
}

// Load returns the canonical progress document. A missing file is fresh state.
func Load() (Progress, error) {
	return load(false)
}

func load(locked bool) (Progress, error) {
	data, err := os.ReadFile(ProgressPath())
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
	backup := ProgressPath() + ".corrupt"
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
	dir := filepath.Dir(ProgressPath())
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	data, err := json.Marshal(p)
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
	if err := os.Rename(tmp.Name(), ProgressPath()); err != nil {
		_ = os.Remove(tmp.Name())
		return err
	}
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer func() { _ = d.Close() }()
	return d.Sync()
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
	files := []string{ProgressPath(), ProgressPath() + ".corrupt"}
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
	if attempt == "" || p.Entries[id].Attempt != attempt {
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
	e.Attempt = s.Attempt
	e.Ordinal = s.Completions
	delete(p.RevealedHints, e.ID)
	s.Attempt = ""
	s.LastPlayed = time.Now().UTC().Format(time.RFC3339Nano)
	if s.Completions == 1 || e.Keys < s.BestKeys {
		s.BestKeys = e.Keys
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

func MasteryDistribution(p Progress, ids []string) map[string]int {
	dist := map[string]int{
		"Unseen": 0, "Learning": 0, "Practiced": 0, "Experienced": 0,
	}
	for _, id := range ids {
		dist[MasteryTier(p.Entries[id])]++
	}
	return dist
}
