package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/divijg19/Praxis/internal/content"
	"github.com/divijg19/Praxis/internal/stats"
)

type destination struct {
	Goal        string `json:"goal"`
	ID          string `json:"id"`
	Name        string `json:"name"`
	Layer       string `json:"layer"`
	Tier        string `json:"tier"`
	Stage       string `json:"stage"`
	Completions int    `json:"completions"`
}

type counts struct {
	Completed int `json:"completed"`
	Total     int `json:"total"`
}

type snapshot struct {
	Protocol   int `json:"protocol"`
	Onboarding struct {
		counts
		Complete bool `json:"complete"`
	} `json:"onboarding"`
	Catalog        counts         `json:"catalog"`
	Starts         int            `json:"starts"`
	PracticeTarget int            `json:"practice_target"`
	Mastery        map[string]int `json:"mastery"`
	Next           *destination   `json:"next"`
	Review         *destination   `json:"review"`
}

func practiceStatus(p stats.Progress) snapshot {
	ids := content.IDs()
	var s snapshot
	s.Protocol = frontendProtocol
	s.PracticeTarget = stats.PracticeTarget
	s.Catalog.Total = len(ids)
	s.Mastery = map[string]int{"Unseen": 0, "Learning": 0, "Practiced": 0, "Experienced": 0}
	var lesson, practice string
	for _, id := range ids {
		entry := p.Entries[id]
		s.Mastery[stats.MasteryTier(entry)]++
		if entry.Completions > 0 {
			s.Catalog.Completed++
		}
		s.Starts += entry.Starts
		if content.Tier(id) == "core" {
			s.Onboarding.Total++
			if entry.Completions > 0 {
				s.Onboarding.Completed++
			} else if lesson == "" {
				lesson = id
			}
		}
		if practice == "" && entry.Completions < stats.PracticeTarget {
			practice = id
		}
	}
	s.Onboarding.Complete = lesson == ""
	if lesson == "" {
		lesson = practice
	}
	target := func(id string) *destination {
		if id == "" {
			return nil
		}
		d, _ := content.DescriptionFor(id)
		if d.Layer == "Trial" {
			d.Stage = ""
		}
		return &destination{Goal: d.Goal, ID: id, Name: d.Name, Layer: d.Layer, Stage: d.Stage,
			Tier: content.Tier(id), Completions: p.Entries[id].Completions}
	}
	s.Next = target(lesson)
	s.Review = target(stats.RecommendedReview(p, ids))
	return s
}

func status(structured bool) {
	s := practiceStatus(loadOrFail())
	if structured {
		if err := json.NewEncoder(os.Stdout).Encode(s); err != nil {
			fail("output", "status: "+err.Error())
		}
		return
	}
	fmt.Printf("Core: %d/%d   Challenges: %d/%d\n", s.Onboarding.Completed, s.Onboarding.Total,
		s.Catalog.Completed, s.Catalog.Total)
	if s.Next == nil {
		fmt.Println("Curriculum complete.")
	} else {
		fmt.Printf("Next: %s (%s) · %s\n", s.Next.Name, s.Next.ID, s.Next.Layer)
	}
	if s.Review != nil {
		fmt.Printf("Review: %s (%s)\n", s.Review.Name, s.Review.ID)
	}
}
