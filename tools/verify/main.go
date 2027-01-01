// Command verify runs the single Praxis certification gate.
//
// It is the only release gate: build, vet, format, lint, unit/integrity tests,
// replay, and the learner journey. External binaries (golangci-lint, nvim) are
// resolved from PATH rather than pinned as module dependencies.
package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const harnessTimeout = 2 * time.Minute

func findRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("go.mod not found above working directory")
		}
		dir = parent
	}
}

type verifier struct {
	root    string
	binDir  string
	dataDir string
}

func (v *verifier) run(env []string, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Dir = v.root
	if env != nil {
		cmd.Env = env
	}
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s %s: %w", name, strings.Join(args, " "), err)
	}
	return nil
}

func (v *verifier) runHarness(env []string, name string, args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), harnessTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = v.root
	cmd.Env = env
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("%s timed out after %s", name, harnessTimeout)
		}
		return fmt.Errorf("%s %s: %w", name, strings.Join(args, " "), err)
	}
	return nil
}

func (v *verifier) shellFiles() ([]string, error) {
	files := []string{"install.sh"}
	err := filepath.WalkDir(filepath.Join(v.root, "tools"), func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".sh") {
			rel, err := filepath.Rel(v.root, path)
			if err != nil {
				return err
			}
			files = append(files, rel)
		}
		return nil
	})
	sort.Strings(files)
	return files, err
}

func (v *verifier) checkFormat() error {
	cmd := exec.Command("gofmt", "-l", ".")
	cmd.Dir = v.root
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("gofmt -l .: %w", err)
	}
	if files := strings.TrimSpace(out.String()); files != "" {
		return fmt.Errorf("unformatted files:\n%s", files)
	}
	fmt.Println("PASS: gofmt clean")
	return nil
}

func (v *verifier) checkShellFormat() error {
	files, err := v.shellFiles()
	if err != nil {
		return err
	}
	return v.run(nil, "shfmt", append([]string{"-d", "-i", "4", "-ci"}, files...)...)
}

func (v *verifier) checkShellLint() error {
	files, err := v.shellFiles()
	if err != nil {
		return err
	}
	return v.run(nil, "shellcheck", append([]string{"-x"}, files...)...)
}

// harnessEnv points the Lua harnesses at the freshly built binary and an
// isolated data directory. Existing PATH/PRAXIS_* entries are replaced rather
// than duplicated; PATH keeps its original entries after the build directory
// so helper tools remain available.
func harnessEnv(binDir, binPath, dataDir string) []string {
	env := make([]string, 0, len(os.Environ())+3)
	for _, entry := range os.Environ() {
		if strings.HasPrefix(entry, "PATH=") ||
			strings.HasPrefix(entry, "PRAXIS_BIN=") ||
			strings.HasPrefix(entry, "PRAXIS_VERIFY_DATA=") {
			continue
		}
		env = append(env, entry)
	}
	return append(env,
		"PATH="+binDir+string(os.PathListSeparator)+os.Getenv("PATH"),
		"PRAXIS_BIN="+binPath,
		"PRAXIS_VERIFY_DATA="+dataDir,
	)
}

// Use normal startup with a private home, an existing init.lua, and no
// PRAXIS_BIN or development overrides. Resolve the binary from PATH.
func (v *verifier) checkInstall() error {
	home := filepath.Join(v.dataDir, "install")
	config := filepath.Join(home, ".config", "nvim")
	packages := filepath.Join(home, ".local", "share", "nvim", "site", "pack", "local", "start")
	for _, dir := range []string{config, packages} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	if err := os.WriteFile(filepath.Join(config, "init.lua"), []byte("vim.g.existing_config = true\n"), 0o600); err != nil {
		return err
	}
	if err := os.Symlink(v.root, filepath.Join(packages, "praxis")); err != nil {
		return err
	}
	env := []string{"HOME=" + home, "PATH=" + v.binDir + string(os.PathListSeparator) + os.Getenv("PATH")}
	return v.runHarness(env, "nvim", "--headless", "-i", "NONE", "-n", "-c", "luafile tools/verify/install.lua", "-c", "cquit 1")
}

func (v *verifier) checkLua() error {
	tests, err := filepath.Glob(filepath.Join(v.root, "tools", "lua", "*_test.lua"))
	if err != nil || len(tests) == 0 {
		return fmt.Errorf("cannot discover Lua tests under %s/tools/lua", v.root)
	}
	for _, test := range tests {
		// A separate editor and progress directory per file isolate even failed overrides.
		data := filepath.Join(v.dataDir, filepath.Base(test))
		env := []string{"HOME=" + data, "XDG_DATA_HOME=" + data, "PATH=" + os.Getenv("PATH"),
			"PRAXIS_FIXTURES=" + filepath.Join(v.binDir, "..", "exercises.json"), "PRAXIS_BIN=" + filepath.Join(v.binDir, "praxis")}
		if err := v.runHarness(env, "nvim", "--headless", "-u", "NONE", "-i", "NONE", "-n",
			"-l", "tools/lua/run.lua", test); err != nil {
			return err
		}
	}
	return nil
}

func selectSuites(name string) ([]string, error) {
	integration := []string{"plugin", "lua", "ui", "standalone", "replay", "journey", "installer"}
	switch name {
	case "all", "doctor":
		return append([]string{"format", "lint", "unit"}, integration...), nil
	case "format", "lint", "bench":
		return []string{name}, nil
	case "integration":
		return integration, nil
	case "smoke":
		return []string{"unit", "plugin"}, nil
	}
	for _, suite := range integration {
		if name == suite {
			return []string{name}, nil
		}
	}
	return nil, fmt.Errorf("unknown suite %q (choose all, doctor, format, lint, bench, smoke, integration or %s)", name, strings.Join(integration, ", "))
}

func certify(name string) error {
	suites, err := selectSuites(name)
	if err != nil {
		return err
	}
	root, err := findRoot()
	if err != nil {
		return err
	}
	tools := []string{"go"}
	if name != "format" {
		tools = append(tools, "nvim")
	}
	if name == "all" || name == "doctor" || name == "format" {
		tools = append(tools, "gofmt", "stylua", "shfmt")
	}
	if name == "all" || name == "doctor" || name == "lint" {
		tools = append(tools, "golangci-lint", "shellcheck", "actionlint")
	}
	for _, tool := range tools {
		path, err := exec.LookPath(tool)
		if err != nil {
			return fmt.Errorf("required tool %q not found on PATH: %w", tool, err)
		}
		if name == "doctor" {
			fmt.Printf("%s: %s\n", tool, path)
		}
	}
	if name == "doctor" {
		return nil
	}

	tmp, err := os.MkdirTemp("", "praxis-verify-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(tmp) }()

	v := &verifier{
		root:    root,
		binDir:  filepath.Join(tmp, "bin"),
		dataDir: filepath.Join(tmp, "data"),
	}
	for _, dir := range []string{v.binDir, v.dataDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	binPath := filepath.Join(v.binDir, "praxis")
	env := harnessEnv(v.binDir, binPath, v.dataDir)
	if name != "lint" && name != "format" {
		fixtures, err := exec.Command("go", "run", "./tools/fixtures").Output()
		if err != nil {
			return err
		}
		fixturePath := filepath.Join(tmp, "exercises.json")
		if err = os.WriteFile(fixturePath, fixtures, 0600); err != nil {
			return err
		}
		env = append(env, "PRAXIS_FIXTURES="+fixturePath)
	}

	steps := []struct {
		suite, name string
		run         func() error
	}{
		{"format", "gofmt -l .", v.checkFormat},
		{"format", "stylua --check", func() error { return v.run(nil, "stylua", "--check", ".") }},
		{"format", "shfmt -d", v.checkShellFormat},
		{"lint", "go build ./...", func() error { return v.run(nil, "go", "build", "./...") }},
		{"lint", "go vet ./...", func() error { return v.run(nil, "go", "vet", "./...") }},
		{"lint", "go mod verify", func() error { return v.run(nil, "go", "mod", "verify") }},
		{"lint", "go mod tidy -diff", func() error { return v.run(nil, "go", "mod", "tidy", "-diff") }},
		{"lint", "golangci-lint run", func() error { return v.run(nil, "golangci-lint", "run") }},
		{"lint", "shellcheck", v.checkShellLint},
		{"lint", "actionlint", func() error { return v.run(nil, "actionlint") }},
		{"lint", "Neovim module loading", func() error {
			return v.runHarness(env, "nvim", "--headless", "-u", "NONE", "-i", "NONE", "-n", "-l", "tools/verify/load.lua")
		}},
		{"unit", "go test ./... -count=1", func() error { return v.run(nil, "go", "test", "./...", "-count=1") }},
		{"", "build praxis binary", func() error { return v.run(nil, "go", "build", "-o", binPath, "./cmd/praxis") }},
		{"plugin", "native package installation", v.checkInstall},
		{"bench", "frontend measurements", func() error {
			return v.runHarness(env, "nvim", "--headless", "-u", "NONE", "-i", "NONE", "-n", "--cmd", "set runtimepath^=.", "-l", "tools/verify/bench.lua")
		}},
		{"lua", "native Lua frontend tests", v.checkLua},
		{"ui", "attached Neovim UI", func() error {
			return v.runHarness(env, "nvim", "--headless", "-u", "NONE", "-i", "NONE", "-n", "-l", "tools/verify/ui.lua")
		}},
		{"standalone", "standalone terminal", func() error {
			return v.runHarness(env, "nvim", "--headless", "-u", "NONE", "-i", "NONE", "-n", "-l", "tools/verify/standalone.lua")
		}},
		{"replay", "tools/replay/replay.lua", func() error {
			return v.runHarness(env, "nvim", "--headless", "-u", "NONE", "-l", filepath.Join(root, "tools", "replay", "replay.lua"))
		}},
		{"journey", "tools/journey/journey.lua", func() error {
			return v.runHarness(env, "nvim", "--headless", "-u", "NONE", "-l", filepath.Join(root, "tools", "journey", "journey.lua"))
		}},
		{"installer", "interactive and unattended installer", func() error {
			return v.run(nil, "bash", "tools/installer/test.sh")
		}},
	}

	selected := map[string]bool{"": name != "format" && name != "lint"}
	for _, suite := range suites {
		selected[suite] = true
	}
	ran := make(map[string]bool)
	for _, step := range steps {
		if !selected[step.suite] {
			continue
		}
		ran[step.suite] = true
		fmt.Printf("=== %s ===\n", step.name)
		if err := step.run(); err != nil {
			return fmt.Errorf("%s: %w", step.name, err)
		}
		fmt.Println()
	}
	for _, suite := range suites {
		if !ran[suite] {
			return fmt.Errorf("no checks ran for %q", suite)
		}
	}
	return nil
}

func main() {
	suite := flag.String("suite", "all", "verification suite: all, doctor, format, lint, bench, smoke, integration, plugin, lua, ui, standalone, replay, journey, installer")
	flag.Parse()
	if flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	if err := certify(*suite); err != nil {
		fmt.Fprintf(os.Stderr, "FAIL: %v\n", err)
		os.Exit(1)
	}
	if *suite == "all" {
		fmt.Println("=== PRAXIS CERTIFIED: ALL CHECKS PASS ===")
	} else {
		fmt.Printf("=== PARTIAL CHECK: %s PASS ===\n", *suite)
	}
}
