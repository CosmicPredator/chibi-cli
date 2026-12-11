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
| `chibi config [COLOR]` | — | Show theme/config paths or set the primary theme color. |

## AniList commands

| Command | Aliases | Network / behavior |
| --- | --- | --- |
| `chibi auth login` | — | OAuth login; exchanges a copied authorization code. |
| `chibi auth status` | — | Local check for a configured token. |
| `chibi auth logout` | — | Remove the saved token. |
| `chibi media search TERM` | `media find` | Search AniList; anime by default, `--type manga` for manga. |
| `chibi media show ID` | `media info` | Fetch media details; anime by default. |
| `chibi query GRAPHQL-DOCUMENT` | `gql` | Run a custom GraphQL request; `--vars` accepts a JSON object and `--mutate` marks a mutation. |
| `chibi pull [--user NAME]` | `fetch` | Download the authenticated user's lists, or a public username's lists. |
| `chibi push` | `publish` | Apply staged entries to AniList. |
| `chibi sync` | `refresh` | Push staged edits, then download fresh state. |

Media search supports `--limit` from 1 to 50 (default 10). Media search/show accept `--json` (`-j`, `--raw`) to print raw JSON.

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
