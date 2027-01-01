# Testing

Install pinned tools with `bash tools/install-tools.sh`. Go tools install to `$(go env GOPATH)/bin`; prebuilt tools install to `$HOME/.local/bin`. Expose both, with `$HOME/.local/bin` first, then run from the repository root:

```bash
export PATH="$HOME/.local/bin:$(go env GOPATH)/bin:$PATH"
go run ./tools/verify
```

If the installer warns about legacy prebuilt tools in `GOPATH/bin`, remove those files after confirming another installer does not manage them.

The full gate includes formatting, build, lint, Go tests, native package startup, Lua integration, attached UI, terminal hosts, replay, the learner journey and installer behavior.

## Focused checks

Use `go run ./tools/verify --suite=NAME`. A focused run is a partial check.

| Suite | Coverage |
| --- | --- |
| `format`, `lint` | Source formatting, Go checks, scripts, workflows and module loading |
| `plugin`, `lua` | Startup, navigation, privacy, isolation, retry, errors and receipt recovery |
| `ui` | Attached editor cells at narrow, wide and breakpoint sizes, light and dark backgrounds |
| `replay` | Canonical starts, goals, physical keys and par for every ID |
| `journey` | Core graduation, three verified solves per task, review, corrupt progress and missing binary |
| `standalone` | Real terminal sessions, installed plugin, shared progress, costs and matching events |
| `installer` | Interactive and unattended installation |
| `integration` | All host and installer checks |

The runner builds an isolated binary and exports external test fixtures. The terminal driver sends real keys through both hosts. The journey traverses the route through Enter, including every verified solve. No test can award progress through a release-only shortcut.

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
measure headless plugin calls, through asynchronous completion, reporting median and p95. Request
counts include only the driver's `vim.system` calls, excluding child processes.
CLI process allocations exclude child memory. Compare repeated runs on the
same machine; wall-clock timings are excluded from certification.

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
