# Browse your lists

List commands read the local SQLite snapshot; they do not contact AniList. Pull or sync first if the cache is empty or out of date.

```sh
chibi ls
chibi ls --type manga --status all
chibi list show --status completed --sort score --limit 20
```

`ls`, `watch`, and `watching` are aliases for the default list view. It shows anime with status `CURRENT` unless you change the filters.

## Filters

| Flag | Short / alias | What it does |
| --- | --- | --- |
| `--type anime` or `--type manga` | `-t`, `--kind` | Select the anime or manga cache. Default: `anime`. Values ignore case. |
| `--status STATUS` | `-s`, `--state` | Filter by `CURRENT`, `PLANNING`, `COMPLETED`, `DROPPED`, `PAUSED`, or `REPEATING`. Default: `CURRENT`. |
| `--search TEXT` | `-q`, `--title` | Fuzzy-match cached titles; the default order ranks closer matches first. |
| `--min-score NUMBER` | `-m` | Keep entries at or above this score. Range: 0–100. |
| `--max-score NUMBER` | `-M` | Keep entries at or below this score. Range: 0–100. |
| `--min-progress COUNT` | `-p` | Keep entries at or above this episode/chapter count. |
| `--max-progress COUNT` | `-P` | Keep entries at or below this episode/chapter count. |
| `--sort ORDER` | `-o`, `--order` | `default`, `title`, `progress`, `score`, or `next_episode`. |
| `--limit COUNT` | `-n`, `--count` | Cap the number of displayed entries. `0` means no limit. |

Use `--status all` to disable status filtering. Status values are case-insensitive. Score bounds must be between 0 and 100; progress bounds cannot be negative. A minimum bound cannot exceed its corresponding maximum.

## Examples

Pass the global `--json`, `--raw`, or `-j` flag before or after the command to print entries as JSON:

```sh
chibi --json ls --status all
```

Other filters can be combined with JSON output as usual.

Find a title, even with a small typo:

```sh
chibi ls --search "blue box"
```

Show completed manga sorted by progress:

```sh
chibi ls --type MANGA --status completed --sort progress
```
