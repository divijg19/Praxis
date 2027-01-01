# Verified practice

A verified solution counts once regardless of the technique, par or hints. Progress depends on solves. Marks give optional efficiency feedback in Details.

The effective cost is the verified key count plus confirmed hints. `internal/score/marks.go` supplies both the marks and the threshold used in the explanation.

| Effective cost | Marks |
| --- | --- |
| Through par | Three |
| Above par through par + max(2, floor(par / 2)) | Two |
| Higher | One |

Tutorial guidance is free. Training has two hints and Trials have three. Each reveal adds its level in key equivalents, giving cumulative costs of 1, 3 and 6. Previews cost nothing. Retry starts fresh. Trial hints only clarify the desired outcome and constraints.

For example, a five-key solution at par five earns three marks. Revealing the first hint changes the effective cost to six and earns two marks. The result still reports five verified keys.
