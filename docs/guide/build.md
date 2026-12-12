# Build and develop

This guide covers building Chibi from source and working on the project. For the prebuilt CLI, see [GitHub Releases](https://github.com/CosmicPredator/chibi-cli/releases).

## Requirements

- Go 1.23 or later
- [Task](https://taskfile.dev/installation/) for the recommended build and development workflows
- Node.js 22 or later for the documentation site

## Build Chibi

Clone the repository and use Task to build the CLI:

```sh
git clone https://github.com/CosmicPredator/chibi-cli.git
cd chibi-cli
task build
```

The executable is written to the repository root as `chibi` (or `chibi.exe` on Windows). `task build` embeds an exact release tag unchanged. For other commits it embeds the nearest reachable numeric tag with the short commit hash, or `v0.0.0-<hash>` when no numeric tag is available. Preview the value with:

```sh
task version
```

To build without Task:

```sh
go mod download
go build -buildvcs=false -o ./chibi ./cmd/chibi
```

A direct Go build reports `dev` unless you provide the version linker flag. Source builds use empty OAuth client defaults and create a random private `token.key` in the config directory when no embedded key is available. OAuth credentials cannot be set in `config.toml`. To build with credentials, generate the ignored credentials source file with `ANILIST_CLIENT_ID`, `ANILIST_CLIENT_SECRET`, and a stable `CHIBI_TOKEN_ENCRYPTION_KEY` (32 raw bytes or 64 hexadecimal characters) in your environment before building:

```sh
python3 scripts/generate-credentials.py
task build
```

Do not commit `internal/config/credentials.go` or share the generated file. The AES key is embedded in the executable and can be recovered from it; see [Credentials and encryption](/guide/configuration#credentials-and-encryption).

## Run and check changes

Use the task list to see all project workflows. Common commands include:

```sh
task --list
task run -- --help
task test
task vet
task check
task man
```

`task check` runs Go tests, `go vet`, and a build. The checked-in manual is generated from the CLI source with `task man`.

## Work on the documentation site

Install the locked dependencies and start VitePress locally:

```sh
task docs:install
task docs:dev
```

Build and preview the production site with:

```sh
task docs:build
task docs:preview
```

The static output is `docs/.vitepress/dist`. Cloudflare Pages uses `docs` as the project root, `npm run docs:build` as the build command, and `.vitepress/dist` as the output directory.

## Before submitting

Run `gofmt -l .` and ensure it prints no changed Go files. Run `task check` for Go changes and `task docs:build` for documentation changes. Keep command behavior, the README, site guides, completions, and generated manual in sync. See [AGENTS.md](https://github.com/CosmicPredator/chibi-cli/blob/main/AGENTS.md) for project conventions.
