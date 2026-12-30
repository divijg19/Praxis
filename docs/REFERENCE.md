# Reference

## Challenge Model

### Struct

Every challenge is defined in `internal/content/content.go` as part of the `All()` function:

```go
challenge.Challenge{
    ID:      "unique_identifier",
    Name:    "Display Name",
    Verify:  "cursor",         // "cursor", "buffer", or "composite"
    Target:  "★",              // cursor challenges only; empty for buffer/composite
    Content: []string{
        "Instruction line",
        "",
        "play area content",
    },
    Result:  []string{         // buffer/composite challenges only; nil for cursor
        "Instruction line",
        "",
        "edited content",
    },
    Layer:   "Tutorial",       // "Tutorial", "Training", or "Trial"
    Hints:   []challenge.Hint{ // optional authored ladder; Tutorials declare none
        {Text: "A word can be selected from inside.", Cost: 1},
        {Text: "Move to the word before acting.", Cost: 2},
    },
}

type Hint struct {
    Text string `json:"-"`  // never serialized; revealed only by `praxis hint`
    Cost int    `json:"cost"`
}
```

### Field Rules

| Field | Stability | Rule |
|---|---|---|
| `ID` | STABLE | Globally unique. Never change after first release. `snake_case`: Tutorial/Training use `_hunter` or `_combo` suffix; Trials use a `trial_` prefix. |
| `Name` | EVOLVABLE | Display name. May change as curriculum framing shifts. |
| `Verify` | STABLE | `"cursor"`, `"buffer"`, or `"composite"`. Must be a valid Verify value. |
| `Target` | STABLE | Required for cursor (non-empty). Empty for buffer/composite. |
| `Content` | STABLE | First line is instruction. Buffer/composite: 3+ lines (instruction, blank, play area). Cursor: 1+ lines. |
| `Result` | STABLE | Required for buffer/composite (non-empty slice, exact target state). Nil for cursor. |
| `Layer` | STABLE | `"Tutorial"`, `"Training"`, or `"Trial"`. |
| `Hints` | EVOLVABLE | Optional authored ladder of 1–3 rungs; Tutorials declare none. Costs must increase; `Text` is `json:"-"` and never crosses the CLI boundary. |

### Canonical Representation

`content.DescriptionFor(id)` is the canonical way to obtain a challenge's full representation. It returns a `Description` struct combining challenge data, curriculum metadata, and verified start/par metadata:

```go
type Description struct {
    challenge.Challenge                // embeds ID, Name, Verify, Layer, Target, Content, Result
    Stage       string   `json:"stage"`
    Concept     string   `json:"concept"`
    Context     string   `json:"context"`
    DerivedFrom []string `json:"derived_from,omitempty"`
    StartRow    int      `json:"start_row"` // play-area row for the canonical solution
    StartCol    int      `json:"start_col"`
    Par         int      `json:"par"` // verified physical-key count of the canonical solution
    // Description embeds Challenge, so hint costs appear in JSON but Text never does.
}
```

All consumers (CLI, Lua frontend, replay tool) must obtain challenge data
through `DescriptionFor`. The `Description` struct is the single source of
truth; JSON is a transport format.

**Stability:** v0.4.x is a clean-break canonical model. There are no legacy readers or migrations; the progress file has a single strict schema.

Enforced by: `TestDescriptionForCompleteness`, `TestDescriptionForUnknown`.

### Adding a New Challenge

1. Add the challenge to the end of `All()` in `internal/content/content.go`
2. Add metadata entry to `curriculum` map in `internal/content/curriculum.go`
3. Append the ID to `stableChallengeIDs` in `internal/content/content_test.go` (order guard); names are evolvable and only uniqueness is enforced
4. Register a canonical keystroke trace in `internal/content/solutions.go`.
5. Run `go run ./tools/verify`. Harnesses derive IDs from `praxis catalog --ids` / `--core` and verify every trace in a clean Neovim.

## CLI Surface

### Public Commands

| Command | Output | Exit | Enforced by |
|---|---|---|---|
| `praxis help`, `praxis --help` | CLI reference for learner commands | 0 | TestStartAndComplete |
| `praxis version`, `praxis --version` | Build identity, target and Go runtime | 0 | TestInstallation |
| `praxis doctor` | Check executable, Neovim and progress access; report terminal availability | 0 / 1 | TestInstallation |
| `praxis play [id]` | Launch standalone practice in a terminal; optionally open one challenge | 0 / 1 | TestRedirectedLaunch |
| `praxis` (bare) | Interactive practice on a terminal; next ID and help hint if redirected | 0 / 1 | TestRedirectedLaunch |
| `praxis describe <id>` | JSON: `Description` struct (challenge + metadata + start position + par + hint costs) | 0 / 1 | TestDescribeFields, TestDescribeHintsCostOnly |
| `praxis trace <id>` | Internal (dev-only, `PRAXIS_DEV=1`): canonical keystroke trace for replay | 0 / 1 | TestTraceGate |
| `praxis catalog` | One name per line, curriculum order | 0 | TestCatalogOutputStable |
| `praxis catalog --ids` | One challenge ID per line, curriculum order | 0 | TestCatalogFlags |
| `praxis catalog --core` | One Core Tutorial ID per line, sorted | 0 | TestCatalogFlags |
| `praxis next` | Next challenge ID; empty if all complete | 0 | TestStartAndComplete |
| `praxis status [--json]` | Read-only Core and catalog counts, next and review destinations | 0 / 1 | TestPracticeStatus |
| `praxis stats [id]` | Per-challenge or summary; `--json` for full state | 0 / 1 | TestStartAndComplete |
| `praxis report [--json]` | Private, read-only descriptive summary derived from verified runs | 0 / 1 | TestReportEmpty, TestReportDescriptiveAndReadOnly |
| `praxis round <seed> [--count N] [--json]` | Deterministic seeded mix of existing challenge IDs; no state | 0 / 1 | TestRoundIDs, TestRoundDeterministicAndValid, TestRoundUsageAndBounds |
| `praxis reset [--yes]` | Erase all progress; interactive (type `RESET`), or `--yes` for automation | 0 / 1 | TestReset |

### Internal (Frontend Transport API)

The editor sets `PRAXIS_ERRORS=json` on child commands. Usage, unknown ID,
progress and replay failures then write `code` and `message` as JSON to
stderr. Normal shell invocations retain text diagnostics. Stdout is decoded
only after success. A failed or missing mutation response is never retried
automatically. If the same challenge was started elsewhere, retry to start
a new attempt or leave the other editor in control.

| Command | Output | Exit | Enforced by |
|---|---|---|---|
| `praxis start <id>` | Silent; records effort only | 0 / 1 | TestStartAndComplete |
| `praxis start <id> --json` | Records an interactive start; returns description and attempt | 0 / 1 | TestStartJSON |
| `praxis complete <id>` | stdin key-log JSON → verified verdict + marks JSON | 0 / 1 | TestStartAndComplete, TestTaintedCompletionRejected |
| `praxis verify <id>` | same replay, diagnostic only, no write | 0 / 1 | TestStartAndComplete, TestHintCostDerivedAndSpoofProof |
| `praxis stats --json` | full canonical progress JSON | 0 | TestCatalogJSONHasNoSpoilers |
| `praxis catalog --json` | metadata-only catalog JSON | 0 | TestCatalogJSONHasNoSpoilers |
| `praxis catalog --progress` | catalog JSON with `completed: true` for previously solved exercises | 0 / 1 | TestCatalogProgress |
| `praxis dev mark-complete <id> [count]` | dev-only harness seeding (`PRAXIS_DEV=1`) | 0 / 1 | TestTraceGate |
| `praxis hint <id> <level> [--preview] [--json]` | Authored hint: cost-only preview or explicit text + cost reveal | 0 / 1 | TestHintPreviewAndReveal, TestHintJSON, TestHintCostDerivedAndSpoofProof |

On unknown ID, stderr is `unknown challenge: <id>`.


### `praxis status [--json]`

The editor uses one status request per root screen. JSON includes `onboarding`
(completed, total, complete), `catalog` (completed, total), `starts`,
`mastery`, `practice_target`, `next` and `review`. Destinations are null or include ID, name,
layer, tier, stage and completion count. Core completion and the suggested
next challenge are independent. `stats --json` still returns saved progress.

### `praxis stats [id]`

With an ID, shows per-challenge stats:

```
Starts: 10
Completions: 10
Best Keys: 5
Best Marks: 3/3
Mastery: Experienced
```

Personal bests appear after the first verified completion. Without arguments,
shows summary with mastery distribution and practice guidance. Exit 0 on success, 1 on unknown challenge ID.

### `praxis describe <id>`

Returns a canonical JSON representation of the challenge including its metadata and verified start position/par.

**Output schema:**
```json
{
  "id": "find_diw_combo",
  "name": "Find + Delete Word",
  "verify": "composite",
  "layer": "Training",
  "target": "",
  "content": ["Delete the word using f<char> and diw", "", "keep delete keep"],
  "result": ["Delete the word using f<char> and diw", "", "keep  keep"],
  "concept": "diw",
  "context": "composite deletion",
  "stage": "Text Objects",
  "start_row": 3,
  "start_col": 0,
  "par": 5
}
```

Enforced by: `TestDescribeFields`, `TestCatalogOutputStable`.

### `praxis catalog`

Returns the name of every registered challenge, one per line, in curriculum order.

Enforced by: `TestCatalogOutputStable`.

### `praxis report`

Returns a **private, descriptive** view of practice. It is derived entirely from
the verified events and aggregates already in `progress.json`; it writes
nothing, opens no new surface, and never gates or ranks practice.

- Lifetime completions by layer (Tutorial, Training, Trial), from verified aggregates.
- `runs`, marks distribution (1–3), and hint usage cover the most recent
  2,000 retained events. When older events have been dropped, `events_trimmed`
  reports how many runs are excluded from this breakdown.
- The five most recent verified runs: challenge ID, verified keys, par, marks,
  and hint cost.

There is no aggregate score, percentage, rank, comparison, or mastery
recalculation. `--json` emits the same data as a stable schema; map keys are
sorted by the JSON encoder. Corrupt progress follows the normal recovery path.

Enforced by: `TestReportEmpty`, `TestReportDescriptiveAndReadOnly`,
`TestReportCorruptProgress`.

### `praxis round`

Press `m` (Mix) at home to preview a seeded round in either host. Enter a
seed and count, then Enter to start. On a verified result Enter advances in
round order. `q` returns to the preview at the current exercise, then home.
Leaving the preview discards the ordering. Verified solves persist normally.

Returns a **deterministic, seeded mix** of existing challenge IDs, one per
line in curriculum-independent order. A round is a view over the catalog: it
reads no progress, writes no state, uses no `Event.Seed`, changes no marks or
progression, and is never a fourth mode or a session object.

- `<seed>` is a non-empty string up to 128 bytes. For a given catalog version,
  the same seed always yields the same ordering on any platform and Go version;
  adding challenges to the catalog can change a seeded prefix.
- `--count N` selects the first `N` IDs (default 5, maximum catalog size).
- `--json` emits `id`, `name`, `layer`, and `tier` only — never content,
  result, target, trace, hint text, or marks.
- Every emitted ID is a registered challenge; output is ungated and available
  regardless of progress. Unlike `report`, `round` never reads `progress.json`:
  it works with corrupt or missing progress and creates no recovery backup.

Enforced by: `TestRoundIDs`, `TestRoundDeterministicAndValid`,
`TestRoundUsageAndBounds`, `TestRoundIgnoresCorruptProgress`.

### `praxis next`

Returns the first challenge in curriculum order that is not Practiced (i.e., completions ≤ `learningMax` (2)). Output is the challenge ID on stdout, or empty if all challenges are Practiced.

Enforced by: `TestStartAndComplete`, internal content integrity tests

## Validators

Validators determine how a challenge's success condition is evaluated. Praxis has three: **cursor**, **buffer**, and **composite**. The set of valid values is defined once and enforced for every challenge by `validate()` (`internal/content/validate.go`). The CLI calls `ValidateAll()` at startup and the gate runs `TestValidateAll` in tests.

### Cursor Validator

**Verify value:** `"cursor"`

**Rule:** Navigate the cursor to the target character on screen.

Buffer is set to `Content` with `modifiable=false`. A `CursorMoved` autocommand checks if the character under the cursor matches `Target`. Uses `byte_to_char()` normalization to handle multi-byte content correctly. On match: sets `state.done = true`, echoes success.

**Used by:** 11 challenges (movement, search, navigation, UTF-8 proof).

**Formal specification:**

```
Given:
  buf  = challenge content (array of N lines)
  col0 = cursor byte column (0-indexed)
  row  = cursor row (1-indexed)
  line = buf[row-1]

The cursor position is valid when:
  line is not nil
  AND strcharpart(line, rune_offset(line, col0), 1) == target

Where:
  rune_offset(line, col0) = number of runes in line[0:col0]
  strcharpart(s, start, len) = substring of s at rune start, len runes long
```

**PASS examples:**

| Challenge | Content (play area) | Target | Correct cursor position |
|---|---|---|---|
| grid_rush | `Move your cursor to the star ★` | ★ | On the ★ character |
| find_hunter | `aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaz` | z | On the z (last character) |
| utf8_cursor_hunter | `α β γ ★` | ★ | On the ★ (bytecol=9, charcol=6) |

**FAIL examples:**

| Scenario | Why it fails |
|---|---|
| Cursor on wrong character | Character under cursor does not equal target |
| Target not in buffer | No matching character exists |
| Empty target | Target field is `""` (violates contract) |

### Buffer Validator

**Verify value:** `"buffer"`

**Rule:** Edit the buffer content to exactly match `Result`.

Buffer is set to `Content` with `modifiable=true`. `TextChanged` and `InsertLeave`
trigger a byte-exact comparison with `Result` in Normal mode. A match starts
verification; only clean replay can confirm the completion.

**Used by:** 25 challenges (editing, text objects, registers).

**Formal specification:**

```
Given:
  current = current buffer lines (array of M strings)
  result  = expected result lines (array of N strings)

The buffer is valid when:
  M == N
  AND current[i] == result[i] for all i in [0, N)

Comparison is byte-exact string equality:
  - No trimming, no case folding, no whitespace normalization
```

**PASS examples:**

| Challenge | Result (play area) | Editing technique |
|---|---|---|
| delete_character_hunter | `hello` | `x` on extra `l` |
| toggle_case_hunter | `hello` | `~` on each letter |
| register_replace_hunter | `correct` + `wrong` | `"ayy` to store, `"ap` to replace |

**FAIL examples:**

| Scenario | Why it fails |
|---|---|
| Buffer has wrong content | At least one line differs from result |
| Line count mismatch | Extra or missing line |
| Trailing whitespace differs | `"keep "` vs `"keep"`: byte-exact comparison |
| Result is empty | Result field is nil or `[]string{}` (violates contract) |

### Composite Validator

**Verify value:** `"composite"`

**Rule:** Edit the buffer content to exactly match `Result`.

Behaviorally identical to the buffer validator (byte-exact comparison via `check_buffer()`). `praxis complete` replays the key log in a clean Neovim and decides success; the frontend does not determine the result. Verified keys, par, and marks are reported with provenance on the result card.

Across all challenges, Enter continues only from a verified result. Rejected
replays record no completion. If the response is lost or invalid, check
progress before retrying: the completion may already have been saved.
Praxis never resubmits automatically. Use `<leader>r` to retry or `q` to leave.

**Used by:** 15 challenges (10 Training + 5 Trial).

### Autocommand Dispatching

Cursor challenges use `CursorMoved`. Buffer challenges use `TextChanged` and
`InsertLeave`. Each handler checks the challenge's verification type.

### Contract Enforcement

Every challenge uses one of the three verify values, and each value carries the correct shape: cursor challenges declare a `Target` and no `Result`; buffer and composite challenges declare a `Result` and no `Target`. These invariants are enforced by runtime `ValidateAll()` and the content test suite (see TESTING.md).

## Stats

### Schema

```go
type Stats struct {
    Starts      int    // times opened
    Completions int    // verified completions only
    BestKeys    int    // fewest physical keys in a verified run
    BestEdits   int    // legacy minimum of the buffer-change flag
    BestMarks   int    // best verified mark, 1..3
    LastPlayed  string // "2006-01-02" format
}
```

Progress is stored in `$XDG_DATA_HOME/praxis/progress.json` (or `~/.local/share/praxis/progress.json`) as one strict document:

```json
{
  "format": 1,
  "entries": {
    "grid_rush": {
      "starts": 2,
      "completions": 1,
      "best_keys": 3,
      "best_edits": 1,
      "best_marks": 3,
      "last_played": "2026-11-27"
    }
  },
  "events": [],
  "revealed_hints": { "grid_rush": 2 }
}
```

There is exactly one format. Legacy formats are not migrated. For bad JSON,
unsupported formats or invalid counters, Praxis attempts to create
`progress.json.corrupt` without overwriting an existing copy. The CLI reports
the failure and backup outcome. Copy any files you want to keep elsewhere
before resetting: reset deletes both files. Progress writes are flushed with
`fsync` before an atomic rename.

Writers queue within each process and take a bounded OS advisory lock on
`progress.json.flock`. This file stays in place after exit and reset. Never
delete it to release a lock. The OS releases ownership when a process exits.
Use a local filesystem supporting file locks and close older Praxis versions
before upgrading: the previous `.lock` protocol cannot coordinate with this one.

Editors open a challenge with `praxis start <id> --json` to receive the
description and fresh `attempt` identifier together after the write succeeds.
Retry uses `praxis start <id> --attempt` to obtain just a fresh identifier,
stored in the optional `attempt` field of the challenge entry. They pass
`--attempt=<token>` on reveal and completion. The latest start for each ID
wins: opening the same exercise elsewhere, completing it, or resetting
invalidates the previous identifier. Retry to begin a new attempt. Untagged
CLI calls retain their existing behavior and assume a single writer per exercise.

| File state | Behavior |
|---|---|
| Missing | Fresh, empty progress |
| Format 1 with valid counters | Loaded normally |
| Bad JSON or impossible counters | CLI exits 1, attempts backup, Lua shows recovery |
| Unknown format | CLI exits 1, reports unsupported format, attempts backup, Lua shows recovery |

State remains a human-readable JSON file under XDG. A database-backed store was evaluated and rejected: it would add dependencies, migration risk, and new failure modes without serving an educational contract. This is a deliberate architecture decision, not an accident.

| Signal | Meaning |
|---|---|
| Starts | Times the challenge was opened |
| Completions | Verified completions only |
| Best Keys | Fewest physical keys in a verified run |
| Best Marks | Best verified mark (1-3) |
| Mastery | Practice depth (derived from Completions) |
| Guidance | Next action (derived from Mastery + LastPlayed + curriculum order) |

### Mastery Tiers

Derived from `Completions`:

| Tier | Threshold |
|---|---|
| Unseen | 0 |
| Learning | 1 to 2 |
| Practiced | 3 to 7 |
| Experienced | 8+ |

### Design Decisions

- Only verified completions are recorded. There is no client-reported completion path.
- Best Keys tracks the minimum and Best Marks the maximum. For compatibility,
  `edits` remains a buffer-change flag (0 unchanged, 1 changed); `best_edits`
  is its historical minimum. Neither measures how many edits a learner made.
- Marks are computed in Go from the verified key log, par, and hint cost; clients cannot supply them.
- `revealed_hints` (optional) holds the highest revealed rung per challenge. It
  is the sole authority for hint cost; `praxis hint <id> <level> --preview` is
  inert, reveal persists the level, and `praxis start` clears it on retry.
  In Training and Trials, press `<leader>h` to preview the next cost, then
  press it again to reveal. Editing, leaving the challenge, retrying or a
  failed request clears confirmation. There is no timeout. Once all hints
  are revealed, further presses only report that the ladder is exhausted.
  `--json` returns `level`, `count`, `cost` and `total_cost` as integers.
  Only a reveal includes `text`. A missing response may follow a successful
  write; revealing the same level again never adds its cost twice.
  Neovim wraps the revealed hint below the cursor using virtual lines. These
  lines never enter the challenge text, undo history or recorded keys.
- Starts are effort only and never become completions.
- Events are local, capped, and compacted without dropping aggregates.
- `Event.Seed` is **reserved and unused**. Rounds are deterministic views over
  the catalog (`praxis round <seed>`) and never write a seed to an event or to
  progress, so `Seed` is not part of the v0.4.x contract.

### Practice Guidance

`NextChallenge()` returns the first curriculum-ordered challenge whose Completions ≤ 2 (Unseen or Learning). This means: **finish what you started**. A partially-practiced Learning challenge will be recommended before a new Unseen challenge.

`RecommendedReview()` selects the oldest dated Practiced challenge by
LastPlayed, falling back to the oldest dated Experienced challenge. Ties
follow catalog order. Mastery counts cover registered IDs only; unrelated
entries in historical progress are preserved.

## Reflection (Internal)

On successful recording, `complete` includes `remaining`: the nonnegative
number of solves still needed for this exercise's practice target. The result
card shows this alongside the exercise name and lifetime completion count.
Core completion is tracked separately. `verify` alone records nothing and
omits this field.

The frontend sends captured keys and a taint flag to `praxis complete`.
Verified results are persisted; unverified runs write nothing.

- Raw key logs are never persisted.
- Marks are descriptive of one run, not a score.

## Hub

Allow at least 40 columns by 12 rows for practice. Text labels work without
color. `PraxisTitle`, `PraxisSection`, `PraxisKey`, `PraxisHint` and
`PraxisComplete` inherit native highlight groups and accept colorscheme overrides.

The Hub is the primary surface for returning users. It answers "where am I and what should I do next?" and is opened automatically on `:Praxis` (or `praxis`) for non-first-time users.

### Layout

```
Praxis

Core Tutorial: 1/11
So far: 1 challenge completed.

Next: Grid Rush
Tutorial / Movement
Verified solves: 1/3 to advance
[Enter] Continue
[e] Explore [m] Mix [h] Help [q] Back.
```

Before the first start, Enter begins onboarding. Returning learners see the
next destination and, when available, a named review. Mastery counts appear
after five distinct challenges have been completed.

### Actions

| Key | Action |
|---|---|
| `<CR>` | Opens the next challenge directly (never opens Hub as intermediate step) |
| `r` | Opens the recommended review challenge (only shown when a review is recommended) |
| `e` | Explore the Catalog |
| `m` | Preview a deterministic Mix |
| `h` | Help with progression, hints and controls |
| `q` | Return to the previous buffer or quit standalone |

In the Catalog, `j` and `k` or Down and Up move between exercises, skipping labels and
blank lines. Counts and native search work. Enter opens the selected ID;
`q` restores the refreshed row and viewport and `q` again goes home.
Help and practice show your configured leader (`Spc` means Space).
`[x]` means at least one verified completion. Browsing never starts an attempt.

Use `f` to filter the current snapshot and `c` to clear it. Space-separated
terms must all match. Search names, IDs, layers, tiers, stages and concepts
as literal text, add `done` or `todo`, or use `=diw` for an exact case-sensitive
concept. For example, `tutorial core movement todo` finds unsolved Core
movement lessons. Back from practice refreshes progress and keeps the filter.

### Design Principles

- **Hub is for orientation.** You visit it when you need context (starting Praxis, returning after a break, wondering where you are).
- **Result screen is for momentum.** After completing a challenge, Enter goes directly to the next challenge. It never goes through the Hub.
- **Practice flow:** Challenge → Result → Next Challenge. Navigation only when you explicitly choose it.
- **One snapshot.** The Hub receives all practice direction from `praxis status --json`.

## Integrity Guarantees

The frontend expects protocol 1 in `status --json` and `describe`. It sends
`PRAXIS_PROTOCOL=1` with CLI requests so a newer binary can reject unsupported
clients before writing progress. This contract is separate from the progress
format. Install binary and plugin together; older clients without protocol
negotiation cannot detect all mismatches.

Practice records typed Vim input for independent replay. Counts, arrows,
search, Escape, Backspace and undo are supported. Ctrl-R is excluded because
it can also access registers in other modes. Mappings,
macros, paste and Ex commands are unsuitable for verification: clean replay
must reach the goal from typed keys alone. Retry starts a fresh capture.

### Principles

1. **One concept per challenge.** Every challenge has a documented primary Concept, Context, and Stage. The `curriculum` map in `internal/content/curriculum.go` is the single source of truth.
2. **IDs are permanent.** Challenge identifiers must never be renamed or removed.
3. **Verify values are stable.** The set of valid Verify values (`cursor`, `buffer`, `composite`) is fixed and every challenge uses one.
4. **Curriculum growth is intentional.** New challenges require a documented primary concept and must not duplicate existing content.
5. **Replay verification is mandatory.** Every challenge must appear in replay coverage, execute its canonical Vim keystroke trace, reach the goal state.
6. **Duplicate challenge content is prohibited.** Challenges may share concepts when they teach the concept in a different context or composition.

### Test Suite

These principles are enforced by the integrity and content test suites (see TESTING.md): unique and stable challenge IDs, a complete and acyclic curriculum map, no duplicate challenge content, full replay coverage, and single-owner validators for the verify/result/target shape.

### Anti-Goals

- Challenge difficulty ratings
- Mastery scoring
- Skill trees or dependencies
- Progression gates

