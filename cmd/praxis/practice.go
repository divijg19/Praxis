package main

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"

	"github.com/divijg19/Praxis/internal/content"
	"github.com/divijg19/Praxis/internal/score"
	"github.com/divijg19/Praxis/internal/stats"
	"github.com/divijg19/Praxis/internal/verify"
)

// A short-lived process serves exactly one editor request. All operations,
// including reads, check the protocol before touching progress.
type request struct {
	Protocol int           `json:"protocol"`
	Op       string        `json:"op"`
	ID       string        `json:"id,omitempty"`
	Attempt  string        `json:"attempt,omitempty"`
	Level    int           `json:"level,omitempty"`
	Input    *verify.Input `json:"input,omitempty"`
	Seed     string        `json:"seed,omitempty"`
	Count    int           `json:"count,omitempty"`
}

func respond(value any) {
	if err := json.NewEncoder(os.Stdout).Encode(value); err != nil {
		fail("output", "Unable to send response.")
	}
}

func editor() {
	_ = os.Setenv("PRAXIS_ERRORS", "json")
	limited := &io.LimitedReader{R: os.Stdin, N: 256 << 10}
	dec := json.NewDecoder(limited)
	dec.DisallowUnknownFields()
	var r request
	if dec.Decode(&r) != nil || dec.Decode(new(any)) != io.EOF || limited.N == 0 {
		usage("invalid editor message")
	}
	if r.Protocol != frontendProtocol {
		fail("protocol", "Update the Praxis binary and plugin together.")
	}
	if r.Op != "mix" && (r.Seed != "" || r.Count != 0) || r.Op != "complete" && r.Input != nil || r.Op != "hint" && r.Op != "preview" && r.Level != 0 {
		usage("unexpected editor fields")
	}
	switch r.Op {
	case "home", "explore", "mix":
		if r.ID != "" || r.Attempt != "" {
			usage("unexpected attempt")
		}
		switch r.Op {
		case "home":
			status(true)
		case "explore":
			catalog("--progress")
		case "mix":
			if !validRound(r.Seed, r.Count) {
				usage("invalid round")
			}
			printRound(r.Seed, r.Count, true)
		}
	case "begin":
		if !content.Exists(r.ID) {
			unknown(r.ID)
		}
		if r.Attempt != "" {
			usage("unexpected attempt")
		}
		d, _ := content.DescriptionFor(r.ID)
		if d.Layer == "Trial" {
			d.Concept = ""
			d.Context = ""
			d.Stage = ""
			d.DerivedFrom = nil
		}
		var token string
		mutateOrFail(func(p *stats.Progress) error { token = stats.StartInteractive(p, r.ID); return nil })
		respond(struct {
			content.Description
			Attempt  string `json:"attempt"`
			Protocol int    `json:"protocol"`
		}{d, token, frontendProtocol})
	case "hint", "preview", "complete", "receipt":
		if !content.Exists(r.ID) {
			unknown(r.ID)
		}
		if r.Attempt == "" {
			usage("missing attempt")
		}
		if r.Op == "hint" || r.Op == "preview" {
			hint(r)
			return
		}
		if r.Op == "complete" && r.Input == nil {
			usage("missing replay")
		}
		complete(r)
	default:
		usage("unknown editor operation")
	}
}

func hint(r request) {
	n := content.HintCount(r.ID)
	if r.Level < 1 || r.Level > n {
		usage("invalid hint")
	}
	out := struct {
		Level int    `json:"level"`
		Count int    `json:"count"`
		Cost  int    `json:"cost"`
		Total int    `json:"total_cost"`
		Text  string `json:"text,omitempty"`
	}{r.Level, n, content.HintCost(r.ID, r.Level), content.HintCostThrough(r.ID, r.Level), ""}
	check := func(p *stats.Progress) error {
		if err := stats.CheckAttempt(*p, r.ID, r.Attempt); err != nil {
			return err
		}
		current := stats.RevealedHintLevel(*p, r.ID)
		if r.Level > current+1 || r.Level < current {
			return stats.ErrSuperseded
		}
		if r.Op == "hint" {
			stats.RevealHint(p, r.ID, r.Level)
			out.Text = content.HintText(r.ID, r.Level)
		}
		return nil
	}
	if r.Op == "hint" {
		mutateOrFail(check)
	} else {
		p := loadOrFail()
		if err := check(&p); err != nil {
			progressError("preview", err)
		}
	}
	respond(out)
}

type feedback struct {
	TwoMarkLimit   int             `json:"two_mark_limit"`
	Graduated      bool            `json:"graduated"`
	Verified       bool            `json:"verified"`
	Reason         string          `json:"reason"`
	Keys           int             `json:"keys"`
	Par            int             `json:"par"`
	Marks          int             `json:"marks"`
	HintCost       int             `json:"hint_cost"`
	Completions    int             `json:"completions"`
	Actions        []verify.Action `json:"actions,omitempty"`
	Next           *destination    `json:"next"`
	Core           counts          `json:"core"`
	PracticeTarget int             `json:"practice_target"`
	Idea           string          `json:"idea"`
}

func recorded(p stats.Progress, e stats.Event, actions []verify.Action) {
	s := practiceStatus(p)
	d, _ := content.DescriptionFor(e.ID)
	idea := d.Concept + " · " + d.Context
	respond(feedback{
		Verified: true, Reason: "goal reached", Actions: actions, Idea: idea,
		Keys: e.Keys, Par: e.Par, Marks: e.Marks, HintCost: e.HintCost,
		TwoMarkLimit: score.TwoMarkLimit(e.Par), Completions: e.Ordinal,
		Core: s.Onboarding.counts, PracticeTarget: s.PracticeTarget, Next: s.Next,
		Graduated: s.Onboarding.Complete && e.Ordinal == 1 && content.Tier(e.ID) == "core",
	})
}

func complete(r request) {
	p := loadOrFail()
	if e, ok := stats.Receipt(p, r.ID, r.Attempt); ok {
		recorded(p, e, nil)
		return
	}
	if err := stats.CheckAttempt(p, r.ID, r.Attempt); err != nil {
		progressError("check", err)
	}
	if r.Op == "receipt" {
		respond(map[string]bool{"pending": true})
		return
	}
	result, err := verify.Run(r.ID, *r.Input)
	if err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			fail("verifier_missing", "Verification requires Neovim.")
		}
		fail("replay", "Clean replay failed.")
	}
	if !result.Verified {
		respond(feedback{Reason: result.Reason})
		return
	}

	// Never hold the progress lock while running Neovim. A competing request
	// can finish first, so check the receipt again inside the transaction.
	var receipt stats.Event
	duplicate := errors.New("already recorded")
	err = stats.Mutate(func(current *stats.Progress) error {
		if e, ok := stats.Receipt(*current, r.ID, r.Attempt); ok {
			p = *current
			receipt = e
			return duplicate
		}
		if err := stats.CheckAttempt(*current, r.ID, r.Attempt); err != nil {
			return err
		}
		cost := content.HintCostThrough(r.ID, stats.RevealedHintLevel(*current, r.ID))
		_, _, err := stats.Complete(current, stats.Event{ID: r.ID, Keys: result.Keys, Par: result.Par, HintCost: cost, Verified: true})
		if err != nil {
			return err
		}
		p = *current
		receipt = p.Events[len(p.Events)-1]
		return nil
	})
	if err == duplicate {
		recorded(p, receipt, nil)
		return
	}
	if err != nil {
		progressError("record", err)
	}
	recorded(p, receipt, result.Actions)
}
