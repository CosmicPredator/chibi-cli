<div align="center">
  <h1>Chibi for AniList</h1>
  <p><strong>Chibi - Git but for your anime lists.</strong><br />A lightweight anime &amp; manga tracker CLI app powered by AniList. Agent ready.</p>
  <p>
    <a href="https://github.com/CosmicPredator/chibi-cli/releases">Download Chibi</a>
    ·
    <a href="https://chibi-cli.pages.dev/">Read the documentation</a>
  </p>
</div>

Chibi is a local-first terminal client for managing AniList anime and manga lists. Pull your lists into a private SQLite database, browse and stage edits offline, then push or sync when you choose. Chibi also exposes its tools, cached data, and workflows to MCP-compatible agents.

## What you can do

- Browse cached anime and manga lists with status, title, score, progress, sort, and limit filters.
- Find entries by fuzzy-matched title or AniList ID.
- Stage status, score, notes, and progress changes locally. Use `--increment` to add one episode or chapter.
- Review staged changes, restore saved originals, then push or sync with AniList.
- Run AniList media searches, look up media details, and send custom GraphQL operations.
- Connect an MCP host to Chibi's tools, resources, and prompts with `chibi mcp`.

## Install

Download a binary for your platform from [GitHub Releases](https://github.com/CosmicPredator/chibi-cli/releases), or build from source with Go 1.23 or later.

### Build from source

Install [Task](https://taskfile.dev/installation/) and run:

```sh
git clone https://github.com/CosmicPredator/chibi-cli.git
cd chibi-cli
task build
```

The binary is written to the repository root as `chibi` (`chibi.exe` on Windows). To build without Task:

```sh
go mod download
go build -buildvcs=false -o ./chibi ./cmd/chibi
```

Running `chibi` with no arguments displays help. Use `chibi --help` or add `--help` to a command for more detail.

## Quick start

### 1. Configure AniList authentication

Create an AniList OAuth application with this exact redirect URL:

```text
https://anilist.co/api/v2/oauth/pin
```

Chibi leaves the client ID and secret empty. Add your application's values to `config.toml` in the Chibi user config directory:

```toml
client_id = "YOUR_CLIENT_ID"
client_secret = "YOUR_CLIENT_SECRET"
```

Run login, open the printed AniList URL, approve access, and paste the authorization code or complete redirect URL:

```sh
chibi auth login
```

The access token is saved in your local config. Keep it private.

### 2. Pull your lists

```sh
chibi pull
```

Pull downloads anime and manga into `state.db`. It requires authentication and will not overwrite staged changes.

### 3. Browse, stage, review, and push

```sh
chibi ls
chibi update -i The Daily
chibi diff
chibi push
```

`chibi ls` shows currently watching anime by default. `update -i` adds one episode to a cached title; use `--type manga` to work with chapters. Staged edits stay local until `push` or `sync`.

## Command overview

### Local list workflow

| Command | Purpose |
| --- | --- |
| `chibi ls` | Show cached anime with status `CURRENT` by default. Aliases: `watch`, `watching`. |
| `chibi list show` | Show cached entries with filters. Aliases: `list view`, `list ls`. |
| `chibi update ID-OR-TITLE...` | Stage changes by ID or fuzzy-matched title. Alias: `up`. |
| `chibi list set ID-OR-TITLE...` | Full form of `update`. Aliases: `list edit`, `list stage`. |
| `chibi status` | Show the local database path, pending count, and last pull time. |
| `chibi diff` | Review staged edits beside their saved originals. Alias: `changes`. |
| `chibi prune` | Discard staged edits and restore saved originals. Aliases: `discard`, `reset`. |

List filters include `--type`, `--status`, `--search`, `--min-score`, `--max-score`, `--min-progress`, `--max-progress`, `--sort`, `--limit`, and `--json`. Type, status, and sort values accept lowercase or uppercase. See the [list guide](https://chibi-cli.pages.dev/guide/lists) for filter details.

### AniList operations

| Command | Purpose |
| --- | --- |
| `chibi auth login` | Sign in through AniList's authorization-code flow. |
| `chibi auth status` | Check whether a token is configured. |
| `chibi auth logout` | Remove the saved access token. |
| `chibi pull` | Download anime and manga lists. Alias: `fetch`; accepts `--user NAME`. |
| `chibi push` | Send staged list edits. Alias: `publish`. |
| `chibi sync` | Push staged edits, then pull a fresh snapshot. Alias: `refresh`. |
| `chibi media search TERM` | Search anime or manga. Alias: `media find`. |
| `chibi media show ID` | Fetch media details. Alias: `media info`. |
| `chibi query GRAPHQL` | Run a custom GraphQL operation. Alias: `gql`. |

### Utilities

| Command | Purpose |
| --- | --- |
| `chibi config [COLOR]` | Show config paths or set the primary theme color. |
| `chibi man [--output PATH]` | Print or save the full manual. |
| `chibi completion SHELL` | Generate a completion script for `bash`, `zsh`, or `fish`. |
| `chibi mcp` | Start the MCP server over stdio. |

For shorthand flags, aliases, validation, and examples, see the [command reference](https://chibi-cli.pages.dev/guide/commands).

## Local-first data

Chibi stores the AniList snapshot and staged edits in SQLite at `state.db`, under the platform's user config directory in a `chibi` subdirectory. A legacy `state.json` is imported on first use and preserved as a backup; Chibi does not write new JSON state.

Theme colors are read from `theme.toml` in the current directory when present, or from the user config directory otherwise. Run `chibi config` to view the config paths, or `chibi config "#9B7AE8"` to set the primary color in the current directory's theme file.

See the [configuration guide](https://chibi-cli.pages.dev/guide/configuration) for platform paths, permissions, and theme keys.

## MCP for agents

Start Chibi as a stdio MCP server:

```sh
chibi mcp
```

Configure your MCP host to launch the Chibi executable with `mcp` as its argument. The server reuses Chibi's config, token, and SQLite database. Its stdout is reserved for MCP protocol messages; keep it connected directly to the MCP host.

The server provides tools for `list_entries`, `stage_update`, `view_changes`, `prune_changes`, `auth_status`, `pull`, `push`, `sync`, and `anilist_graphql`. Resources expose `chibi://state`, cached anime and manga lists, and staged changes. Prompts cover one-step progress updates and reviewed syncing. Remote operations use the same paced AniList client as the CLI.

See the [MCP guide](https://chibi-cli.pages.dev/guide/mcp) for the full tool, resource, and prompt reference.

## Project tasks

The root `Taskfile.yml` provides common development commands:

```sh
task --list
task build
task run -- ls
task test
task vet
task check
task man
task docs:install
task docs:dev
task docs:build
task docs:preview
```

`task check` runs the Go tests, vet, and build. Install Node.js 22 or later before using the VitePress site tasks.

## Documentation site

The VitePress source lives in `docs/`. To run it locally:

```sh
task docs:install
task docs:dev
```

Build the production site with `task docs:build`. The output is `docs/.vitepress/dist`. For Cloudflare Pages, set the project root to `docs`, the build command to `npm run docs:build`, and the output directory to `.vitepress/dist`.

## Contributing

Keep the CLI, shell completions, man page, README, and documentation site aligned. Run `task check` before submitting changes; for docs changes, also run `task docs:build`. See [AGENTS.md](AGENTS.md) for project conventions and the pull request guide for contribution details.
