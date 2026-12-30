package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"github.com/divijg19/Praxis/internal/content"
	"github.com/divijg19/Praxis/internal/score"
	"github.com/divijg19/Praxis/internal/stats"
	"github.com/divijg19/Praxis/internal/verify"
)

// hintCostFor derives the cost from persisted reveal state only; stdin is never
// trusted for hint cost, level, or marks.
func hintCostFor(id string, p stats.Progress) int {
	return content.HintCostThrough(id, stats.RevealedHintLevel(p, id))
}

const hintUsage = "praxis hint <id> <level> [--preview] [--json]"

type hintResponse struct {
	Level     int    `json:"level"`
	Count     int    `json:"count"`
	Cost      int    `json:"cost"`
	TotalCost int    `json:"total_cost"`
	Text      string `json:"text,omitempty"`
}

func attemptArg(arg string) string {
	token, ok := strings.CutPrefix(arg, "--attempt=")
	if !ok || token == "" {
		usage("expected --attempt=<token>")
	}
	return token
}

func hint(id, levelArg string, preview, structured bool, attempt string) {
	if !content.Exists(id) {
		unknown(id)
	}
	level, err := strconv.Atoi(levelArg)
	if err != nil || level < 1 || level > content.HintCount(id) {
		usage(hintUsage)
	}
	out := hintResponse{
		Level: level, Count: content.HintCount(id),
		Cost: content.HintCost(id, level), TotalCost: content.HintCostThrough(id, level),
	}
	if !preview {
		mutateOrFail(func(p *stats.Progress) error {
			if err := stats.CheckAttempt(*p, id, attempt); err != nil {
				return err
			}
			stats.RevealHint(p, id, level)
			return nil
		})
		out.Text = content.HintText(id, level)
	}
	if structured {
		if err := json.NewEncoder(os.Stdout).Encode(out); err != nil {
			fmt.Fprintln(os.Stderr, "hint failed:", err)
			os.Exit(1)
		}
	} else if preview {
		fmt.Printf("Hint %d of %d costs +%d key-equivalents (total +%d).\n", level, out.Count, out.Cost, out.TotalCost)
	} else {
		fmt.Println(out.Text)
		fmt.Printf("Cost: +%d key-equivalents (total +%d).\n", out.Cost, out.TotalCost)
	}
}

func start(id string, interactive bool) string {
	if !content.Exists(id) {
		unknown(id)
	}
	var token string
	mutateOrFail(func(p *stats.Progress) error {
		if interactive {
			token = stats.StartInteractive(p, id)
		} else {
			stats.Start(p, id)
		}
		return nil
	})
	return token
}

func complete(id string, write bool, attempt string) {
	if !content.Exists(id) {
		unknown(id)
	}
	var in verify.Input
	if err := json.NewDecoder(os.Stdin).Decode(&in); err != nil {
		verb := "complete"
		if !write {
			verb = "verify"
		}
		usage("praxis " + verb + " <id> (invalid JSON on stdin)")
	}
	result, err := verify.Run(id, in)
	if err != nil {
		code := "replay"
		if errors.Is(err, exec.ErrNotFound) {
			code = "verifier_missing"
		}
		fail(code, "replay failed: "+err.Error())
	}
	out := struct {
		Verified    bool   `json:"verified"`
		Reason      string `json:"reason"`
		Keys        int    `json:"keys"`
		Edits       int    `json:"edits"`
		HintCost    int    `json:"hint_cost"`
		Par         int    `json:"par"`
		Marks       int    `json:"marks"`
		Completions int    `json:"completions"`
		Remaining   *int   `json:"remaining,omitempty"`
	}{
		Verified: result.Verified, Reason: result.Reason, Keys: result.Keys,
		Edits: result.Edits, Par: result.Par,
	}
	hintCost := 0
	if result.Verified && !write {
		p := loadOrFail()
		hintCost = hintCostFor(id, p)
		out.Marks = score.Marks(result.Keys, result.Par, hintCost)
		out.HintCost = hintCost
	}
	if result.Verified && write {
		mutateOrFail(func(p *stats.Progress) error {
			if err := stats.CheckAttempt(*p, id, attempt); err != nil {
				return err
			}
			hintCost = hintCostFor(id, *p)
			s, marks, err := stats.Complete(p, stats.Event{
				ID: id, Keys: result.Keys, Par: result.Par,
				Edits: result.Edits, HintCost: hintCost, Verified: true,
			})
			if err == nil {
				out.Marks = marks
				out.Completions = s.Completions
				remaining := max(0, stats.PracticeTarget-s.Completions)
				out.Remaining = &remaining
				out.HintCost = hintCost
			}
			return err
		})
	}
	if err := json.NewEncoder(os.Stdout).Encode(out); err != nil {
		fmt.Fprintln(os.Stderr, "complete failed:", err)
		os.Exit(1)
	}
}

func devMarkComplete(id string) {
	if !content.Exists(id) {
		unknown(id)
	}
	count := 3
	if len(os.Args) > 5 {
		usage("praxis dev mark-complete <id> [count]")
	}
	if len(os.Args) == 5 {
		parsed, err := strconv.Atoi(os.Args[4])
		count = parsed
		if err != nil || count < 1 {
			usage("praxis dev mark-complete <id> [count]")
		}
	}
	mutateOrFail(func(p *stats.Progress) error {
		stats.Start(p, id)
		for i := 0; i < count; i++ {
			if _, _, err := stats.Complete(p, stats.Event{
				ID: id, Keys: 1, Par: 1, Edits: 1, Verified: true,
			}); err != nil {
				return err
			}
		}
		return nil
	})
}
