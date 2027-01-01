# Praxis reference

## Learner commands

| Command | Result |
| --- | --- |
| `praxis` | Open the Hub in a terminal or print a short introduction when redirected. |
| `praxis play [id]` | Launch clean Neovim at home or in a specific exercise. |
| `praxis help` | List commands. |
| `praxis version` | Print build identity. |
| `praxis doctor` | Check the engine, editor, terminal and ability to save. |
| `praxis next` | Print the next exercise ID. Empty output means the practice route is complete. |
| `praxis catalog` | List tasks in teaching order. Use `--ids` or `--core` for IDs, `--json` for metadata or `--progress` for metadata with solve counts. |
| `praxis round <seed> [--count N] [--json]` | Preview a reproducible selection. The default is five tasks. |
| `praxis status [--json]` | Show Core and catalog counts, next task and review. |
| `praxis stats [id]` | Show totals or the starts, completions, best keys, best marks and practice tier for one task. |
| `praxis stats --json` | Export aggregates and retained events without attempt identifiers. |
| `praxis report [--json]` | Show lifetime layer totals, retained marks and hint costs, and the last five runs. |
| `praxis reset [--yes]` | Delete v0.5 progress and its recovery copy. Interactive reset requires typing RESET. |

Install the matching plugin and engine together. The plugin exposes `:Praxis [id]`, `:help praxis` and `require("praxis").open(id)`. It resolves `PRAXIS_BIN` first, then the paired release, managed engine and PATH. The private editor protocol may change with each release. Use the read-only JSON commands above for automation.

## Practice

Enter begins or continues. Use `e` for Explore, `m` for Mix, `h` for help and `r` for a suggested review when available. Use `q` to step back. From home this quits the terminal host or restores your previous editor window.

Explore matches all space-separated terms. Try `core todo`, `done` or `=diw`. Exact technique matches are case sensitive and exclude Trials. Enter follows the original filtered sequence and refreshes the list when you return. The Mix seed is a single printable line of up to 128 bytes. Choose between one and the catalog size. A given catalog and seed produce the same order across hosts.

Only the document or puzzle is editable practice content. Type ordinary Vim keys. The goal and controls stay outside the buffer. Use `<Leader>?` for guidance, `<Leader>r` for a fresh attempt and `<Leader>h` twice to preview and confirm an available hint. Unmodified `r` remains Replace during practice. Leaving the window interrupts capture. You may leave while verification finishes.

Results lead with the outcome. Press `d` for Details, `q` to return, `r` to retry or Enter for the displayed destination. Scroll Details with Vim motions. For more than 128 action groups use `[` and `]` for adjacent pages. An interrupted response can recover the saved totals without the original breakdown.

## Local data

The hosts share `${XDG_DATA_HOME:-$HOME/.local/share}/praxis/v0.5/progress.json`. Version 0.5 starts empty and leaves earlier data untouched. There is no importer. Format 2 stores per-task summaries, active attempts and hint levels, plus the latest 2,000 verified events with receipts. The report indicates how many older events were trimmed. Trimming preserves lifetime totals. Insertions, search terms and raw keys are never saved as progress.

Practice tiers count verified solves per task. Unseen means zero, Learning one or two, Practiced three through seven, Experienced eight or more. Review favors the least recently solved Practiced task, then Experienced. Ties follow catalog order.
