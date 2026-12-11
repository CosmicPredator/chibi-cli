# MCP for agents

Chibi includes a stdio [Model Context Protocol](https://modelcontextprotocol.io/) server. An MCP host launches the same Chibi executable with the `mcp` argument:

```sh
chibi mcp
```

Configure your MCP host to run that command. For a host that expects separate executable and argument fields, use the Chibi binary as the executable and `mcp` as its argument. Keep the server's stdin and stdout connected to the host; stdout carries protocol messages and must not be wrapped in a shell command that adds banners or other output.

The server reuses Chibi's user config, access token, and SQLite database. Run `chibi auth login` in a terminal before using tools that need AniList access. The server does not start an interactive login flow or return the access token.

## Tools

| Tool | Effect |
| --- | --- |
| `list_entries` | Read cached anime or manga entries, optionally filtered by status. |
| `stage_update` | Stage a local change by ID or fuzzy-matched title. Supports status, absolute progress, one-step increment, score, and notes. |
| `view_changes` | Read staged entries together with saved originals. |
| `prune_changes` | Discard staged edits and restore original local values when available. |
| `auth_status` | Report whether a token is configured without exposing it. |
| `pull` | Download both lists; refuses to overwrite staged changes. |
| `push` | Apply staged entries to AniList sequentially. |
| `sync` | Push staged edits, then download fresh lists. |
| `anilist_graphql` | Run a custom AniList GraphQL operation with variables. Mutations must set `mutation: true` and require authentication. |

Local tools use SQLite and do not make network calls. Pull, push, sync, and GraphQL use the same paced AniList client as the CLI. The MCP server serializes its state-changing tool operations, and Chibi does not add automatic mutation retries.

MCP tools are direct operations: the host decides whether it needs to ask the user before a write. For a review-first workflow, inspect `view_changes`, explain the proposed edits, then request approval before invoking `push` or `sync`.

## Resources

| URI | Contents |
| --- | --- |
| `chibi://state` | Cached username, last pull time, and anime/manga/pending counts. |
| `chibi://list/anime` | Cached anime entries as JSON. |
| `chibi://list/manga` | Cached manga entries as JSON. |
| `chibi://changes` | Pending edits and saved original values as JSON. |

## Prompts

- `increment_progress` takes a title and optional media type, and guides the agent to confirm the cached match before staging a one-episode or one-chapter increment. It says not to push unless asked.
- `review_and_sync` asks the agent to explain staged changes and get confirmation before push or sync.

Prompts provide instructions; they do not execute tools themselves.
