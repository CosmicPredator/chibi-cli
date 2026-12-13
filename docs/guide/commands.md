# Command reference

Run `chibi --help` for the command list or append `--help` to a command for its flags. Running `chibi` with no arguments also shows help.

## Local commands

| Command | Aliases | Description |
| --- | --- | --- |
| `chibi ls` | `watch`, `watching` | Show cached anime; defaults to `CURRENT`. |
| `chibi list show` | `list view`, `list ls` | Show cached entries with filters. |
| `chibi update ID-OR-TITLE...` | `up` | Stage a local list update. |
| `chibi list set ID-OR-TITLE...` | `list edit`, `list stage` | Full form of the local update command. |
| `chibi status` | — | Show local state path, pending count, and last pull time. |
| `chibi diff` | `changes` | Inspect staged values and originals. |
| `chibi prune` | `discard`, `reset` | Discard local staged changes and restore saved originals. |
| `chibi theme list` | — | Show all theme colors and the config path. |
| `chibi theme set THEME COLOR` | — | Set any semantic theme color; keys accept snake_case or kebab-case. |

## AniList commands

| Command | Aliases | Network / behavior |
| --- | --- | --- |
| `chibi auth login` | — | OAuth login; exchanges a copied authorization code, then pushes staged edits and pulls fresh lists. |
| `chibi auth status` | — | Local check for a configured token. |
| `chibi auth logout` | — | Remove the saved token. |
| `chibi media search TERM` | `media find` | Search AniList; anime by default, `--type manga` for manga. |
| `chibi media show ID` | `media info` | Fetch media details; anime by default. |
| `chibi query GRAPHQL-DOCUMENT` | `gql` | Run a custom GraphQL request; `--vars` accepts a JSON object and `--mutate` marks a mutation. |
| `chibi pull [--user NAME]` | `fetch` | Download the authenticated user's lists, or a public username's lists. |
| `chibi push` | `publish` | Apply staged entries to AniList. |
| `chibi sync` | `refresh` | Push staged edits, then download fresh state. |

Media search supports `--limit` from 1 to 50 (default 10).

## JSON output

Pass `--json`, `--raw`, or `-j` before or after a command to print its result as JSON. This applies to data views and operation summaries, including list, media, status, diff, update, pull, push, sync, auth, and theme commands. Help and version output remain plain text. For example:

```sh
chibi --json ls --status all
chibi update --json -i "The Daily Life"
chibi media search "blue box" --json
```

Interactive login keeps its prompts on standard error and emits its result as JSON to standard output. `chibi mcp` reserves standard output for MCP protocol messages, so it does not accept `--json`.

## Documentation and shell helpers

| Command | Description |
| --- | --- |
| `chibi man [--output PATH]` | Print the detailed roff manual or write it to a file. |
| `chibi completion bash`, `zsh`, or `fish` | Generate shell completions. |
| `chibi mcp` | Start the agent-ready MCP stdio server. |

To read a generated man page locally:

```sh
chibi man --output ./chibi.1
man ./chibi.1
```
