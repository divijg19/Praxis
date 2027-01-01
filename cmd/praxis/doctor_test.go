package main

import (
	"os"
	"strings"
	"testing"

	"github.com/divijg19/Praxis/internal/stats"
)

func TestInstallation(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	if out, code := runPraxis(t, "version"); code != 0 || !strings.HasPrefix(out, "Praxis ") {
		t.Fatal(out)
	}
	if out, code := runPraxis(t, "doctor"); code != 0 || !strings.Contains(out, "Interactive terminal: false") {
		t.Fatal(out)
	}
	if _, err := os.Stat(stats.ProgressPath()); !os.IsNotExist(err) {
		t.Fatal("created progress")
	}
	if err := os.Mkdir(stats.ProgressPath(), 0700); err != nil {
		t.Fatal(err)
	}
	if out, code := runPraxis(t, "doctor"); code != 1 || !strings.Contains(out, "regular file") {
		t.Fatal(out)
	}
	t.Setenv("PATH", t.TempDir())
	if out, code := runPraxis(t, "doctor"); code != 1 || !strings.Contains(out, "Neovim") {
		t.Fatal(out)
	}
}

func TestFrontendProtocol(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("PRAXIS_PROTOCOL", "999")
	if out, code := runPraxis(t, "start", "grid_rush"); code != 1 || !strings.Contains(out, "Update") {
		t.Fatal(out)
	}
	if _, err := os.Stat(stats.ProgressPath()); !os.IsNotExist(err) {
		t.Fatal("incompatible request wrote progress")
	}
}
