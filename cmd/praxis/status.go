package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/divijg19/Praxis/internal/content"
	"github.com/divijg19/Praxis/internal/stats"
)

type destination struct {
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
	s.Onboarding.Completed, s.Onboarding.Total = tutorialProgress(p)
	s.Onboarding.Complete = s.Onboarding.Completed == s.Onboarding.Total
	s.Catalog.Total = len(ids)
	s.Mastery = stats.MasteryDistribution(p, len(ids))
	for _, id := range ids {
		entry := p.Entries[id]
		if entry.Completions > 0 {
			s.Catalog.Completed++
		}
		s.Starts += entry.Starts
	}
	target := func(id string) *destination {
		if id == "" {
			return nil
		}
		d, _ := content.DescriptionFor(id)
		return &destination{ID: id, Name: d.Name, Layer: d.Layer, Stage: d.Stage,
			Tier: content.Tier(id), Completions: p.Entries[id].Completions}
	}
	s.Next = target(stats.NextChallenge(p, ids))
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
