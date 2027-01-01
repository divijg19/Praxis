# Praxis

Praxis teaches Vim through short editing tasks in Neovim. Learn a technique, combine it with others and try it on a new document. Both the terminal and plugin keep practice and verified feedback local.

## Install

```bash
curl -fsSL https://github.com/divijg19/Praxis/releases/latest/download/install.sh | sh
```

The installer verifies the release checksum and asks how you want to practice:

1. **Standalone** — `praxis` in a terminal
2. **Neovim plugin** — `:Praxis` in your existing editor
3. **Both** — share progress across both (default)

It adds nothing behind your back: managed files live under `$XDG_DATA_HOME/praxis-install`, progress lives in `$XDG_DATA_HOME/praxis/v0.5`, and existing files or another native plugin are never overwritten. Run `sh install.sh --help` for unattended modes, destinations, updates, repair and uninstall. See [INSTALLATION.md](docs/INSTALLATION.md) for every option.

### Plugin managers

Praxis is a normal Neovim package at the repository root and registers `:Praxis` without loading the application at startup.

```lua
{ "divijg19/Praxis", cmd = "Praxis" }
```

Pair it with a private engine so `praxis` need not be on `PATH`:

```bash
curl -fsSL https://github.com/divijg19/Praxis/releases/latest/download/install.sh | sh -s -- --engine-only --yes
```

With an explicit binary, set `PRAXIS_BIN`. The Lua entry point is `require("praxis").open()`. No `setup()` call is required.

### Release files and source

Every GitHub Release provides `praxis-vX.Y.Z-linux-amd64.tar.gz`, `checksums.txt`, and `install.sh`. Verify and extract manually when not using the installer:

```bash
version=vX.Y.Z
base=https://github.com/divijg19/Praxis/releases/download/$version
curl -fLO "$base/praxis-$version-linux-amd64.tar.gz"
curl -fLO "$base/checksums.txt"
curl -fLO "$base/install.sh"
sha256sum -c checksums.txt
tar -xzf "praxis-$version-linux-amd64.tar.gz"
```

To build from source (Go 1.27.5+, Neovim 0.13+), run `go install ./cmd/praxis` from a checkout, or use the repository root directly on Neovim's `runtimepath`. XMake is optional. Linux amd64 is the certified target. Upgrade and uninstall preserve progress.

> **Upgrading to v0.5** starts a fresh practice record. Earlier data stays untouched. There is no importer. Reset only removes the v0.5 record and its recovery copy.

## Quick Start

Run `praxis` or `praxis play <id>` in a terminal, or `:Praxis` / `:Praxis <id>` inside Neovim. Standalone practice uses clean Neovim without your configuration. Press `q` at the root to quit or return to your previous buffer.

The shared Hub adapts to your terminal or editor split. Allow 40 columns by 12 rows for practice. Press Enter to begin with Move to the star or continue, `h` for help or `e` to explore. Begin follows the eleven Core lessons in order, skipping those already solved. After Core, practice returns to the first exercise with fewer than three solves. Earlier solves count.

In Explore, use `j`/`k` and Enter to practice. `[x]` marks exercises solved at least once. Press `f` to filter (try `core todo` or `=diw`) and `c` to clear. After a solve, Enter follows the matching exercises and returns to the filtered list at the end. Press `m` at home for a seeded Mix. Replay the same order with Enter on the final screen.

A verified result leads with the outcome and the actions you used. Press `d` for a scrollable breakdown, `q` to return, `r` to retry or Enter to continue. Inserted text and search patterns stay out of results and progress. Try the 15 Trials for realistic edits such as restoring a default port or reordering a build pipeline.

The goal and controls stay outside the exercise. Press `<leader>?` for guidance and `<leader>r` for a fresh attempt. Training and Trials offer `<leader>h` for an opt-in hint: the first press previews the cost, the second reveals the text. Run `praxis report` for a private, read-only summary of verified practice, or `praxis doctor` to check an installation.

## Documentation

- [INSTALLATION.md](docs/INSTALLATION.md): installer modes, plugin managers, destinations, offline behavior
- [TROUBLESHOOTING.md](docs/TROUBLESHOOTING.md): common failures and recovery
- [CURRICULUM.md](docs/CURRICULUM.md): what Praxis teaches
- [ARCHITECTURE.md](docs/ARCHITECTURE.md): how it is built
- [REFERENCE.md](docs/REFERENCE.md): challenge model, CLI, progress contract and frontend transport
- [TESTING.md](docs/TESTING.md): how it is verified
- [RELEASING.md](docs/RELEASING.md): release gates, artifacts and publication
- [TRACES_AND_PAR.md](docs/TRACES_AND_PAR.md): canonical solutions and verified par
- [SCORING.md](docs/SCORING.md): marks from verified runs
- [DESIGN_PRINCIPLES.md](docs/DESIGN_PRINCIPLES.md): the principles that guide curriculum decisions

## Verify

Install the pinned tools with `bash tools/install-tools.sh` (Go 1.27.5+, Linux amd64). Go tools install to `$(go env GOPATH)/bin`; prebuilt tools install to `$HOME/.local/bin`.

Put both on `PATH`, with `$HOME/.local/bin` first, then run:

```bash
export PATH="$HOME/.local/bin:$(go env GOPATH)/bin:$PATH"
go run ./tools/verify
```

XMake is optional: `xmake verify` runs the same gate. See [TESTING.md](docs/TESTING.md) for focused suites, packaging checks and development tasks.
