package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/divijg19/Praxis/internal/stats"
)

// Keep diagnostics separate from command output, including JSON verdicts.
func fail(code, message string) {
	if os.Getenv("PRAXIS_ERRORS") == "json" {
		_ = json.NewEncoder(os.Stderr).Encode(map[string]string{"code": code, "message": message})
	} else {
		fmt.Fprintln(os.Stderr, message)
	}
	os.Exit(1)
}

func usage(msg string) {
	fail("usage", "praxis: usage: "+msg)
}

func unknown(id string) {
	fail("unknown", "unknown challenge: "+id)
}

func progressError(action string, err error) {
	code := "progress"
	switch {
	case errors.Is(err, stats.ErrCorrupt), errors.Is(err, stats.ErrInvalidStats):
		code = "corrupt"
	case errors.Is(err, stats.ErrUnsupported):
		code = "unsupported"
	case errors.Is(err, stats.ErrLocked):
		code = "locked"
	case errors.Is(err, stats.ErrSuperseded):
		code = "superseded"
	case errors.Is(err, os.ErrPermission):
		code = "permission"
	}
	message := fmt.Sprintf("praxis: could not %s progress: %v", action, err)
	if code == "corrupt" || code == "unsupported" {
		message += "\nCopy progress.json somewhere safe before using `praxis reset`. Reset deletes progress and its backup."
	}
	fail(code, message)
}

func loadOrFail() stats.Progress {
	p, err := stats.Load()
	if err != nil {
		progressError("read", err)
	}
	return p
}

func mutateOrFail(fn func(*stats.Progress) error) {
	if err := stats.Mutate(fn); err != nil {
		progressError("update", err)
	}
}
