# Troubleshooting

**Purpose:** Diagnose installation, editor integration and progress problems without losing data.

---

## First checks

Run:

```bash
praxis --version
praxis doctor
```

`doctor` checks the executable, Neovim, progress directory access and terminal availability. It reports redirected terminals for information; interactive practice needs a terminal. A failure exits non-zero and names the missing dependency.

## Installation and updates

### `Choose --standalone, --plugin or --both with --yes for unattended installation`
An unattended install has no terminal to prompt. Add `--yes` and an explicit mode, `--standalone`, `--plugin`, `--both` or `--engine-only`. When piping the installer, prompts use `/dev/tty`; run it from an interactive terminal if you want the menu.

### `Refusing to replace ...` or `Existing native plugin: ...`
Another file, symlink or Praxis package occupies a destination. The installer does not overwrite foreign files. Inspect the path, remove or move the old installation yourself, then rerun. To manage a different root safely, use `--data-dir` with an empty directory; the installer refuses roots that contain progress.

### `Missing or invalid checksum`, unsafe archive or incomplete package
The download is corrupt or the release files are mismatched. Delete the downloaded assets and retry. Manual installs must verify `checksums.txt` against both the archive and `install.sh` from the same release. Failed verification leaves no active version and does not change progress.

### `Another installation is running`
A concurrent installer holds the lock on the runtime directory. Wait for it to finish and rerun. Do not delete lock or state files manually. Stale staging directories are cleaned by failed installs; `--repair` restores managed files.

### Unsupported platform or Neovim version
Release packages target Linux x86_64 and require Neovim 0.13+. Check `uname -s`, `uname -m` and `nvim --version`. From source, confirm `go version` is 1.27.5 or newer.

### Network failures during install or update
The installer resolves the latest stable release and downloads assets from GitHub Releases with bounded retries. Verify connectivity and HTTPS access, or install a pinned `--version vX.Y.Z`. After installation, practice, repair and uninstall need no network.

## Neovim plugin

### `:Praxis` is not a command
Check that the plugin directory is on `runtimepath` and restart Neovim. With lazy.nvim use `{ "divijg19/Praxis", cmd = "Praxis" }`; do not set `lazy = false` or call `setup()`. For a manual checkout, add the repository root, not an inner directory. `plugin/praxis.lua` registers the command at startup. If Neovim warns that `:Praxis` already exists, remove the duplicate installation or runtimepath entry.

### The plugin cannot find the engine
Run `praxis doctor` in a shell, then restart Neovim. The plugin resolves the engine in this order: `PRAXIS_BIN`, the paired engine of an installer-managed package, `<managed runtime>/current/praxis`, then `praxis` on `PATH`. For plugin-only installs or plugin-manager checkouts, run `sh install.sh --engine-only --yes` or set `PRAXIS_BIN` to an absolute executable path. Plugin-only installs intentionally create no launcher.

### `Incompatible Praxis versions` or `Update the Praxis binary and plugin together`
The frontend expects protocol 1 and sends `PRAXIS_PROTOCOL=1`. Install the engine and plugin from the same release, using `sh install.sh --update --yes` or `--repair --yes` for managed installs. For manual installs, update both the binary and the plugin checkout.

### `help praxis` fails or has no tags
Managed installs generate `doc/tags` during installation and verification. Run `sh install.sh --repair --yes`. For a manual checkout, generate tags with `nvim --headless -u NONE -c 'helptags doc' -c 'qa!'` from the repository root.

### Verification needs nvim on PATH
Clean replay invokes Neovim. Install Neovim 0.13+ and make sure `nvim` resolves in the environment Neovim inherits. Restart the editor after changing `PATH`.

### The standalone launcher cannot be found
The installer prints the launcher path and warns when it is not first on `PATH`. Add its directory, normally `$HOME/.local/bin`, to your shell profile, or pass `--bin-dir`. Plugin-only installs create no launcher by design.

## Practice and progress

### `Progress is busy` / lock contention
Writers take a bounded advisory lock on `progress.json.flock`. Wait for the other Praxis process to finish and retry. The OS releases the lock on process exit. Never delete the lock file. Keep progress on a local filesystem that supports file locks.

### `This attempt was replaced or reset`
Opening the same exercise in another window, completing it elsewhere or resetting progress invalidates the old attempt token. Retry in the current window to start a fresh attempt.

### `Check permissions on the Praxis data directory`
Praxis needs read and write access to `${XDG_DATA_HOME:-$HOME/.local/share}/praxis`. Fix ownership or permissions and restart. Run `praxis doctor` to identify the failure.

### Corrupt or unsupported progress
Praxis reports the error and tries to preserve the bad file as `progress.json.corrupt` without overwriting an existing backup. Copy anything you want to keep elsewhere before recovery. `praxis reset` deletes both the progress file and the recovery copy after explicit confirmation. Progress is never migrated from v0.3.x; back it up before resetting.

### Hints or marks look unexpected
Hint previews are inert; only a second press reveals text and persists a rung. Revealed hints add key-equivalents to that attempt and clear on retry or new start. Marks are computed in Go from the verified key log, par and hinted cost; clients cannot supply them. Raw key logs are never persisted.

### Standalone differs from the plugin
Both hosts share one engine and one progress file. Standalone launches clean Neovim without your configuration. If key behavior differs only in your editor, test with `nvim --clean`. Mappings, macros and paste are not part of replayable solutions; use the edits Praxis teaches. Run `go run ./tools/verify --suite=standalone` only in a development checkout.

### Offline use and privacy
All challenge data, progress, reports and verification are local. Installation and updates download release assets; practice and reporting make no network calls. `praxis report` is read-only. To remove Praxis without touching progress, use `sh install.sh --uninstall --yes`.
