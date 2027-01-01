// Command fixtures exports read-only exercise references for test drivers.
// It is never copied into a package or invoked from the application.
package main

import (
	"encoding/json"
	"github.com/divijg19/Praxis/internal/content"
	"github.com/divijg19/Praxis/internal/testkit"
	"os"
)

func main() {
	out := map[string]any{}
	for _, c := range content.All() {
		d, _ := content.DescriptionFor(c.ID)
		out[c.ID] = map[string]any{"description": d, "trace": testkit.Traces[c.ID]}
	}
	if err := json.NewEncoder(os.Stdout).Encode(out); err != nil {
		panic(err)
	}
}
