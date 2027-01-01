package main

import (
	"fmt"
	"os"

	"github.com/divijg19/Praxis/internal/content"
)

const frontendProtocol = 2

func main() {
	if expected := os.Getenv("PRAXIS_PROTOCOL"); expected != "" && expected != fmt.Sprint(frontendProtocol) {
		fail("protocol", "Update the Praxis binary and plugin together.")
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
		if len(os.Args) != 2 {
			usage("praxis help")
		}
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
	case "editor":
		if len(os.Args) != 2 {
			usage("invalid editor request")
		}
		editor()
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
