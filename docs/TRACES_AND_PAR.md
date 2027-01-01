# Traces and par

Every task in `internal/content/exercises.go` declares a starting position, verification target and par. The fixtures in `internal/testkit/traces.go` give one reproducible solution per task. They are test inputs, never prerequisites for learner credit. `tools/fixtures/main.go` exports them into the verification runner’s temporary directory. Release packages omit the exporter and traces.

Cursor rows are one-based and columns are zero-based UTF-8 byte offsets. The first row is real content. Each starting position must be valid and unsolved. Cursor tasks have a unique target. Document edits compare every line exactly, including whitespace and empty lines.

A physical key costs one, including Escape, Enter and each digit of a count. A Unicode character counts once. Internal expansions do not add keys. Clean replay observes the first successful Normal-mode state and ignores trailing input. The fixture cost must equal par. A shorter solution receives full credit.

When editing a task, update its goal, outcome, start, target, prerequisites, hints and fixture together. Run `go run ./tools/verify` to check replay, progression, both hosts and release boundaries.
