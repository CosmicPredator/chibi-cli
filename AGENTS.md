# Chibi development guide

This repository is the Go v2 rewrite of Chibi, a local-first AniList CLI. Treat the CLI behavior, local state format, and generated man page as one product: keep their documentation and output in sync when making changes.

## Project structure

- `cmd/chibi`: executable entry point. Keep startup wiring thin; command behavior belongs in `internal/app`.
- `internal/app`: Kong command definitions, command dispatch, and workflows for auth, lists, sync, help, completions, and the man page.
- `internal/anilist`: AniList GraphQL HTTP client and request pacing. Route AniList GraphQL requests through this client.
- `internal/auth`: OAuth authorization URL, authorization-code parsing, and token exchange.
- `internal/config`: OAuth/theme configuration, platform config paths, and secure file writes.
- `internal/output`: themed terminal output, responsive layout, JSON display, and spinners.
- `internal/state`: SQLite persistence, schema/index setup, legacy JSON import, local entries, pending edits, and saved pre-edit values.
- `man/chibi.1`: generated, checked-in roff manual.
- `theme.toml`: sample/default semantic color theme.

## Build and development commands

Use Go 1.23 or later. From the repository root:

```sh
go mod download
go build -buildvcs=false -o ./chibi ./cmd/chibi
./chibi
```

Running `./chibi` with no arguments prints the root help. For normal development, use:

```sh
gofmt -w path/to/changed.go
go build -buildvcs=false ./cmd/chibi
go vet -buildvcs=false ./...
go test ./...
```

Do not commit the locally built `chibi` binary. It is ignored by `.gitignore`. Keep `go.mod` and `go.sum` tidy when dependencies change; prefer a pure-Go dependency when practical so cross-platform builds do not require CGo.

## CLI and documentation changes

- Define commands and flags in `internal/app/cli.go`; implement their behavior in focused files in `internal/app` and dispatch them in `internal/app/app.go`.
- Preserve typed enum fields for media type, list status, and sort order. If values are enums, keep accepted lower-case forms in Kong tags so users can type values in either case.
- Document aliases, shorthand flags, defaults, validation, and whether an operation uses the network. For title-target commands, retain multi-word positional handling and fuzzy-match ambiguity safeguards.
- Any command, alias, flag, default, or user-visible workflow change must update the source manual in `internal/app/manpage.go`. Regenerate the checked-in manual after building:

  ```sh
  go build -buildvcs=false -o ./chibi ./cmd/chibi
  ./chibi man --output man/chibi.1
  groff -man -Tutf8 man/chibi.1 >/tmp/chibi-man-rendered.txt
  ```

- Keep shell completions in `internal/app/docs.go` aligned with command and flag changes. Update `README.md` when its build steps, public workflows, storage behavior, or supported features change.
- Keep `chibi mcp` and its MCP tools, resources, and prompts documented in the README and generated manual. MCP runs on stdio: reserve stdout for protocol messages, keep terminal formatting/spinners out of MCP handlers, and reuse the configured SQLite state and `internal/anilist.Client`.
- Treat MCP write tools as explicit APIs: separate local staging from remote push/sync, return structured outputs, never expose credentials, and preserve the same pull/prune safeguards as CLI workflows. Route every AniList request through the paced client.
- The VitePress documentation site lives under `docs/`. Use Node.js 22 or later, `cd docs && npm ci`, `npm run docs:dev` for local work, and `npm run docs:build` to verify production output. Keep the site content aligned with current CLI behavior; Cloudflare Pages uses `docs` as its root and `.vitepress/dist` as the output directory.
- Kong's automatic help is customized in `internal/app/help.go`. Keep help descriptions concise and update command tags when adding or renaming commands.

## State and database requirements

- Local list state is SQLite in `state.db`, not JSON. `state.json` is read only for one-time legacy migration; preserve it as a backup and never write new state to it.
- Use parameterized SQL. Preserve entry ordering and the media-type, ID, status, and title lookup indexes when changing queries or schema.
- Keep writes transactional. If the schema changes, add a safe migration that preserves existing state and staged changes; do not silently recreate or discard a user's database.
- Pending changes and their original values are paired data. Preserve the originals needed by `diff` and `prune`; when originals are unavailable, report that limitation rather than claiming values were restored.
- Keep the database and OAuth config private (file mode `0600`) and the user config directory private (`0700`). Do not log access tokens, authorization codes, client secrets, or private notes.
- For state/database work, use temporary database paths in tests. Tests must not read or modify a developer's real config directory or state database.

## AniList API and authentication

- Keep the OAuth redirect URI consistent with AniList application setup and document any flow changes in the manual.
- The default OAuth client ID and secret are intentionally empty. Do not add personal credentials or tokens to source files, docs, examples, or fixtures.
- Send GraphQL through `internal/anilist.Client`. Keep query documents limited to fields the command uses and pass variable values separately instead of interpolating them into query text.
- Preserve request pacing and rate-limit error handling in the client. Avoid parallel AniList requests that bypass its shared pacing; do not add retries that can duplicate mutations without considering partial success.
- Local list viewing, staging, diff, and prune should remain offline operations. Pull, push, and sync are the explicit list synchronization operations.

## Go style and implementation conventions

- Follow standard Go formatting and naming: run `gofmt`, use mixed-case exported names, and keep package names short and lowercase. Add concise Go doc comments to packages, types, constants, and every function, including private helpers; describe purpose or behavior rather than repeating the identifier. Document non-obvious struct fields, and use Kong help tags as user-facing documentation for CLI fields.
- Keep functions focused and return errors to the caller. Wrap errors with operation context using `%w` where it helps identify a failure; avoid swallowing parse, SQL, file, and network errors.
- Validate user input at command boundaries. Keep absolute progress distinct from `--increment`, reject conflicting flags, and preserve unspecified fields when editing an existing entry.
- Use `context.Context` for new cancellable network or database operations where the call chain supports it. Set sensible HTTP timeouts.
- Use SQL placeholders for user data. Do not concatenate titles, notes, search terms, or other user input into SQL.
- Keep output readable in narrow terminals, ANSI-aware, and consistent with the semantic palette in `internal/output` and `theme.toml`. Preserve a machine-readable JSON option where the command already offers one.
- Avoid introducing a dependency for a small helper that can be implemented clearly with the standard library.

## Commit messages

- Prefix commit subjects with an appropriate Gitmoji, followed by a concise imperative summary (for example, `✨ Add fuzzy title matching`).
- Keep each commit focused on one logical change. Do not create commits unless the user asks for one.

## Tests and verification

- Add unit tests for new parsing, filtering, fuzzy matching, state transitions, and migration behavior. Keep tests deterministic and offline; use `t.TempDir()` for SQLite/config files and stub HTTP clients for API behavior.
- For a CLI change, verify root help and the affected subcommand help. For a manual change, regenerate `man/chibi.1` and render it with `groff` when available.
- Before considering a change complete, run the relevant tests plus `go build -buildvcs=false ./cmd/chibi` and `go vet -buildvcs=false ./...` when practical.
