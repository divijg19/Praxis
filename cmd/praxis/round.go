package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode"

	"github.com/divijg19/Praxis/internal/content"
)

const (
	maxRoundSeed     = 128
	defaultRoundSize = 5
)

// roundCommand is a pure, deterministic view over the catalog. It never reads
// or writes progress: a round is a learner-held intention, not stored state,
// a mode, or a change to marks or progression.
func roundCommand(args []string) {
	const use = "praxis round <seed> [--count N] [--json]"
	if len(args) < 1 || len(args[0]) == 0 || len(args[0]) > maxRoundSeed {
		usage(use)
	}
	seed := args[0]
	catalogSize := len(content.All())
	count := defaultRoundSize
	jsonOutput := false
	for i := 1; i < len(args); i++ {
		switch args[i] {
		case "--json":
			if jsonOutput {
				usage(use)
			}
			jsonOutput = true
		case "--count":
			if i+1 >= len(args) {
				usage(use)
			}
			i++
			n, err := strconv.Atoi(args[i])
			if err != nil || n < 1 || n > catalogSize {
				usage(use)
			}
			count = n
		default:
			usage(use)
		}
	}

	if !validRound(seed, count) {
		usage(use)
	}
	printRound(seed, count, jsonOutput)
}

func validRound(seed string, count int) bool {
	return seed != "" && len(seed) <= maxRoundSeed && !strings.ContainsFunc(seed, unicode.IsControl) && count > 0 && count <= len(content.All())
}

func printRound(seed string, count int, jsonOutput bool) {
	ids := content.RoundIDs(seed, count)
	if !jsonOutput {
		for _, id := range ids {
			fmt.Println(id)
		}
		return
	}
	type row struct {
		Goal  string `json:"goal"`
		ID    string `json:"id"`
		Name  string `json:"name"`
		Layer string `json:"layer"`
		Tier  string `json:"tier"`
	}
	rows := make([]row, 0, len(ids))
	for _, id := range ids {
		d, ok := content.DescriptionFor(id)
		if !ok {
			fmt.Fprintln(os.Stderr, "round failed: unknown challenge:", id)
			os.Exit(1)
		}
		rows = append(rows, row{Goal: d.Goal, ID: id, Name: d.Name, Layer: d.Layer, Tier: content.Tier(id)})
	}
	if err := json.NewEncoder(os.Stdout).Encode(rows); err != nil {
		fmt.Fprintln(os.Stderr, "round failed:", err)
		os.Exit(1)
	}
}
