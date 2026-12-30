package main

import (
	"fmt"

	"github.com/divijg19/Praxis/internal/content"
	"github.com/divijg19/Praxis/internal/stats"
)

func banner() {
	fmt.Println("Praxis")
	fmt.Println("Mastery through practice.")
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
