# Installation

**Purpose:** Install, update and remove Praxis without touching learner progress.

---

## Requirements

- Linux x86_64 (amd64). Release binaries are certified on this target only.
- Neovim 0.13 or newer.
- For the installer: POSIX `sh`, `curl`, `tar`, `sha256sum`, `awk` and `realpath`.
- For source builds: Go 1.27.5 or newer. XMake 3.1.3 is optional.

The runtime package needs neither Go nor XMake. Progress is local and works offline after installation.

## Recommended installer

```bash
curl -fsSL https://github.com/divijg19/Praxis/releases/latest/download/install.sh | sh
```

Prompts read from `/dev/tty`, never stdin, so piping the script into `sh` is safe. On a first install the interactive menu asks:

| Choice | Result |
|---|---|
| 1 | Standalone: a `praxis` launcher and private engine |
| 2 | Neovim plugin: a native package with a private engine |
| 3 or Enter | Both (default): shares one runtime and progress |

An existing installation opens a management menu instead: check for updates, change frontends, repair, uninstall, or exit. All transitions preserve progress.

### Unattended and lifecycle options

```bash
sh install.sh --both --yes --version vX.Y.Z
sh install.sh --standalone --yes --bin-dir "$HOME/.local/bin"
sh install.sh --plugin --yes
sh install.sh --engine-only --yes
sh install.sh --update --yes
sh install.sh --repair --yes
sh install.sh --uninstall --yes
sh install.sh --help
```

Unattended installs require an explicit mode or lifecycle operation with `--yes`. The mode flags are `--standalone`, `--plugin`, `--both` and `--engine-only`. `--version vX.Y.Z` pins a release; otherwise the latest stable release is resolved. Other options:

| Option | Effect |
|---|---|
| `--bin-dir DIR` | Launcher directory; the link is `DIR/praxis` |
| `--plugin-dir PATH` | Full native package path, ending in the package name |
| `--data-dir DIR` | Private runtime root; refused if it contains or lives under progress |
| `--dry-run` | Print the plan and destinations without changing anything |
| `--yes` | Skip confirmation with an explicit mode or operation |

`--update` keeps the recorded frontend selection and installs the requested or latest version. `--repair` reinstalls the recorded version and restores managed links. `--uninstall` removes only managed links and the private runtime; it runs offline and never removes progress.

## Managed layout

| Component | Default location | Override |
|---|---|---|
| Runtime | `${XDG_DATA_HOME:-$HOME/.local/share}/praxis-install` | `PRAXIS_INSTALL_DIR`, `--data-dir` |
| Engine | `<runtime>/current/praxis` | fixed inside runtime |
| Versions | `<runtime>/versions/vX.Y.Z.<transaction>` | fixed inside runtime |
| Launcher | `${XDG_BIN_HOME:-$HOME/.local/bin}/praxis` | `--bin-dir` |
| Plugin | `<Neovim data>/site/pack/praxis/start/praxis` | `--plugin-dir` |
| Progress | `${XDG_DATA_HOME:-$HOME/.local/share}/praxis/v0.5` | fixed XDG data location |

Each version directory carries a `.praxis-managed` record containing the version, mode, launcher and package paths. The `current` link changes atomically only after checksum, archive, binary, help-tag and plugin verification succeed. `--uninstall` trusts only recorded destinations and links that point at the managed runtime. Existing foreign files and other native Praxis packages are refused rather than replaced. A lock prevents concurrent installers.

`PRAXIS_PACKAGE_DIR` points the installer at a local directory containing `checksums.txt`, `praxis-vX.Y.Z-linux-amd64.tar.gz` and `install.sh`; `--version` is then required. This supports offline package tests and mirrors the release asset layout.

## Plugin managers

Praxis uses the standard Neovim root layout: `plugin/praxis.lua`, `lua/praxis/`, and `doc/praxis.txt`. The entrypoint registers `:Praxis` and defers `require("praxis")` until invocation. There is no lowercase command and no eager initialization.

With lazy.nvim:

```lua
{
  "divijg19/Praxis",
  cmd = "Praxis",
}
```

The plugin needs an engine. Resolution order in `lua/praxis/client.lua` is:

1. `PRAXIS_BIN` when set.
2. The paired engine inside an installer-managed native package (resolved through symlinks).
3. `<managed runtime>/current/praxis` when executable.
4. `praxis` on `PATH`.

To provision only the managed engine for a plugin manager, without a launcher or native package link:

```bash
sh install.sh --engine-only --yes
```

A plugin-only install creates no `praxis` launcher. Plugin-manager checkouts therefore work without `praxis` on `PATH`.

For a manual checkout or native package outside the installer, put the repository root on `runtimepath`:

```lua
vim.opt.runtimepath:prepend("/absolute/path/to/Praxis")
```

For a manual native package, symlink the repository root under Neovim's package directory and ensure the engine is installed on `PATH` or via `PRAXIS_BIN`. The Lua API is `require("praxis").open()`; `setup()` is not required. Run `praxis help` after building from source; the release installer generates `doc/tags` automatically.

## Manual release packages

Download all three assets from the matching GitHub Release:

```bash
version=vX.Y.Z
base=https://github.com/divijg19/Praxis/releases/download/$version
mkdir -p praxis-$version
curl -fL "$base/praxis-$version-linux-amd64.tar.gz" -o "praxis-$version/praxis-$version-linux-amd64.tar.gz"
curl -fL "$base/checksums.txt" -o "praxis-$version/checksums.txt"
curl -fL "$base/install.sh" -o "praxis-$version/install.sh"
cd "praxis-$version"
sha256sum -c checksums.txt
```

Stop if verification fails. The archive contains the `praxis` binary, `plugin/`, `lua/`, `doc/`, `README.md` and `LICENSE`. The installer validates checksums, archive paths and member types, extracts without ownership changes, verifies the engine version, generates help tags, and checks that the installed plugin registers `:Praxis` lazily.

## Build from source

```bash
git clone https://github.com/divijg19/Praxis.git
cd Praxis
go install ./cmd/praxis
bin=$(go env GOBIN)
export PATH="${bin:-$(go env GOPATH)/bin}:$PATH"
praxis --version
praxis doctor
praxis play
```

`praxis doctor` checks executable identity, Neovim availability, progress access and terminal status. It may create the progress directory and removes its temporary write probe. For source-based plugin use, add the checkout root to `runtimepath` or a plugin manager spec. XMake is optional; `xmake` builds the same binary and `xmake install-tools` installs pinned development tools. Go tools install to `$(go env GOPATH)/bin`; prebuilt tools install to `$HOME/.local/bin`. Put both on `PATH`, with `$HOME/.local/bin` first, before verification.

## Upgrade, repair and removal

Update with the installer (`sh install.sh --update --yes` or the interactive menu), then restart Neovim. `--repair` restores missing or outdated managed links and files for the recorded version. `--uninstall --yes` removes the launcher, native package link and runtime directory while leaving `$XDG_DATA_HOME/praxis` untouched. To remove a manual plugin-manager install, remove that plugin spec or runtimepath entry; remove only links you created. Progress can be erased explicitly with `praxis reset`.

Version 0.5 starts with a fresh record. Earlier files remain untouched. Reset removes the current progress file and its recovery copy.
