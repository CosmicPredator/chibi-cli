# Chibi development guide

Chibi is the Golang based local-first AniList CLI. The CLI behavior, local state format, and generated man page are one product: keep code, docs, and output in sync.

## Non-negotiable rules

1. **All AniList GraphQL goes through `internal/anilist.Client`.** Never bypass its request pacing or rate-limit handling. No parallel requests that skip the shared pacer.
2. **Never write new state to `state.json`.** List data and encrypted secrets share SQLite in `state.db`; `state.json` is read only for one-time legacy migration and must be preserved as a backup.
3. **Never commit or log credentials.** Never expose access tokens, authorization codes, actual OAuth credentials, AUR keys, or private notes in source, docs, fixtures, or logs. Release builds generate ignored `internal/config/credentials.go` from GitHub secrets using `credentials.go.example`; the embedded OAuth client ID, secret, and AES key are extractable from public binaries and must be treated as public. Keep placeholders only in the example template.
4. **CLI changes require doc changes.** Any new or changed command, alias, flag, default, or workflow must update the man page source, shell completions, and (when relevant) the README and `docs/` site. See [Keeping docs in sync](#keeping-docs-in-sync).
5. **Parameterized SQL only.** Never concatenate user input (titles, notes, search terms) into SQL or GraphQL query text.
6. **Tests must be hermetic.** Use `t.TempDir()` for SQLite and config files, and stub HTTP clients. Tests must never read or modify a real config directory or state database, and must not hit the network.
7. **Do not create git commits unless the user asks.**
8. **Keep this file in sync.** Review `AGENTS.md` for every task. Whenever a change affects project structure, build/run commands, dependencies, tooling, coding conventions, or test/documentation workflows, update this file in the same change. Correct any instructions made stale by the task.

## Project structure

- `cmd/chibi`: executable entry point. Keep startup wiring thin.
- `internal/app`: Kong command definitions, dispatch, and workflows (auth, lists, sync, help, completions, man page, MCP).
- `internal/anilist`: GraphQL HTTP client and request pacing.
- `internal/auth`: OAuth authorization URL, code parsing, token exchange.
- `internal/config`: OAuth/theme config, platform config paths, embedded or local AES key management, secure file writes.
- `internal/config/credentials.go.example`: template used to inject OAuth defaults and the AES key into CI and tagged release binaries. The generated `credentials.go` is ignored.
- `internal/output`: themed terminal output, responsive layout, JSON display, spinners.
- `internal/state`: SQLite persistence, schema/indexes, encrypted secrets, legacy JSON import, local entries, pending edits, saved pre-edit values.
- `man/chibi.1`: **generated**, checked-in roff manual. Do not hand-edit.
- `LICENSE.txt`: GNU General Public License v3 text, referenced by release manifests.
- `config.toml.example`: sample config with the inline semantic color theme.
- `docs/`: VitePress documentation site.
- `Taskfile.yml`: root Task workflows for Go, the manual, and VitePress.
- `.github/workflows/ci.yml` and `.github/workflows/release.yml`: branch validation and tag-based release automation.
- `RELEASE_NOTES.md`: description passed to GoReleaser for each GitHub release. When asked to update it, replace the file contents rather than appending to existing notes.
- `.goreleaser.yaml`: cross-platform archives and Linux package configuration.
- `internal/version`: version string embedded in CLI and MCP server metadata.
- `scripts/version.sh`: local version derivation.
- `scripts/generate-credentials.py`: generate ignored OAuth defaults and AES key from CI/release secrets.
- `scripts/publish-aur-git.sh`: update the source-built AUR package on validated branch pushes.
- `packaging/aur/chibi-cli-git/PKGBUILD`: source-built Arch Linux package following the `main` branch.

## Commands

Requires Go 1.23+ and [Task](https://taskfile.dev/installation/). Node.js 22+ is needed for the docs tasks. Task is the primary workflow runner.

```sh
task --list
task build
task version
task run -- --help
task check
task man
task docs:install
task docs:dev
task docs:build
task docs:preview
```

`task build` embeds the nearest reachable version tag and short commit hash for non-tagged builds; exact release tags are embedded unchanged. `task version` previews the value. Direct `go build` commands leave the version as `dev` unless the linker variable is set. `task check` runs tests, vet, and the Go build. Run `task docs:install` after checkout or when `docs/package-lock.json` changes. For direct Go commands or environments without Task, use:

```sh
go mod download
go build -buildvcs=false -o ./chibi ./cmd/chibi
go build -buildvcs=false ./cmd/chibi
go vet -buildvcs=false ./...
go test ./...
```

Run `gofmt -l .` before finishing Go changes; it should print nothing. Run the relevant checks for each change and all checks above when practical.

Run a single package or test:

```sh
go test ./internal/state
go test ./internal/state -run TestName -v
```

Do not commit the locally built `./chibi` binary (it is gitignored). When dependencies change, keep `go.mod`/`go.sum` tidy and prefer pure-Go dependencies so cross-platform builds do not need CGo.

## Keeping docs in sync

- **Commands and flags** are defined in `internal/app/cli.go`, implemented in focused files in `internal/app`, and dispatched in `internal/app/app.go`.
- **Man page source** is `internal/app/manpage.go`. After any user-visible CLI change, regenerate the checked-in manual:

  ```sh
  go build -buildvcs=false -o ./chibi ./cmd/chibi
  ./chibi man --output man/chibi.1
  groff -man -Tutf8 man/chibi.1 > /tmp/chibi-man-rendered.txt
  ```

- **Shell completions** live in `internal/app/docs.go`. Update them with every command or flag change.
- **Help text** is customized in `internal/app/help.go`. Keep descriptions concise; update command tags when adding or renaming commands.
- **README.md**: update when build steps, public workflows, storage behavior, or supported features change.
- **`CONTRIBUTING.md`**: keep contribution workflow, review expectations, and project AI disclosure current.
- **`docs/` site**: keep aligned with current CLI behavior. Build and development instructions belong in `docs/guide/build.md`. Use Node 22+; `cd docs && npm ci`, then `npm run docs:dev` locally and `npm run docs:build` to verify. Cloudflare Pages uses `docs` as root and `.vitepress/dist` as output.
- For a CLI change, also verify root help and the affected subcommand's help output.

## GitHub Actions and releases

- CI runs for pull requests targeting `main`, pushes to `main`, and manual dispatch. Update these branch filters when the branch changes.
- CI checks Go formatting, runs `task check`, verifies the generated man page is current, and builds the VitePress documentation. Before `setup-go`, workflows set `GOMODCACHE` to an isolated directory under `RUNNER_TEMP` so module-cache restoration cannot collide with files preinstalled on hosted runners.
- Every validated push to `main` updates the source-built `chibi-cli-git` AUR package through `scripts/publish-aur-git.sh`, when `AUR_KEY` is configured. The PKGBUILD follows the `main` branch in `packaging/aur/chibi-cli-git/`.
- Version tags matching `v*` trigger the validated GoReleaser release workflow. It passes `RELEASE_NOTES.md` as the complete release description and replaces existing release notes. It builds Linux and macOS tar.gz archives, Windows zip archives for amd64 and arm64, Linux `.deb` and `.rpm` packages for amd64 and arm64, and SHA-256 checksums. When `AUR_KEY` is configured, GoReleaser publishes the prebuilt `chibi-cli-bin` package with the binary and man page. When `WINGET_TOKEN` is configured, it pushes manifest updates to the `CosmicPredator/winget-pkgs` fork and opens a pull request against `microsoft/winget-pkgs`; without the secret it skips Winget publishing.
- CI branch pushes and the release workflow require `ANILIST_CLIENT_ID`, `ANILIST_CLIENT_SECRET`, and a stable `CHIBI_TOKEN_ENCRYPTION_KEY` repository secret (32 raw bytes or 64 hexadecimal characters). They generate ignored `internal/config/credentials.go` from the template before Go builds. Keep the encryption key unchanged across releases so existing database secrets remain readable. Source builds without an embedded key create `token.key` in the private user config directory; back it up alongside `state.db`. Pull request validation intentionally uses empty source defaults so forked PRs do not need secrets. The generated file must never be printed, committed, or uploaded separately from compiled artifacts.
- Keep the CLI `--version` output and MCP implementation version sourced from `internal/version.Version`. Exact `vX.Y.Z` release tags embed unchanged. Other commits embed as `<latest reachable version tag>-<short commit hash>` with a `v` prefix (including legacy numeric tags without a prefix), or `v0.0.0-<short hash>` when no numeric version tag is reachable.
- CI validates GoReleaser configuration with `goreleaser check`. Release archives, Linux packages, checksums, and AUR and Winget publishing are configured in `.goreleaser.yaml`. Store a GitHub token with write access to the `CosmicPredator/winget-pkgs` fork and permission to open pull requests against `microsoft/winget-pkgs` as the `WINGET_TOKEN` repository secret.
- Keep both AUR packages installing the binary and `man/chibi.1` to their standard paths. Keep package metadata and build instructions aligned with the Go module path, embedded version variable, install paths, and current release artifacts. Never commit an AUR SSH key; provide it through the `AUR_KEY` GitHub Actions secret.

## CLI conventions

- Keep typed enums for media type, list status, and sort order. Keep accepted lower-case forms in Kong tags so users can type either case.
- `--json` / `--raw` / `-j` is a root-level output mode for command results. Keep it available before and after commands, emit valid structured JSON without terminal styling, and preserve MCP stdout for protocol messages. Help and version output remain plain text.
- Document aliases, shorthand flags, defaults, validation, and whether the command uses the network.
- Theme settings live in the `[theme]` section of `config.toml`. `chibi theme list` lists semantic colors; `chibi theme set KEY COLOR` updates a supported key. Keep its help, shell completions, manual, and docs aligned.
- Title-target commands must retain multi-word positional handling and the fuzzy-match ambiguity safeguards.
- Keep absolute progress distinct from `--increment`, reject conflicting flags, and preserve unspecified fields when editing an existing entry.
- Validate input at command boundaries.
- Keep output readable in narrow terminals, ANSI-aware, and consistent with the semantic palette in `internal/output` and the `[theme]` section of `config.toml`. Preserve the JSON option wherever a command already offers one.

## MCP (`chibi mcp`)

- MCP runs on stdio. **Reserve stdout for protocol messages**; keep terminal formatting and spinners out of MCP handlers.
- Reuse the configured SQLite state and `internal/anilist.Client`.
- Treat write tools as explicit APIs: separate local staging from remote push/sync, return structured outputs, never expose credentials, and keep the same pull/prune safeguards as the CLI.
- Document MCP tools, resources, and prompts in both the README and the generated manual.

## State and database

- Keep writes transactional.
- Preserve entry ordering and the media-type, ID, status, and title lookup indexes when changing queries or schema.
- Schema changes need a safe migration that preserves existing state and staged changes. Never silently recreate or discard a user's database.
- Pending changes and their original values are paired data. Preserve the originals needed by `diff` and `prune`; if originals are unavailable, report that limitation instead of claiming values were restored.
- Permissions: database, OAuth config, and source-build `token.key` files `0600`; user config directory `0700`. Back up `token.key` with `state.db` when source builds are used.

## AniList API and auth

- Keep the OAuth redirect URI consistent with the AniList app setup, and document any flow changes in the manual.
- Keep GraphQL query documents limited to fields the command uses. Pass values as variables.
- Do not add retries that could duplicate mutations without considering partial success.
- **Offline vs. network:** local list viewing, staging, `diff`, and `prune` must stay offline. Pull, push, sync, and auth login talk to AniList; login runs sync after saving a token.

## Go conventions (project-specific)

- Add concise Go doc comments to every package, type, constant, and function, **including private helpers**. Describe purpose or behavior, not just the identifier. Document non-obvious struct fields. Kong help tags serve as user-facing docs for CLI fields.
- Wrap errors with operation context using `%w`. Do not swallow parse, SQL, file, or network errors.
- Use `context.Context` for new cancellable network or database operations where the call chain supports it. Set sensible HTTP timeouts.
- Do not add a dependency for a helper that is clear to write with the standard library.

## Tests

- Add unit tests for new parsing, filtering, fuzzy matching, state transitions, and migration behavior.
- Keep tests deterministic and offline (see rule 6).

## Commits

Only when asked. Prefix the subject with a fitting Gitmoji, then a concise imperative summary (e.g. `✨ Add fuzzy title matching`). One logical change per commit.
