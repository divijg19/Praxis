package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/divijg19/Praxis/internal/content"
	"github.com/divijg19/Praxis/internal/stats"
)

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
