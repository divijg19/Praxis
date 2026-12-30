package main

import (
	"fmt"
	"os"
	"os/exec"

	praxis "github.com/divijg19/Praxis"
	"golang.org/x/term"
)

func interactive() bool {
	return term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd()))
}

func play(id string) error {
	if !interactive() {
		return fmt.Errorf("play requires terminal input and output; use praxis status for text")
	}
	editor, err := exec.LookPath("nvim")
	if err != nil {
		return fmt.Errorf("install Neovim 0.13 or newer and put nvim on PATH")
	}
	bin, err := os.Executable()
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "praxis-runtime-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	if err := os.CopyFS(dir, praxis.Runtime); err != nil {
		return err
	}
	// Only a fixed command crosses the Ex boundary. Paths and IDs are data.
	cmd := exec.Command(editor, "--clean", "-u", "NONE", "--noplugin", "-i", "NONE", "-n",
		"-c", `lua dofile(vim.env.PRAXIS_RUNTIME .. "/standalone.lua")`)
	cmd.Env = append(os.Environ(), "PRAXIS_RUNTIME="+dir, "PRAXIS_BIN="+bin, "PRAXIS_CHALLENGE="+id,
		"PRAXIS_DEV=", "NVIM=", "VIMINIT=", "EXINIT=")
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("standalone practice ended: %w", err)
	}
	return nil
}
