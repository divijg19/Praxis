package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/divijg19/Praxis/internal/content"
	"github.com/divijg19/Praxis/internal/stats"
)

func nextID() string {
	item := practiceStatus(loadOrFail()).Next
	if item == nil {
		return ""
	}
	return item.ID
}

func next() {
	id := nextID()
	if id != "" {
		fmt.Println(id)
	}
}

func reset(confirmed bool) {
	if !confirmed {
		fmt.Print("This will erase v0.5 progress and its recovery backup.\n\nType RESET to continue: ")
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
	for id, entry := range p.Entries {
		entry.Attempt = ""
		p.Entries[id] = entry
	}
	for i := range p.Events {
		p.Events[i].Attempt = ""
	}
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
