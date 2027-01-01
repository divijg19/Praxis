# Architecture

## Two hosts, one editor

The terminal launcher in `cmd/praxis/play.go` runs a clean Neovim with an embedded runtime. The plugin registers `:Praxis` lazily and works in the current window, opening a protective split if hiding the original buffer could discard work. Both use the same Lua modules and Go engine.

- `ui.lua` measures available cells after gutters, centers pages up to 104 columns and redraws changed rows on resize. Editing starts at the document’s natural column.
- `hub.lua`, `catalog.lua` and `round.lua` present snapshots. Moving through a list, filtering, resizing and reading Details require no engine calls.
- `challenge.lua` owns one attempt. `isolation.lua` scopes registers, search history and editor options to it. `input.lua` records typed keys while focused. A retry seeds a new undo history.
- `result.lua` renders an immutable summary and scrollable Details in their own buffers. `navigation.lua` only disposes of owned scratch buffers.

## Editor requests

`client.lua` launches one short-lived engine process asynchronously per operation. Requests carry protocol 2 over JSON on standard input. The decoder bounds input, rejects unknown fields and checks operation-specific arguments. Responses are applied to the originating buffer, window and request generation. Back remains available during verification.

Home reads progress once and derives the same recommendation as the CLI. Begin combines the exercise and new attempt token. A newer start for the same exercise supersedes the prior token. Hint previews are reads. Reveal records the highest confirmed level under the writer lock.

On a local match the frontend stops capture. Go replays the document and typed keys in clean Neovim outside the progress lock. A successful replay enters a short transaction, rechecks the attempt and records one event. Duplicate requests receive the existing receipt. After an uncertain response the client checks that receipt before offering a retry. No raw key history is needed for recovery.

## Storage and content

`internal/stats` validates the versioned document, serializes writers with an advisory file lock and replaces the file atomically. Invalid data produces a recovery screen and a best-effort exclusive backup. Reset affects only this version.

`internal/content` owns the ordered catalog, goals, outcomes, prerequisites, hints and par. The independent replay fixtures in `internal/testkit` are available to the certification harness only. `internal/verify` derives action groups from observed modes and typed keys. `internal/score` owns mark thresholds.
