# Testing

**Purpose:** How is Praxis verified?

---

## Categories

Every test belongs to exactly one category.

| Category        | Purpose                                  | Where |
| --------------- | ---------------------------------------- | ----- |
| Correctness     | Individual behavior of a unit or command  | `internal/**/*_test.go` |
| Integrity       | Curriculum invariants (IDs, reachability, acyclicity) | `internal/content/*_test.go` |
| Regression      | Prevent previously-fixed bugs from returning | `internal/**/*_test.go` |
| Replay          | Curriculum correctness, end-to-end content | `tools/replay/replay.lua`, `tools/verify/main.go` |
| Learner Journey | End-to-end experience, real product       | `tools/journey/journey.lua`, `tools/verify/main.go` |

Replay validates **content correctness**. The learner journey validates the **experience** (navigation, recovery, solving, completion). They are different layers; both must pass.

---

## Correctness

Unit-level behavior: `start`, `complete`, `verify`, `next`, `stats`, `report`, `round`, `describe`, `reset`, mastery and review selection, and mark computation.

Run:

```bash
go test ./...
```

## Integrity

Curriculum-wide invariants. If these fail, the product is fundamentally broken:

- unique challenge IDs
- curriculum reachability (`praxis next` walks every challenge)
- `DerivedFrom` acyclicity (no cycles)
- distinct Training parents for each Trial, and Tutorial coverage of every
  operation in the authored Training and Trial traces
- every target and result exists
- authored hints: ladder size/cost/text rules, no Tutorial hints, no trace or
  result leakage, and no hint text in serialized `Description`
- documentation contract: every backticked `praxis` command in tracked docs
  exists, every help command is documented, cited test names and source files
  exist, and no stale invocation name or retired command reference appears in
  docs or source

Content invariants live in `internal/content/integrity_test.go` and
`internal/content/audit_test.go`; documentation
guards live in `cmd/praxis/docs_guard_test.go`. Neither may be removed.

## Regression

Behavior that once broke and must stay fixed. Each has a dedicated regression test. Examples:

- no two challenges share an ID
- `describe` on an unknown id returns a clean error (not a crash)
- corrupted, missing, or unsupported-version `progress.json` degrades gracefully
- hint preview is inert, client-supplied hint fields are ignored, revealed hints
  are non-retroactive and cleared on `start`, and the journey drives a real
  two-press `<Leader>h` preview→reveal, cancellation, failed requests,
  exhaustion and verified marks after both rungs

## Replay

Checks every catalog challenge by rendering it in a scratch buffer, executing
its canonical Vim trace, and checking the goal state and captured keys.

```bash
# Requires PRAXIS_BIN, PRAXIS_DEV=1, and a clean Neovim.
# Prefer `go run ./tools/verify`, which sets all of this up.
PRAXIS_DEV=1 nvim --headless -u NONE -l tools/replay/replay.lua
```

## Learner Journey

`xmake test-lua` discovers `tools/lua/*_test.lua` in filename order. Each
file runs in a new Neovim with private progress, production commands and a
fresh plugin. `run.lua` supplies `check`, `press` and `screen`, rejects empty
files and checks listener and window cleanup. Injected completion responses
cover rejected, lost and malformed verdicts, duplicate goal events and failed
retries. Real solves exercise recovery and Continue.

Executes the real product, namely `:Praxis`, `:Praxis <id>`, and real keystrokes, from first launch to completion and back. It validates recovery paths, voice, and navigation. It runs inside `go run ./tools/verify` as one command covering all five test categories.

```bash
PRAXIS_DEV=1 nvim --headless -u NONE -l tools/journey/journey.lua
```

---

## Verification

Linux amd64 CI runs Go tests and integration journeys with Go 1.27.x
(`check-latest: true`) and minimum Neovim 0.13.0 in one job, then the full
gate with stable Neovim in a parallel job. Release tags reuse the same
validation workflow before packaging. Other OS/architecture combinations are
unverified.

```bash
go run ./tools/verify
```

Runs format checks (`gofmt`, `stylua`, `shfmt`), `go build`, `go vet`,
`go mod verify`, `go mod tidy -diff`, `golangci-lint`, `shellcheck`,
`actionlint`, Go tests, plugin/lua/ui load suites, standalone journeys,
replay of the entire catalog, the learner journey, and installer
certification including interactive pseudo-terminal scenarios. Any failed
check stops the gate with a non-zero exit. This is the single command to
verify all five categories, namely Correctness, Integrity, Regression, Replay,
and Learner Journey, before committing.

Install the pinned tools with `bash tools/install-tools.sh` and ensure
`$(go env GOPATH)/bin` is on `PATH`. It installs golangci-lint 2.16.0,
actionlint 1.7.12, StyLua 2.7.0, ShellCheck 0.12.0, shfmt 3.15.0 and XMake
3.1.3. Neovim 0.13+ is also required. The gate builds one `praxis` binary into
a temporary directory for integration tests.

`xmake fmt-check` checks Go, Lua and shell formatting without writing files.
`xmake fmt` rewrites all three in place.
Editors should use `stylua.toml` (Lua 5.1 syntax shared with Neovim's LuaJIT).
`xmake lint` builds and checks Go modules, runs Go and shell linters, checks
workflows with actionlint, compiles Lua harnesses, and requires all frontend
modules inside Neovim. Direct suite names are `format` and `lint`.

### Developer tasks

`TestProcessLock` coordinates separate processes to exercise contention,
an artificially aged live lock, exit without unlock, and exact write counts.
`TestSupersededAttempt` checks stale reveals, completion and reset.

Install XMake 3.1.3 (included by `tools/install-tools.sh`) to match CI, or use Go directly.
Run `xmake --help` from the repository root for available tasks. Ensure
`GOBIN` (default `$(go env GOPATH)/bin`) is on `PATH`.

| Task | Equivalent operation |
|---|---|
| `xmake` | `go build -o praxis ./cmd/praxis` (`praxis.exe` on Windows) |
| `xmake run` | `go run ./cmd/praxis` |
| `xmake test` | `go test ./... -count=1` |
| `xmake race` | `go test -race ./...` |
| `xmake verify`, `xmake certify` | `go run ./tools/verify` |
| `xmake install-tools` | `bash tools/install-tools.sh` (pinned Go, format, lint and shell tools) |
| `xmake clean` | Remove the root CLI binary |

XMake stores local configuration in `.xmake/`. CI checks build and cleanup,
then runs the Go verifier directly. Release binaries are built with Go.

`xmake doctor` locates certification tools on `PATH`. `xmake coverage`
reports Go statement coverage per package. Child CLI executions are outside
the test process and do not contribute to those counts. `xmake smoke` runs uncached Go
tests and a native package startup check. For focused integration checks:

| Task | `go run ./tools/verify --suite=…` |
|---|---|
| `xmake test-plugin` | `plugin` (native package startup) |
| `xmake test-lua` | `lua` (isolated frontend tests) |
| `xmake test-ui` | `ui` (attached Neovim screens at 40×12, 60×24, 80×24, 120×40 and 160×16) |
| `xmake test-tui` | `standalone` (terminal journeys through both hosts and comparison of every recorded solve) |
| `xmake test-replay` | `replay` (canonical solutions) |
| `xmake test-journey` | `journey` (learner paths and typed solutions) |
| `xmake test-installer` | `installer` (unattended, ownership, transition, failure and PTY interactive installer tests) |
| `xmake test-integration` | `integration` (all integration suites sharing one temporary binary) |

`doctor` and `smoke` are also suite names. Only the default `all` certifies a
release. For local iteration, run focused suites such as
`xmake test-journey` or `xmake test-installer`.

`xmake dev` launches standalone practice with temporary progress that is
deleted on exit. `xmake run` uses your ordinary progress.

The UI suite drives a second editor via Neovim RPC, reads rendered cells and
checks for unexpected hit-enter prompts during practice, hints, resize,
verification, interruption and recovery. It uses private progress per size.
`tools/verify/install.lua` also checks normal Neovim startup in a private home
with an existing `init.lua`, a native package link, and the binary on `PATH`.
It types `:Praxis` with and without a challenge ID.

`tools/verify/standalone.lua` runs the packaged binary outside the checkout
and opens the native plugin in a separate editor with the same private progress.
It checks navigation, resize, hints, retries, interruption, rejected input and
corrupt progress recovery. Only the driver requests development traces. It
types each solution in both hosts and compares the verified events, including
key counts, marks and hint costs. Run `go run ./tools/verify --suite=standalone`
for this check alone.

`tools/installer/test.sh` certifies `install.sh` offline: unattended mode
validation, standalone and plugin-only installs without `praxis` on `PATH`,
all six frontend transitions, update/repair ownership refusal, checksum
failure cleanup, dry-run and engine-only plugin-manager use, plus real
pseudo-terminal menus, piped source, cancellation, Ctrl-C and progress
preservation.

The tag workflow runs `bash tools/package.sh "$GITHUB_REF_NAME" dist` on
Linux. It tests the extracted executable, version, CLI help, doctor, lazy
packaged plugin and standalone certification before publishing the tarball,
`checksums.txt` and `install.sh` as a public GitHub Release with build
provenance attestation. CI runs the same packaging step with
`--layout-only`, since the full standalone suite already runs in the gate.
See [RELEASING.md](./RELEASING.md) for the full release flow.

---

## Benchmarks

For optional performance measurements run `xmake bench`, or individually:

- `xmake bench-cli`: `go test ./cmd/praxis -run='^$' -bench=. -benchmem -benchtime=500ms`
- `xmake bench-frontend`: `go run ./tools/verify --suite=bench`

The frontend harness takes ten samples per action with temporary progress.
Startup measures a real terminal through visible home controls. Other actions
measure headless plugin calls, including synchronous CLI requests. Request
counts include only the driver's `vim.system` calls, excluding child processes.
CLI process allocations exclude child memory. Compare repeated runs on the
same machine; wall-clock timings are excluded from certification.

On a Linux amd64 i5-1035G1 with Neovim 0.13.0, `xmake bench-frontend`
measured a 4.40 ms median open in v0.4.43 and 2.73 ms with the combined
start response (ten samples each). The reproducible contract is one CLI
request instead of two; hardware and progress size affect elapsed time.

## Release Procedure

1. **Verify**: run `go run ./tools/verify`. It runs build, lint, format, vet, tests, replay, and journey. All checks must pass.
2. **Build**: run `go build ./...` so all packages compile.
3. **Documentation**: if content changed, update the relevant doc under `docs/` (the challenge catalog is available at runtime via `praxis catalog`).
4. **Stage**: stage only the intended files. Review the staged diff, run `git diff --cached --check` and `go test -race ./...`.
5. **Commit**: make one commit with a versioned title, categorized changes, verification, and a discipline section.
6. **Review**: push the working branch alone. Open one PR against `main` with exactly that commit and its title. Verify the head, wait for all checks to pass, then submit one `COMMENTED` review containing only the exact commit title.
7. **Merge**: merge the reviewed head using a merge commit. Verify the PR merge SHA against `origin/main`, its second parent against the reviewed head and its tree against the certified tree.
8. **Sync**: fast-forward the working branch to merged `main` and push it.
9. **Tag**: tag that merge SHA and push only the version tag. Verify both remote branches and the tag agree. Wait for the Release workflow to validate, package, attest, publish and publicly install the release; verify the three assets, provenance and public install before stopping. Do not create issues. See [RELEASING.md](./RELEASING.md).

Every release follows the same process. Do not skip steps.
