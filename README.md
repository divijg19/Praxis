# `Praxis`

Praxis teaches Vim through short, self-contained challenges: Tutorials, Training, and Trials, all inside Neovim. It is deliberate practice, not a course, and is meant to become a place you return to in order to improve.

## Install

The Go binary includes the standalone Lua frontend. The Neovim plugin is
optional for practice inside your existing editor. These instructions
use a POSIX shell, Go 1.27.4 or newer, and Neovim 0.13 (tested on Linux).

**Linux amd64 package:** download the matching `praxis-vX.Y.Z` artifact
from the tag's successful Release workflow on GitHub Actions. Unzip it into
an empty directory. With Neovim installed, run these commands there:

```bash
sha256sum -c *.tar.gz.sha256
tar -xzf *.tar.gz
cd praxis-*-linux-amd64
mkdir -p "$HOME/.local/bin"
install -m 755 praxis "$HOME/.local/bin/praxis"
export PATH="$HOME/.local/bin:$PATH"
praxis doctor
```

Stop if checksum verification fails. The package needs neither Go nor XMake.
Keep the extracted directory if using the optional `nvim` plugin below.
Upgrade both from the same archive and restart Neovim.

**From source:** install the binary from a checkout:

```bash
git clone https://github.com/divijg19/Praxis.git
cd Praxis
go install ./cmd/praxis
bin=$(go env GOBIN)
export PATH="${bin:-$(go env GOPATH)/bin}:$PATH"
praxis version
praxis doctor
praxis play
```

`doctor` may create the progress directory and removes its temporary write
probe. It leaves existing progress unchanged. A redirected terminal is
reported for information; `play` needs interactive input and output.

Make that `PATH` change persistent in your shell profile if needed. Run
`praxis` in a terminal to start. To install the optional plugin, use the same
checkout as the binary. From Neovim,
`:echo exepath('praxis')` should show the binary. You can also set `PRAXIS_BIN`
to its absolute path before launching Neovim.

**Native package (recommended):** from the repository root, add a link under
Neovim's data directory. Keep the checkout in place. If the destination already
exists, inspect it before continuing.

```bash
packages="${XDG_DATA_HOME:-$HOME/.local/share}/nvim/site/pack/local/start"
mkdir -p "$packages"
test ! -e "$packages/praxis" && ln -s "$PWD/nvim" "$packages/praxis"
```

**Alternatives:** choose just one installation method. With lazy.nvim, add
`{ dir = "/absolute/path/to/Praxis/nvim", name = "praxis", lazy = false }`
to your plugin specs. For manual setup, add
`vim.opt.runtimepath:prepend("/absolute/path/to/Praxis/nvim")` to `init.lua`.
To try the plugin without loading your config, run
`nvim --clean --cmd "set runtimepath^=./nvim"` from the checkout.

**Upgrade:** update the checkout, rerun `go install ./cmd/praxis`, and restart
Neovim. **Uninstall:** remove only the package link you created (or your plugin
entry) and the installed binary. Your progress stays in the Praxis data directory.

> **Upgrading from v0.3.x:** progress files are not migrated. Copy your old
> progress outside the data directory before running `praxis reset`; reset also
> deletes the recovery copy.

## Quick Start

Run `praxis` or `praxis play grid_rush` in a terminal. Standalone practice
uses clean Neovim without your configuration and shares local progress with
the plugin. Press `q` at the root to quit. Redirected `praxis` prints text.
With the plugin installed, open Neovim and run `:praxis`. Press `q` to leave
a challenge, then `q` at the root to return to your previous editor buffer.

Press Enter to start or continue, `h` for help or `e` to explore. One verified
solve of each Core lesson finishes onboarding. The suggested route repeats
each exercise until you have three verified solves.

In Explore, use `j` and `k` to select any exercise and Enter to practice.
`[x]` marks exercises solved at least once. Press `f` to filter (try `core todo`
or `=diw`), `c` to clear. `q` takes you back to your selection.

Press `m` at home for Mix. Enter a seed and exercise count, preview the
round, then press Enter to begin. Enter after each verified result continues
in round order. Leaving the round keeps recorded solves.

Inside a challenge, `[<leader>r]` retries. Training and Trial challenges also
offer `[<leader>h]` for an opt-in hint: the first press previews the cost, the
second reveals the text. Revealed hints add key-equivalents to that attempt's
effective key count and are cleared on retry. The default leader is `\`.

Run `praxis report` for a private, read-only summary of verified practice. It
writes nothing and produces no score or ranking. `praxis round <seed>` lists a
deterministic mix of existing challenges; it is an ungated view, not saved state.

## Documentation

- [CURRICULUM.md](docs/CURRICULUM.md): what Praxis teaches
- [ARCHITECTURE.md](docs/ARCHITECTURE.md): how it is built
- [REFERENCE.md](docs/REFERENCE.md): challenge model, CLI, stats, persistence contract
- [TESTING.md](docs/TESTING.md): how it is verified
- [TRACES_AND_PAR.md](docs/TRACES_AND_PAR.md): canonical solutions and verified par
- [SCORING.md](docs/SCORING.md): marks from verified runs
- [DESIGN_PRINCIPLES.md](docs/DESIGN_PRINCIPLES.md): the principles that guide curriculum decisions

## Verify

Install the [verification prerequisites](docs/TESTING.md#verification), including
StyLua 2.7.0 and golangci-lint, before running the full gate.

Contributors can use [XMake](https://xmake.io/) 3.1.3 for development tasks
(`xmake --help`, `xmake test`, `xmake verify`). See [Testing](docs/TESTING.md)
for setup. Installation and direct Go commands work without XMake.

```bash
go run ./tools/verify
```

## Contribute

Contributions follow the standard flow: branch, implement, run `go run ./tools/verify`, and open a pull request.
