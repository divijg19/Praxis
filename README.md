# Praxis

Praxis teaches Vim through short, self-contained challenges: Tutorials, Training, and Trials, all inside Neovim. It is deliberate practice, not a course, and is meant to become a place you return to in order to improve.

## Install

```bash
curl -fsSL https://github.com/divijg19/Praxis/releases/latest/download/install.sh | sh
```

The installer verifies the release checksum and asks how you want to practice:

1. **Standalone** — `praxis` in a terminal
2. **Neovim plugin** — `:Praxis` in your existing editor
3. **Both** — share progress across both (default)

It adds nothing behind your back: managed files live under `$XDG_DATA_HOME/praxis-install`, progress lives in `$XDG_DATA_HOME/praxis`, and existing files or another native plugin are never overwritten. Run `sh install.sh --help` for unattended modes, destinations, updates, repair and uninstall. See [INSTALLATION.md](docs/INSTALLATION.md) for every option.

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

> **Upgrading from v0.3.x:** progress files are not migrated. Copy your old progress outside the data directory before running `praxis reset`; reset also deletes the recovery copy.

## Quick Start

Run `praxis` or `praxis play <id>` in a terminal, or `:Praxis` / `:Praxis <id>` inside Neovim. Standalone practice uses clean Neovim without your configuration. Press `q` at the root to quit or return to your previous buffer.

Press Enter to start or continue, `h` for help or `e` to explore. One verified solve of each Core lesson finishes onboarding; the suggested route repeats each exercise until three verified solves.

In Explore, use `j`/`k` and Enter to practice. `[x]` marks exercises solved at least once. Press `f` to filter (try `core todo` or `=diw`) and `c` to clear. Press `m` at home for a seeded Mix.

Inside a challenge, `<leader>r` retries. Training and Trials offer `<leader>h` for an opt-in hint: the first press previews the cost, the second reveals the text. Run `praxis report` for a private, read-only summary of verified practice, or `praxis doctor` to check an installation.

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

Install the pinned tools with `bash tools/install-tools.sh` (Go 1.27.5+, Linux amd64), then run:

```bash
go run ./tools/verify
```

XMake is optional: `xmake verify` runs the same gate. See [TESTING.md](docs/TESTING.md) for focused suites, packaging checks and development tasks.
