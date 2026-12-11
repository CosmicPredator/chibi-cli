# Stage updates

`chibi update` changes the local snapshot and stages the entry for a later push. It does not contact AniList. You can target a cached entry by its AniList ID or by title; title matching is fuzzy and asks you to resolve ambiguous matches.

```sh
chibi update "Blue Box" --progress 8
chibi update 189123 --status completed
```

Title words can be passed without quotes too:

```sh
chibi update -i The Daily
```

## Update flags

| Flag | Short / alias | Meaning |
| --- | --- | --- |
| `--status STATUS` | `-s`, `--state` | Set the list status. Existing status stays unchanged when omitted. |
| `--progress COUNT` | `-p`, `--episode` | Set an absolute episode or chapter count. This is not an increment. |
| `--increment` | `-i`, `--one` | Add exactly one to the cached progress. |
| `--score SCORE` | `-r`, `--rating` | Set a score from 0 to 100. |
| `--notes TEXT` | `-n`, `--note` | Set notes. An empty string clears the notes. |
| `--type anime` or `--type manga` | `-t`, `--kind` | Choose which cache to search. Default: `anime`. Values ignore case. |

`--progress` and `--increment` cannot be combined. Increment requires a cached entry and cannot exceed a known episode or chapter total. To add an uncached numeric media ID, provide a status:

```sh
chibi update 154587 --type anime --status planning
```

Changes remain local until you run `chibi push` or `chibi sync`. Use `chibi diff` to inspect them and `chibi prune` to discard staged edits.
