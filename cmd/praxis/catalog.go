package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/divijg19/Praxis/internal/content"
	"github.com/divijg19/Praxis/internal/stats"
)

const catalogUsage = "praxis catalog [--ids|--core|--json|--progress]"

func catalog(flag string) {
	if flag == "--json" || flag == "--progress" {
		var progress stats.Progress
		if flag == "--progress" {
			progress = loadOrFail()
		}
		type row struct {
			Goal        string `json:"goal"`
			Guidance    string `json:"guidance,omitempty"`
			ID          string `json:"id"`
			Name        string `json:"name"`
			Layer       string `json:"layer"`
			Tier        string `json:"tier"`
			Stage       string `json:"stage"`
			Concept     string `json:"concept"`
			Par         int    `json:"par"`
			Completions *int   `json:"completions,omitempty"`
			Completed   bool   `json:"completed,omitempty"`
		}
		rows := make([]row, 0, len(content.All()))
		for _, c := range content.All() {
			d, _ := content.DescriptionFor(c.ID)
			if c.Layer == "Trial" {
				d.Concept = ""
				d.Stage = ""
			}
			var solves *int
			if flag == "--progress" {
				count := progress.Entries[c.ID].Completions
				solves = &count
			}
			rows = append(rows, row{
				Goal: c.Goal, Guidance: c.Guidance, Completions: solves,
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
