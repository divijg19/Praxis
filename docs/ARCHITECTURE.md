# Architecture

## Overview

```
              Praxis

          ┌─────────────┐
          │  Go Engine  │
          └──────┬──────┘
                 │
            ┌─────┬─────┐
            │           │
            ▼           ▼
      ┌──────────┐ ┌──────────┐
      │   CLI    │ │  Neovim  │
      │ (Go cmd) │ │  (Lua)   │
      └──────────┘ └──────────┘
```

One engine. Multiple frontends. Shared progression, content, scoring, and persistence.

With terminal input and output, the bare executable launches `praxis play`.
Redirected invocations retain text output. The binary embeds the root-level
frontend (`plugin/praxis.lua`, `lua/praxis/*.lua` and `doc/praxis.txt`) via
`runtime.go`, copies them to a private temporary runtime, and launches clean
Neovim with the current executable as `PRAXIS_BIN`. It passes the requested
challenge as data, inherits the terminal and progress location, and removes the
runtime on return. The installed plugin uses the same source in place.

## Go Engine

The engine is a single-module Go project under `github.com/divijg19/Praxis`.

### Package layout

| Package | Responsibility |
|---|---|---|
| `cmd/praxis` | Launch and diagnostics (`play`, `doctor`, `version`), content (`describe`, `catalog`, `round`), progress (`status`, `next`, `stats`, `report`, `reset`), attempts (`start`, `hint`, `complete`, `verify`) and `help`; `trace`/`dev mark-complete` are dev-only |
| `internal/challenge` | `Challenge` struct plus `Layer` and `Verify` constants: the core data model |
| `internal/score` | Only mark computation, from verified keys, par, and hint cost |
| `internal/verify` | Config-free clean-Neovim replay of key logs |
| `internal/content` | `All()`, `DescriptionFor()`, `metadataFor()`, `validStage()`, `IDs()`, `RoundIDs()`, `Exists()`, `LayerFor()`, `HintCount`/`HintCost`/`HintCostThrough`/`HintText`, `ValidateAll()`: challenge registry, deterministic seeded views, authored hint ladders, and curriculum metadata |
| `internal/stats` | `Stats`/`Event`, `Load`, `Save`, `Start`, `RevealHint`/`RevealedHintLevel`, `Complete`: sole owner of progress aggregates, revealed hint state, and review selection |

### Ownership notes

- **`internal/stats`** is the only package that computes progress, mastery
  tiers, and review recommendations, and the only owner of the versioned JSON
  file and its validation. It also owns revealed hint state: `RevealHint`
  persists the highest rung, `Start` clears it, and the persisted level is the
  only authority for hint cost when `complete`/`verify` derive marks.
  `cmd/praxis` (`stats` command) is the **sole CLI renderer** of that data.
- **`internal/content`** owns challenge-model validity: `validate()` defines
  it, `ValidateAll()` runs it at CLI startup, and `TestValidateAll` enforces it
  in the gate.
- **Status contract:** `praxis status --json` reads one progress snapshot for
  onboarding and the Hub. Lua validates counts and destinations, treating an
  explicit null next challenge as completion. Text `stats` remains a CLI view.

### Data flow

```
User request (CLI)
    |
    v
cmd/praxis/main.go
    |
    ├── internal/content.All()      →  challenge.Challenge[]
    ├── internal/content.DescriptionFor(id)  →  (Description, bool)
     ├── internal/content.metadataFor(id)  →  content.Metadata{Concept, Context, Stage}
    ├── internal/stats.Load()       →  Progress
    |
    v
stdout (CLI response)
```

### The `Challenge` struct

```go
type Challenge struct {
    ID         string      // stable public identifier, never changes
    Name       string      // display name, may evolve
    Verify     string      // "cursor", "buffer", or "composite"
    Target     string      // for cursor: the character to navigate to
    Content    []string    // buffer content lines
    Result     []string    // for buffer/composite: target buffer state
    Layer      string      // "Tutorial", "Training", or "Trial"
    Hints      []Hint      // authored, opt-in ladder; Text is json:"-"
}

type Hint struct {
    Text string `json:"-"` // never serialized or shown in the challenge buffer
    Cost int    `json:"cost"`
}
```

### Curriculum Metadata

Challenge distribution across stages and layers. Enforced by tests in `internal/content/content_test.go`.

#### Stage taxonomy

| Stage | Purpose | Primitives | Tutorial Challenges |
|---|---|---|---|
| Movement | cursor control | h, j, k, l, UTF-8 navigation | 2 |
| Search | target acquisition | f, w, j, /, ?, ; | 6 |
| Structural Navigation | semantic movement | %, ), i(, a(, i", a", } | 7 |
| Editing | mutation | x, r, ~, dw, ciw, dd, d$, . | 8 |
| Text Objects | scoped mutation | diw, daw, di(, da(, di", da", ci(, ci", ca" | 9 |
| Registers | memory | yy, p, P, "a, "ap | 4 |

> The Tutorial layer has 11 Core and 25 Additional Lessons. The full per-stage distribution across all layers is below.

#### Layer taxonomy

| Layer | Purpose (contract) | Scaffolding | Challenges |
|---|---|---|---|
| Tutorial (Core) | teach the essentials; finish onboarding | instruction-led, ordered | 11 |
| Tutorial (Additional Lessons) | teach more (internally the `optional` tier) | instruction-led, free | 25 |
| Training | never teaches mechanics; refines fluency | combine primitives | 10 |
| Trial | integrate; solve your own way | select composition | 5 |

#### Distribution matrix

```
                     Tutorial  Training  Trial  Total
Movement             2         0         0      2
Search               6         0         0      6
Structural Nav       7         0         0      7
Editing              8         3         2      13
Text Objects         9         4         3      16
Registers            4         3         0      7
Total                36        10        5      51
```

#### DerivedFrom lineage

Trials declare the Training challenges they derive from:

| Trial | DerivedFrom | Composition tested |
|---|---|---|
| trial_find_delete | find_diw_combo | f + diw |
| trial_find_change | find_ca_quote_combo | preserve delimiters with ci" |
| trial_dot_repeat | dw_dot_combo | dw + . |
| trial_delete_choice | find_diw_combo, find_daw_combo | diw vs daw |
| trial_repeat_choice | dw_dot_combo, ciw_dot_combo | . vs re-execute |

Enforced by `TestTrialIntegrity` (distinct Training parents) and
`TestDerivedFromAcyclic` (no cycles). `TestCompositePrerequisitesCovered`
checks each authored composition against Tutorial coverage and the trace.

## Neovim Frontend (Lua)

The repository uses the standard Neovim root layout: `plugin/`, `lua/` and `doc/`. At startup `plugin/praxis.lua` only registers `:Praxis` with `nargs = "?"`, sets `vim.g.loaded_praxis`, and warns instead of replacing an existing command. The application is imported on invocation through `require("praxis").open()`. The Lua API is `require("praxis").open()`; there is no `setup()` call and no eager module initialization. Canonical entry points are `praxis` in a terminal, `:Praxis` in Neovim, and `require("praxis").open()` in Lua. No plugin manager is required when the repository root is on `runtimepath`, and the installer links the root directly into Neovim's native package directory.

### Module layout

| Module | Surface | Responsibility |
|---|---|---|
| `init.lua` | none | Command registration, dispatch, availability, recovery and orphan cleanup |
| `challenge.lua` | Practice | Challenge lifecycle: open, verify, autocmds, result, retry, invalid-id recovery |
| `ui.lua` | none | Owned buffers, decoration, page-local Back, hints and recovery |
| `round.lua` | Mix | Preview and continue an in-memory ordering from `praxis round` |
| `client.lua` | none | Engine resolution, CLI transport, protocol and list validation |
| `navigation.lua` | none | Host exit, view restoration and scratch-buffer handoff |
| `input.lua` | none | Physical key capture and replay state |
| `hub.lua` | Arrival and progress | Welcome, practice direction, progress, review, Help and root navigation |
| `catalog.lua` | Explore | Map selectable rows to stable IDs from `praxis catalog --progress` and restore the selected row on Back |

### Practice Surface (challenge.lua)

`client.lua` resolves the engine in order: `PRAXIS_BIN`, the paired engine of
an installer-managed package (through realpath), the managed runtime's
`current/praxis`, then `praxis` on `PATH`. It runs the CLI with `vim.system`,
separate stdout and stderr, and a bounded wait. Structured errors provide
recovery guidance for missing dependencies, permissions, lock contention and
superseded attempts.

The frontend requests structured `hint --json` responses and validates the
rung and cost against the challenge description before arming confirmation.
Go persists reveals and computes the cost used for marks. Typed input between
hint presses invalidates confirmation without adding UI controls to replay.

- Fetch challenge data from the `praxis` CLI binary
- Create buffer with challenge content
- Set up autocmds for validation:
  - `CursorMoved`: cursor challenges (target reached check)
  - `TextChanged`: buffer challenges (buffer matches result)
   - `InsertLeave`: check the final edit after returning to Normal mode
- Checks `state.verify` to decide which autocmd behavior to enable:
  - `"cursor"` → modifiable=false, CursorMoved listener, target check
   - `"buffer"` → modifiable=true, TextChanged + InsertLeave listeners, Normal-mode buffer comparison via `check_buffer()`
   - `"composite"` → same as buffer; success is decided by clean replay
- Uses `byte_to_char()` normalization for multi-byte content:

```lua
function byte_to_char(line, bytecol)
    return vim.fn.strchars(string.sub(line, 1, bytecol))
end
```

Converts Neovim's 0-indexed byte column to a 0-indexed character column. Critical for multi-byte content (UTF-8 Greek, emoji, etc.).

### Reflection (input.lua + challenge.lua)

- Ephemeral per-challenge state (`state` table): captured keys, target, verify mode
- On completion, `render_result()` sends the key log to `praxis complete`; Go verifies it in a clean Neovim and persists only verified results
- `internal/verify` owns replay, `internal/score` owns marks, `internal/stats` owns aggregates

See [REFERENCE.md](./REFERENCE.md) for the surface-by-surface walkthrough
(onboarding, hub, result screen) and the full external interface contract
table.

### Runtime Loop

A challenge is a scratch (`nofile`) buffer. Windows can show independent
surfaces. The loop:

1. A direct ID, home action, Catalog selection or Mix starts `challenge.open`.
2. `praxis start <id> --json` records a start and returns its token and
   description in one request. The frontend renders
   `content`, and arms an autocmd: `CursorMoved` for cursor challenges,
   or `TextChanged` / `InsertLeave` for buffer / composite challenges.
3. `vim.on_key` captures input in the active challenge buffer and window.
   Leaving either ends the attempt. Returning offers retry or back without
   recording more input. On a goal match, capture stops.
4. `complete_challenge()` moves from active to verifying before sending keys
   once to `praxis complete`, which replays them in a
   config-free Neovim and returns a verdict. Only verified runs are persisted.
   The buffer is replaced with a result card showing provenance for every value.
5. Only a verified result with valid measurements enables `r` to retry and
   `<Enter>` to continue via `praxis next` or the current round. Failed verification, interruption
   and failed retries offer `<leader>r` and `q` (Back). Capture resumes only
   after a successful start.

At the root, `q` exits a standalone session or restores the plugin window's
original buffer and view. Each window tracks its own origin. If hiding a user
buffer could discard it, Praxis opens a temporary split and closes that split
on return. Re-entry collects hidden owned buffers and preserves Praxis screens
still visible in other windows or tabs.

`ui.create_buffer` sets `b:praxis_owned` and suffixes conflicting names
("Praxis 2"). Cleanup requires both the ownership marker and `nofile` type.
Unrelated scratch buffers and files keep their contents and names.
