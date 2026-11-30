package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

// Documentation guards keep shipped docs and source from drifting away from
// the CLI. They read only local files and the built binary; no network access.
var (
	docCommandRE  = regexp.MustCompile("`praxis ([a-z][a-z0-9-]*)")
	helpCommandRE = regexp.MustCompile(`(?m)^  praxis ([a-z][a-z0-9-]*)`)
	docTestRE     = regexp.MustCompile("`(Test[A-Za-z0-9_]+)`")
	docFileRE     = regexp.MustCompile("`((?:cmd|internal|nvim|tools)/[A-Za-z0-9_./-]+\\.(?:go|lua|md))`")
)

func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate test source")
	}
	return filepath.Join(filepath.Dir(file), "..", "..")
}

func docFiles(t *testing.T) []string {
	t.Helper()
	root := repoRoot(t)
	files := []string{filepath.Join(root, "README.md")}
	matched, err := filepath.Glob(filepath.Join(root, "docs", "*.md"))
	if err != nil {
		t.Fatal(err)
	}
	if len(matched) == 0 {
		t.Fatal("no documentation files found")
	}
	return append(files, matched...)
}

func helperLabel(root, path string) string {
	if rel, err := filepath.Rel(root, path); err == nil {
		return rel
	}
	return path
}

// allowedCommands derives public commands from `praxis help` and adds the
// small stable internal set; a new public command only needs a help line.
func allowedCommands(t *testing.T) map[string]bool {
	t.Helper()
	out, code := runPraxis(t, "help")
	if code != 0 {
		t.Fatalf("praxis help exit %d: %s", code, out)
	}
	allowed := map[string]bool{"help": true, "describe": true, "trace": true, "dev": true}
	for _, match := range helpCommandRE.FindAllStringSubmatch(out, -1) {
		allowed[match[1]] = true
	}
	return allowed
}

func TestDocsCommandReferencesExist(t *testing.T) {
	allowed := allowedCommands(t)
	for _, file := range docFiles(t) {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, match := range docCommandRE.FindAllStringSubmatch(string(data), -1) {
			if !allowed[match[1]] {
				t.Errorf("%s references unknown command %q", helperLabel(repoRoot(t), file), match[1])
			}
		}
	}
}

func TestHelpCommandsDocumented(t *testing.T) {
	root := repoRoot(t)
	data, err := os.ReadFile(filepath.Join(root, "docs", "REFERENCE.md"))
	if err != nil {
		t.Fatal(err)
	}
	documented := map[string]bool{}
	for _, match := range docCommandRE.FindAllStringSubmatch(string(data), -1) {
		documented[match[1]] = true
	}
	out, code := runPraxis(t, "help")
	if code != 0 {
		t.Fatalf("praxis help exit %d: %s", code, out)
	}
	for _, match := range helpCommandRE.FindAllStringSubmatch(out, -1) {
		if !documented[match[1]] {
			t.Errorf("help command %q is not documented in REFERENCE.md", match[1])
		}
	}
}

func TestDocCommandTableHasNoUnknown(t *testing.T) {
	allowed := allowedCommands(t)
	data, err := os.ReadFile(filepath.Join(repoRoot(t), "docs", "REFERENCE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		if !strings.HasPrefix(line, "| `praxis") {
			continue
		}
		for _, match := range docCommandRE.FindAllStringSubmatch(line, -1) {
			if !allowed[match[1]] {
				t.Errorf("REFERENCE.md CLI table lists unknown command %q", match[1])
			}
		}
	}
}

func TestDocTestReferencesExist(t *testing.T) {
	root := repoRoot(t)
	defined := map[string]bool{}
	for _, dir := range []string{"cmd", "internal", "tools"} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), "_test.go") {
				return nil
			}
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
			if err != nil {
				return err
			}
			for _, decl := range file.Decls {
				if fn, ok := decl.(*ast.FuncDecl); ok && strings.HasPrefix(fn.Name.Name, "Test") {
					defined[fn.Name.Name] = true
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, path := range docFiles(t) {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(data), "\n") {
			for _, match := range docTestRE.FindAllStringSubmatch(line, -1) {
				if !defined[match[1]] {
					t.Errorf("%s:%d references missing test %s", helperLabel(root, path), i+1, match[1])
				}
			}
		}
	}
}

func TestDocFileReferencesExist(t *testing.T) {
	root := repoRoot(t)
	for _, path := range docFiles(t) {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(data), "\n") {
			for _, match := range docFileRE.FindAllStringSubmatch(line, -1) {
				target := filepath.Join(root, filepath.FromSlash(match[1]))
				info, err := os.Stat(target)
				if os.IsNotExist(err) {
					t.Errorf("%s:%d references missing file %s", helperLabel(root, path), i+1, match[1])
				} else if err != nil {
					t.Fatal(err)
				} else if info.IsDir() {
					t.Errorf("%s:%d references directory as file %s", helperLabel(root, path), i+1, match[1])
				}
			}
		}
	}
}

func TestNoStaleInvocationNames(t *testing.T) {
	patterns := []struct {
		name string
		re   *regexp.Regexp
	}{
		{"uppercase :Praxis", regexp.MustCompile(`:Praxis\b`)},
		{`vim.cmd("Praxis`, regexp.MustCompile(`vim\.cmd\("Praxis`)},
		{`create_user_command("Praxis`, regexp.MustCompile(`create_user_command\("Praxis`)},
		{"praxis record", regexp.MustCompile("`praxis record\\b")},
		{"praxis attempt", regexp.MustCompile("`praxis attempt\\b")},
	}
	root := repoRoot(t)
	files := docFiles(t)
	lua, err := filepath.Glob(filepath.Join(root, "nvim", "lua", "praxis", "*.lua"))
	if err != nil {
		t.Fatal(err)
	}
	goFiles, err := filepath.Glob(filepath.Join(root, "cmd", "praxis", "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	files = append(files, lua...)
	files = append(files, goFiles...)
	for _, file := range files {
		// The guard's own pattern literals are not stale invocations.
		if filepath.Base(file) == "docs_guard_test.go" {
			continue
		}
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(data), "\n") {
			for _, pattern := range patterns {
				if pattern.re.MatchString(line) {
					t.Errorf("%s:%d contains stale %s: %s", helperLabel(repoRoot(t), file), i+1, pattern.name, line)
				}
			}
		}
	}
}
