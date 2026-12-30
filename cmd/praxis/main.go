package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/divijg19/Praxis/internal/content"
)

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
	case "version", "--version", "doctor":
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
	case "help", "--help":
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
