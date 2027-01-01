package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"time"

	"github.com/divijg19/Praxis/internal/content"
	"github.com/divijg19/Praxis/internal/stats"
)

// Set by the tag build. Local builds use the Go module and VCS metadata.
var version string

func buildVersion() string {
	label := version
	if label == "" {
		label = "development"
		if info, ok := debug.ReadBuildInfo(); ok {
			if info.Main.Version != "" && info.Main.Version != "(devel)" {
				label = info.Main.Version
			}
		}
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, s := range info.Settings {
			switch s.Key {
			case "vcs.revision":
				label += fmt.Sprintf(" %.12s", s.Value)
			case "vcs.modified":
				if s.Value == "true" {
					label += " (modified)"
				}
			}
		}
	}
	return fmt.Sprintf("Praxis %s %s/%s %s protocol=%d", label, runtime.GOOS, runtime.GOARCH, runtime.Version(), frontendProtocol)
}

func doctor() error {
	if err := content.ValidateAll(); err != nil {
		return err
	}
	bin, err := os.Executable()
	if err != nil {
		return err
	}
	fmt.Println("Executable:", bin)
	fmt.Println("Interactive terminal:", interactive())
	editor, err := exec.LookPath("nvim")
	if err != nil {
		return fmt.Errorf("install Neovim 0.13 or newer and put nvim on PATH")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := exec.CommandContext(ctx, editor, "--clean", "--headless", "-u", "NONE", "-i", "NONE", "-n", "-c", `if !has('nvim-0.13') | cquit | endif`, "-c", "qa!").Run(); err != nil {
		return fmt.Errorf("%s: could not start Neovim 0.13 or newer: %w", editor, err)
	}
	fmt.Println("Compatible Neovim:", editor)
	file := stats.ProgressPath()
	fmt.Println("Progress:", file)
	dir := filepath.Dir(file)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	if info, err := os.Stat(file); err == nil {
		if !info.Mode().IsRegular() {
			return fmt.Errorf("expected a regular file: %s", file)
		}
		f, err := os.Open(file)
		if err != nil {
			return err
		}
		if err := f.Close(); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	probe, err := os.CreateTemp(dir, ".doctor-*")
	if err != nil {
		return err
	}
	closeErr := probe.Close()
	if err := os.Remove(probe.Name()); err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	fmt.Println("Progress directory writable. Use praxis play from a terminal.")
	return nil
}
