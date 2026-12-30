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

func banner() {
	fmt.Println("Praxis")
	fmt.Println("Mastery through practice.")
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

func devOnly() {
	if os.Getenv("PRAXIS_DEV") != "1" {
		fmt.Fprintln(os.Stderr, "praxis: development command; set PRAXIS_DEV=1")
		os.Exit(1)
	}
}

const frontendProtocol = 1

func main() {
	if expected := os.Getenv("PRAXIS_PROTOCOL"); expected != "" && expected != fmt.Sprint(frontendProtocol) {
		fail("protocol", "Update the Praxis binary and plugin together.")
	}
	if err := content.ValidateAll(); err != nil {
		fmt.Fprintln(os.Stderr, "praxis: invalid challenge catalog:", err)
		os.Exit(1)
	}
	if len(os.Args) < 2 {
		if interactive() {
			if err := play(""); err != nil {
				fail("launch", err.Error())
			}
		} else {
			entrypoint()
		}
		return
	}
	switch os.Args[1] {
	case "version", "doctor":
		if len(os.Args) != 2 {
			usage("praxis " + os.Args[1])
		}
		fmt.Println(buildVersion())
		if os.Args[1] == "doctor" {
			if err := doctor(); err != nil {
				fail("doctor", err.Error())
			}
		}
	case "play":
		var id string
		if len(os.Args) == 3 {
			id = os.Args[2]
			if !content.Exists(id) {
				unknown(id)
			}
		} else if len(os.Args) != 2 {
			usage("praxis play [id]")
		}
		if err := play(id); err != nil {
			fail("launch", err.Error())
		}
	case "help":
		help()
	case "next":
		if len(os.Args) != 2 {
			usage("praxis next")
		}
		next()
	case "status":
		if len(os.Args) != 2 && (len(os.Args) != 3 || os.Args[2] != "--json") {
			usage("praxis status [--json]")
		}
		status(len(os.Args) == 3)
	case "catalog":
		switch len(os.Args) {
		case 2:
			catalog("")
		case 3:
			if os.Args[2] != "--ids" && os.Args[2] != "--core" && os.Args[2] != "--json" && os.Args[2] != "--progress" {
				usage(catalogUsage)
			}
			catalog(os.Args[2])
		default:
			usage(catalogUsage)
		}
	case "describe":
		if len(os.Args) != 3 {
			usage("praxis describe <id>")
		}
		describe(os.Args[2], "")
	case "trace":
		devOnly()
		if len(os.Args) != 3 {
			usage("praxis trace <id>")
		}
		trace(os.Args[2])
	case "start":
		if len(os.Args) != 3 && (len(os.Args) != 4 || (os.Args[3] != "--attempt" && os.Args[3] != "--json")) {
			usage("praxis start <id> [--attempt|--json]")
		}
		token := start(os.Args[2], len(os.Args) == 4)
		if len(os.Args) == 4 {
			if os.Args[3] == "--json" {
				describe(os.Args[2], token)
			} else {
				fmt.Println(token)
			}
		}
	case "hint":
		if len(os.Args) < 4 {
			usage(hintUsage)
		}
		var preview, structured bool
		var attempt string
		for _, arg := range os.Args[4:] {
			switch {
			case strings.HasPrefix(arg, "--attempt=") && attempt == "":
				attempt = attemptArg(arg)
			case arg == "--preview" && !preview:
				preview = true
			case arg == "--json" && !structured:
				structured = true
			default:
				usage(hintUsage)
			}
		}
		hint(os.Args[2], os.Args[3], preview, structured, attempt)
	case "complete":
		var attempt string
		if len(os.Args) == 4 {
			attempt = attemptArg(os.Args[3])
		} else if len(os.Args) != 3 {
			usage("praxis complete <id> [--attempt=<token>]")
		}
		complete(os.Args[2], true, attempt)
	case "verify":
		if len(os.Args) != 3 {
			usage("praxis verify <id>")
		}
		complete(os.Args[2], false, "")
	case "dev":
		devOnly()
		if len(os.Args) < 4 || os.Args[2] != "mark-complete" {
			usage("praxis dev mark-complete <id> [count]")
		}
		devMarkComplete(os.Args[3])
	case "reset":
		switch len(os.Args) {
		case 2:
			reset(false)
		case 3:
			if os.Args[2] != "--yes" {
				usage("praxis reset [--yes]")
			}
			reset(true)
		default:
			usage("praxis reset [--yes]")
		}
	case "report":
		if len(os.Args) != 2 && (len(os.Args) != 3 || os.Args[2] != "--json") {
			usage("praxis report [--json]")
		}
		report(len(os.Args) == 3)
	case "round":
		roundCommand(os.Args[2:])
	case "stats":
		switch len(os.Args) {
		case 2:
			statsSummary()
		case 3:
			if os.Args[2] == "--json" {
				statsJSON()
			} else {
				statsForID(os.Args[2])
			}
		default:
			usage("praxis stats [<id>|--json]")
		}
	default:
		usage("unknown command: " + os.Args[1])
	}
}

func tutorialProgress(p stats.Progress) (done, total int) {
	for _, id := range content.CoreTutorialIDs() {
		total++
		if p.Entries[id].Completions > 0 {
			done++
		}
	}
	return done, total
}

func entrypoint() {
	banner()
	fmt.Println()
	p := loadOrFail()
	id := stats.NextChallenge(p, content.IDs())
	fmt.Println("Next:")
	if id != "" {
		fmt.Printf("  %s\n", id)
	} else {
		fmt.Println("  Curriculum complete.")
	}
	fmt.Println()
	fmt.Println("Run:")
	fmt.Println("  praxis next")
	fmt.Println("  praxis help")
}

func help() {
	banner()
	fmt.Println()
	fmt.Println("Start:")
	fmt.Println("  praxis version")
	fmt.Println("  praxis doctor")
	fmt.Println("  praxis play [id]")
	fmt.Println("  praxis next")
	fmt.Println("  praxis start <id>")
	fmt.Println()
	fmt.Println("Practice:")
	fmt.Println("  praxis complete <id>   (reads a verified key log on stdin)")
	fmt.Println("  praxis verify <id>     (replay only, no progress write)")
	fmt.Println("  " + hintUsage)
	fmt.Println("  praxis round <seed> [--count N] [--json]")
	fmt.Println()
	fmt.Println("Track:")
	fmt.Println("  praxis status [--json]       Next exercise and Core progress")
	fmt.Println("  praxis stats [id|--json]     Practice totals and individual exercises")
	fmt.Println("  praxis report [--json]       Private verified run history")
	fmt.Println("  " + catalogUsage)
	fmt.Println("  praxis reset")
}

func describe(id, attempt string) {
	d, ok := content.DescriptionFor(id)
	if !ok {
		unknown(id)
	}
	if err := json.NewEncoder(os.Stdout).Encode(struct {
		content.Description
		Protocol int    `json:"protocol"`
		Attempt  string `json:"attempt,omitempty"`
	}{d, frontendProtocol, attempt}); err != nil {
		fmt.Fprintln(os.Stderr, "describe failed:", err)
		os.Exit(1)
	}
}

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

func trace(id string) {
	if !content.Exists(id) {
		unknown(id)
	}
	t, ok := content.TraceFor(id)
	if !ok {
		fmt.Fprintln(os.Stderr, "no canonical trace for challenge:", id)
		os.Exit(1)
	}
	if err := json.NewEncoder(os.Stdout).Encode(t); err != nil {
		fmt.Fprintln(os.Stderr, "trace failed:", err)
		os.Exit(1)
	}
}

const catalogUsage = "praxis catalog [--ids|--core|--json|--progress]"

func catalog(flag string) {
	if flag == "--json" || flag == "--progress" {
		var progress stats.Progress
		if flag == "--progress" {
			progress = loadOrFail()
		}
		type row struct {
			ID        string `json:"id"`
			Name      string `json:"name"`
			Layer     string `json:"layer"`
			Tier      string `json:"tier"`
			Stage     string `json:"stage"`
			Concept   string `json:"concept"`
			Par       int    `json:"par"`
			Completed bool   `json:"completed,omitempty"`
		}
		rows := make([]row, 0, len(content.All()))
		for _, c := range content.All() {
			d, _ := content.DescriptionFor(c.ID)
			rows = append(rows, row{
				ID: c.ID, Name: c.Name, Layer: c.Layer, Tier: content.Tier(c.ID),
				Stage: d.Stage, Concept: d.Concept, Par: d.Par,
				Completed: progress.Entries[c.ID].Completions > 0,
			})
		}
		if err := json.NewEncoder(os.Stdout).Encode(rows); err != nil {
			fmt.Fprintln(os.Stderr, "catalog failed:", err)
			os.Exit(1)
		}
		return
	}
	if flag == "--core" {
		for _, id := range content.CoreTutorialIDs() {
			fmt.Println(id)
		}
		return
	}
	for _, c := range content.All() {
		if flag == "--ids" {
			fmt.Println(c.ID)
		} else {
			fmt.Println(c.Name)
		}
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

func next() {
	id := stats.NextChallenge(loadOrFail(), content.IDs())
	if id != "" {
		fmt.Println(id)
	}
}

func reset(confirmed bool) {
	if !confirmed {
		fmt.Print("This will erase all Praxis progress and its recovery backup.\n\nType RESET to continue: ")
		var input string
		if _, err := fmt.Scanln(&input); err != nil || input != "RESET" {
			fmt.Println("Reset cancelled.")
			os.Exit(1)
		}
	}
	if err := stats.Reset(); err != nil {
		fmt.Fprintln(os.Stderr, "reset failed:", err)
		os.Exit(1)
	}
	fmt.Println("Praxis has been reset.")
	fmt.Println("Start fresh with: praxis next")
}

func statsForID(id string) {
	if !content.Exists(id) {
		unknown(id)
	}
	s := loadOrFail().Entries[id]
	fmt.Printf("Starts: %d\n", s.Starts)
	fmt.Printf("Completions: %d\n", s.Completions)
	if s.Completions > 0 {
		fmt.Printf("Best Keys: %d\n", s.BestKeys)
		fmt.Printf("Best Marks: %d/3\n", s.BestMarks)
	}
	fmt.Printf("Mastery: %s\n", stats.MasteryTier(s))
}

func statsJSON() {
	p := loadOrFail()
	if err := json.NewEncoder(os.Stdout).Encode(p); err != nil {
		fmt.Fprintln(os.Stderr, "stats failed:", err)
		os.Exit(1)
	}
}

func statsSummary() {
	s := practiceStatus(loadOrFail())
	fmt.Printf("Challenges Completed: %d/%d\n", s.Catalog.Completed, s.Catalog.Total)
	fmt.Printf("Total Starts: %d\n", s.Starts)
	fmt.Println()
	if s.Onboarding.Complete {
		fmt.Println("Tutorial: Complete")
	} else {
		fmt.Printf("Tutorial: %d/%d core\n", s.Onboarding.Completed, s.Onboarding.Total)
	}
	fmt.Println()
	dist := s.Mastery
	fmt.Println("Mastery:")
	fmt.Printf("  Unseen: %d\n", dist["Unseen"])
	fmt.Printf("  Learning: %d\n", dist["Learning"])
	fmt.Printf("  Practiced: %d\n", dist["Practiced"])
	fmt.Printf("  Experienced: %d\n", dist["Experienced"])
	fmt.Println()
	fmt.Println("Next:")
	if s.Next != nil {
		fmt.Printf("  %s\n", s.Next.Name)
	}
	if s.Review != nil {
		fmt.Println()
		fmt.Println("Recommended Review:")
		fmt.Printf("  %s\n", s.Review.ID)
	}
}

// A report is a private, descriptive view over verified runs. It adds no
// score, ranking, comparison, or progress state, and never gates practice.
